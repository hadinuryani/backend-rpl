package services

import (
	"context"
	"testing"
	"time"
)

func TestAntrianService_CreateAntrian(t *testing.T) {
	antrianRepo := &MockAntrianRepo{}
	klinikRepo := &MockKlinikRepo{Status: "buka"}
	service := NewAntrianService(antrianRepo, klinikRepo)

	ctx := context.Background()
	futureDate := time.Now().AddDate(0, 0, 7).Format("2006-01-02")

	// Test Successful Regular Queue Creation
	antrianRepo.CountTodayVal = 3
	antrian, err := service.CreateAntrian(ctx, 1, futureDate, "Batuk dan pilek", false, "")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if antrian == nil {
		t.Fatal("expected antrian to be returned")
	}
	if antrian.NoAntrian == "" {
		t.Error("expected a queue number to be generated")
	}
	if antrian.IsCito {
		t.Errorf("expected regular visit, got is_cito true")
	}

	// Test Successful CITO Emergency Queue Creation
	antrianRepo.CountTodayVal = 4
	citoAntrian, err := service.CreateAntrian(ctx, 1, futureDate, "Pendarahan hebat trimester 3", true, "Gawat Darurat Maternal")
	if err != nil {
		t.Fatalf("expected no error for CITO, got %v", err)
	}
	if !citoAntrian.IsCito {
		t.Errorf("expected CITO queue, got is_cito false")
	}
	if len(citoAntrian.NoAntrian) < 4 || citoAntrian.NoAntrian[:4] != "CITO" {
		t.Errorf("expected CITO prefix in queue number, got %s", citoAntrian.NoAntrian)
	}
	if citoAntrian.PrioritasAlasan == nil || *citoAntrian.PrioritasAlasan != "Gawat Darurat Maternal" {
		t.Errorf("expected PrioritasAlasan to be preserved")
	}

	// Test Failed Queue Creation - Clinic Closed for Regular Patient
	klinikRepo.Status = "tutup"
	_, err = service.CreateAntrian(ctx, 1, futureDate, "Demam", false, "")
	if err == nil {
		t.Error("expected error when clinic is closed for regular patient, got nil")
	}

	// Test Successful Queue Creation - Clinic Closed but CITO Emergency Allowed
	antrianRepo.CountTodayVal = 5
	citoClosedAntrian, err := service.CreateAntrian(ctx, 1, futureDate, "Kejang demam / Pre-eklamsia", true, "Pre-eklamsia Berat")
	if err != nil {
		t.Errorf("expected CITO to be allowed even when clinic is closed, got error: %v", err)
	}
	if citoClosedAntrian == nil || !citoClosedAntrian.IsCito {
		t.Errorf("expected valid CITO queue when clinic closed")
	}

	// Test Failed Queue Creation - Invalid Date Format
	klinikRepo.Status = "buka"
	_, err = service.CreateAntrian(ctx, 1, "invalid-date", "Sakit kepala", false, "")
	if err == nil {
		t.Error("expected error for invalid date format, got nil")
	}
}
