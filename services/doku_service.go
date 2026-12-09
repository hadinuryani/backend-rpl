package services

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"strings"
	"time"

	"ic-plus-backend/models"

	qrcode "github.com/skip2/go-qrcode"
)

type DokuService struct {
	clientID     string
	secretKey    string
	isProduction bool
	baseURL      string
	httpClient   *http.Client
}

type QRISChargeResult struct {
	OrderID       string    `json:"order_id"`
	TransactionID string    `json:"transaction_id"`
	PaymentURL    string    `json:"payment_url"`
	QRISUrl       string    `json:"qris_url"`
	QRISString    string    `json:"qris_string"`
	TotalTagihan  float64   `json:"total_tagihan"`
	ExpiredAt     time.Time `json:"expired_at"`
	IsStub        bool      `json:"is_stub"`
}

type DokuStatusResult struct {
	InvoiceNumber     string `json:"invoice_number"`
	TransactionStatus string `json:"transaction_status"`
	PaymentMethod     string `json:"payment_method"`
	ChannelID         string `json:"channel_id"`
	IsPaid            bool   `json:"is_paid"`
	IsExpiredOrCancel bool   `json:"is_expired_or_cancel"`
}

func NewDokuService(clientID, secretKey string, isProduction bool) *DokuService {
	baseURL := "https://api-sandbox.doku.com"
	if isProduction {
		baseURL = "https://api.doku.com"
	}
	return &DokuService{
		clientID:     strings.TrimSpace(clientID),
		secretKey:    strings.TrimSpace(secretKey),
		isProduction: isProduction,
		baseURL:      baseURL,
		httpClient:   &http.Client{Timeout: 20 * time.Second},
	}
}

func (s *DokuService) IsConfigured() bool {
	return s.clientID != "" && s.secretKey != ""
}

func (s *DokuService) generateDigest(body []byte) string {
	sum := sha256.Sum256(body)
	return base64.StdEncoding.EncodeToString(sum[:])
}

func (s *DokuService) generateSignature(requestID, timestamp, requestTarget string, body []byte) string {
	var component string
	if body != nil {
		digest := s.generateDigest(body)
		component = fmt.Sprintf(
			"Client-Id:%s\nRequest-Id:%s\nRequest-Timestamp:%s\nRequest-Target:%s\nDigest:%s",
			s.clientID, requestID, timestamp, requestTarget, digest,
		)
	} else {
		component = fmt.Sprintf(
			"Client-Id:%s\nRequest-Id:%s\nRequest-Timestamp:%s\nRequest-Target:%s",
			s.clientID, requestID, timestamp, requestTarget,
		)
	}

	mac := hmac.New(sha256.New, []byte(s.secretKey))
	mac.Write([]byte(component))
	return "HMACSHA256=" + base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

func generateQRDataURI(content string) string {
	if strings.TrimSpace(content) == "" {
		return ""
	}
	png, err := qrcode.Encode(content, qrcode.Medium, 280)
	if err != nil {
		return ""
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(png)
}

func (s *DokuService) CreateQRIS(ctx context.Context, tagihan *models.Tagihan) (*QRISChargeResult, error) {
	if tagihan == nil {
		return nil, fmt.Errorf("tagihan tidak ditemukan")
	}

	amount := int64(math.Round(tagihan.TotalTagihan))
	if amount <= 0 {
		return nil, fmt.Errorf("total tagihan harus lebih dari Rp 0 untuk pembayaran QRIS")
	}

	invoiceNumber := fmt.Sprintf("ICPLUS-%d-%d", tagihan.ID, time.Now().Unix())
	expiredAt := time.Now().Add(15 * time.Minute)

	// Stub mode when DOKU_CLIENT_ID / DOKU_SECRET_KEY are empty
	if !s.IsConfigured() {
		qrStr := fmt.Sprintf("DOKU-QRIS-DEMO|%s|RP%d", invoiceNumber, amount)
		qrDataURI := generateQRDataURI(qrStr)
		log.Printf("[DOKU STUB] Generated Demo QRIS Invoice=%s Amount=%d", invoiceNumber, amount)
		return &QRISChargeResult{
			OrderID:       invoiceNumber,
			TransactionID: "STUB-TX-" + invoiceNumber,
			PaymentURL:    "",
			QRISUrl:       qrDataURI,
			QRISString:    qrStr,
			TotalTagihan:  tagihan.TotalTagihan,
			ExpiredAt:     expiredAt,
			IsStub:        true,
		}, nil
	}

	firstName := strings.TrimSpace(tagihan.NamaPasien)
	if firstName == "" {
		firstName = "Pasien Klinik IC+"
	}
	email := strings.TrimSpace(tagihan.Email)
	if email == "" || !strings.Contains(email, "@") {
		email = "pasien@indahcare.id"
	}
	phone := strings.TrimSpace(tagihan.NoWA)
	if phone == "" || phone == "-" {
		phone = "6281234567890"
	}

	payload := map[string]interface{}{
		"order": map[string]interface{}{
			"amount":         amount,
			"invoice_number": invoiceNumber,
			"currency":       "IDR",
			"auto_redirect":  true,
		},
		"payment": map[string]interface{}{
			"payment_due_date":     15,
			"payment_method_types": []string{"QRIS"},
		},
		"customer": map[string]interface{}{
			"id":    fmt.Sprintf("PASIEN-%d", tagihan.PasienID),
			"name":  firstName,
			"email": email,
			"phone": phone,
		},
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal DOKU payload: %w", err)
	}

	requestTarget := "/checkout/v1/payment"
	requestID := fmt.Sprintf("REQ-%d-%d", tagihan.ID, time.Now().UnixNano())
	timestamp := time.Now().UTC().Format("2006-01-02T15:04:05Z")
	signature := s.generateSignature(requestID, timestamp, requestTarget, bodyBytes)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.baseURL+requestTarget, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("create DOKU request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Client-Id", s.clientID)
	req.Header.Set("Request-Id", requestID)
	req.Header.Set("Request-Timestamp", timestamp)
	req.Header.Set("Signature", signature)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("panggil API DOKU gagal: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("baca response DOKU: %w", err)
	}

	var parsed struct {
		Message []string `json:"message"`
		Error   struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
		Response struct {
			Order struct {
				InvoiceNumber string `json:"invoice_number"`
				Amount        int64  `json:"amount"`
			} `json:"order"`
			Payment struct {
				URL          string `json:"url"`
				TokenID      string `json:"token_id"`
				ExpiredDate  string `json:"expired_date"`
			} `json:"payment"`
			UUID string `json:"uuid"`
		} `json:"response"`
	}
	if err := json.Unmarshal(respBytes, &parsed); err != nil {
		return nil, fmt.Errorf("parse response DOKU: %w", err)
	}

	if resp.StatusCode >= 400 || parsed.Error.Message != "" {
		errMsg := parsed.Error.Message
		if errMsg == "" && len(parsed.Message) > 0 {
			errMsg = strings.Join(parsed.Message, ", ")
		}
		if errMsg == "" {
			errMsg = string(respBytes)
		}
		return nil, fmt.Errorf("DOKU error (%d): %s", resp.StatusCode, errMsg)
	}

	paymentURL := strings.TrimSpace(parsed.Response.Payment.URL)
	if paymentURL == "" {
		return nil, fmt.Errorf("DOKU tidak mengembalikan payment URL")
	}

	invOut := parsed.Response.Order.InvoiceNumber
	if invOut == "" {
		invOut = invoiceNumber
	}
	txID := parsed.Response.Payment.TokenID
	if txID == "" {
		txID = parsed.Response.UUID
	}
	if txID == "" {
		txID = requestID
	}

	qrDataURI := generateQRDataURI(paymentURL)

	return &QRISChargeResult{
		OrderID:       invOut,
		TransactionID: txID,
		PaymentURL:    paymentURL,
		QRISUrl:       qrDataURI,
		QRISString:    paymentURL,
		TotalTagihan:  tagihan.TotalTagihan,
		ExpiredAt:     expiredAt,
		IsStub:        false,
	}, nil
}

func (s *DokuService) CheckTransactionStatus(ctx context.Context, invoiceNumber string) (*DokuStatusResult, error) {
	invoiceNumber = strings.TrimSpace(invoiceNumber)
	if invoiceNumber == "" {
		return nil, fmt.Errorf("invoice_number kosong")
	}
	if !s.IsConfigured() {
		return &DokuStatusResult{
			InvoiceNumber:     invoiceNumber,
			TransactionStatus: "PENDING",
		}, nil
	}

	requestTarget := "/orders/v1/status/" + invoiceNumber
	requestID := fmt.Sprintf("CHK-%d", time.Now().UnixNano())
	timestamp := time.Now().UTC().Format("2006-01-02T15:04:05Z")
	signature := s.generateSignature(requestID, timestamp, requestTarget, nil)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.baseURL+requestTarget, nil)
	if err != nil {
		return nil, fmt.Errorf("create DOKU status request: %w", err)
	}
	req.Header.Set("Client-Id", s.clientID)
	req.Header.Set("Request-Id", requestID)
	req.Header.Set("Request-Timestamp", timestamp)
	req.Header.Set("Signature", signature)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("cek status DOKU gagal: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("baca response status DOKU: %w", err)
	}

	var parsed struct {
		Order struct {
			InvoiceNumber string `json:"invoice_number"`
			Status        string `json:"status"`
		} `json:"order"`
		Transaction struct {
			Status        string `json:"status"`
			PaymentMethod string `json:"payment_method"`
			ChannelID     string `json:"channel_id"`
		} `json:"transaction"`
	}
	if err := json.Unmarshal(respBytes, &parsed); err != nil {
		return nil, fmt.Errorf("parse status DOKU: %w", err)
	}

	txStatus := strings.ToUpper(strings.TrimSpace(parsed.Transaction.Status))
	orderStatus := strings.ToUpper(strings.TrimSpace(parsed.Order.Status))

	return &DokuStatusResult{
		InvoiceNumber:     invoiceNumber,
		TransactionStatus: txStatus,
		PaymentMethod:     parsed.Transaction.PaymentMethod,
		ChannelID:         parsed.Transaction.ChannelID,
		IsPaid:            txStatus == "SUCCESS",
		IsExpiredOrCancel: txStatus == "FAILED" || txStatus == "EXPIRED" || orderStatus == "EXPIRED",
	}, nil
}

// VerifyNotificationSignature verifies incoming DOKU webhook HMAC-SHA256 Signature header.
func (s *DokuService) VerifyNotificationSignature(clientID, requestID, timestamp, requestTarget, incomingSignature string, rawBody []byte) bool {
	if !s.IsConfigured() {
		return true
	}
	if strings.TrimSpace(clientID) != "" && strings.TrimSpace(clientID) != s.clientID {
		return false
	}
	expected := s.generateSignature(requestID, timestamp, requestTarget, rawBody)
	return hmac.Equal([]byte(expected), []byte(strings.TrimSpace(incomingSignature)))
}
