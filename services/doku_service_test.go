package services

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"ic-plus-backend/models"
)

func TestDokuService_CreateQRIS_StubMode(t *testing.T) {
	svc := NewDokuService("", "", false)
	if svc.IsConfigured() {
		t.Fatal("expected IsConfigured() false when client ID and secret key are empty")
	}

	res, err := svc.CreateQRIS(context.Background(), &models.Tagihan{
		ID:           12,
		NamaPasien:   "Ny. Siti",
		TotalTagihan: 75000,
	})
	if err != nil {
		t.Fatalf("unexpected error in stub mode: %v", err)
	}
	if !res.IsStub {
		t.Fatal("expected IsStub=true")
	}
	if !strings.HasPrefix(res.QRISUrl, "data:image/png;base64,") {
		t.Fatalf("expected PNG data URI QRISUrl, got %s", res.QRISUrl)
	}
	if res.QRISString == "" || res.OrderID == "" {
		t.Fatal("expected non-empty OrderID and QRISString")
	}
}

func TestDokuService_CreateQRIS_And_CheckStatus_LiveMock(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/checkout/v1/payment" && r.Method == http.MethodPost {
			if r.Header.Get("Client-Id") != "BRN-TEST-123" || !strings.HasPrefix(r.Header.Get("Signature"), "HMACSHA256=") {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"message": []string{"SUCCESS"},
				"response": map[string]interface{}{
					"order": map[string]interface{}{
						"invoice_number": "ICPLUS-5-12345",
						"amount":         75000,
					},
					"payment": map[string]interface{}{
						"url":      "https://checkout.doku.com/checkout/link/BRN-TEST-123/ICPLUS-5-12345",
						"token_id": "tok-doku-001",
					},
				},
			})
			return
		}
		if r.URL.Path == "/orders/v1/status/ICPLUS-5-12345" && r.Method == http.MethodGet {
			if r.Header.Get("Client-Id") != "BRN-TEST-123" || !strings.HasPrefix(r.Header.Get("Signature"), "HMACSHA256=") {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"order": map[string]interface{}{
					"invoice_number": "ICPLUS-5-12345",
					"amount":         75000,
				},
				"transaction": map[string]interface{}{
					"status":         "SUCCESS",
					"payment_method": "QRIS",
				},
			})
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	svc := NewDokuService("BRN-TEST-123", "SK-TEST-SECRET", true)
	svc.baseURL = server.URL

	res, err := svc.CreateQRIS(context.Background(), &models.Tagihan{
		ID:           5,
		PasienID:     2,
		NamaPasien:   "Ny. Siti",
		Email:        "siti@example.com",
		NoWA:         "08123456789",
		TotalTagihan: 75000,
	})
	if err != nil {
		t.Fatalf("CreateQRIS failed: %v", err)
	}
	if res.IsStub {
		t.Fatal("expected IsStub=false when configured")
	}
	if res.PaymentURL != "https://checkout.doku.com/checkout/link/BRN-TEST-123/ICPLUS-5-12345" {
		t.Fatalf("unexpected PaymentURL: %s", res.PaymentURL)
	}
	if !strings.HasPrefix(res.QRISUrl, "data:image/png;base64,") {
		t.Fatalf("expected QR PNG data URI for payment link, got: %s", res.QRISUrl)
	}

	statusRes, err := svc.CheckTransactionStatus(context.Background(), "ICPLUS-5-12345")
	if err != nil {
		t.Fatalf("CheckTransactionStatus failed: %v", err)
	}
	if !statusRes.IsPaid {
		t.Fatal("expected IsPaid=true for SUCCESS status")
	}
}

func TestDokuService_VerifyNotificationSignature(t *testing.T) {
	svc := NewDokuService("BRN-TEST-123", "SK-TEST-SECRET", true)
	body := []byte(`{"order":{"invoice_number":"ICPLUS-1-100"},"transaction":{"status":"SUCCESS"}}`)
	sig := svc.generateSignature("req-1", "2026-12-09T05:00:00Z", "/api/v1/public/doku/notification", body)

	if !svc.VerifyNotificationSignature("BRN-TEST-123", "req-1", "2026-12-09T05:00:00Z", "/api/v1/public/doku/notification", sig, body) {
		t.Fatal("expected valid DOKU webhook signature to pass")
	}
	if svc.VerifyNotificationSignature("BRN-TEST-123", "req-1", "2026-12-09T05:00:00Z", "/api/v1/public/doku/notification", "HMACSHA256=invalid", body) {
		t.Fatal("expected invalid DOKU webhook signature to fail")
	}
}
