package services

import (
	"context"
	"strings"
	"testing"
	"time"

	"ic-plus-backend/dto"
)

func TestSuratMedis_Create_SKH_Success(t *testing.T) {
	suratRepo := NewMockSuratMedisRepo()
	pasienRepo := NewMockPasienRepo()
	s := NewSuratMedisService(suratRepo, pasienRepo, nil)
	ctx := context.Background()

	// Seed patient
	gol := "O"
	p, _ := pasienRepo.Create(ctx, 10, "Siti Nurhaliza", time.Date(1996, 8, 15, 0, 0, 0, 0, time.UTC), "perempuan", "Jl. Melati", "081298765432", &gol)

	// Issue SKH (Surat Keterangan Hamil)
	req := dto.CreateSuratMedisRequest{
		JenisSurat:   "skh",
		PasienID:     p.ID,
		TanggalSurat: "2026-10-18",
		Keperluan:    "Cuti Melahirkan",
		IsiSurat: map[string]interface{}{
			"usia_kehamilan": "24 minggu",
			"hpl":            "2027-02-15",
			"gpa":            "G1P0A0",
		},
	}

	res, err := s.Create(ctx, 1, req)
	if err != nil {
		t.Fatalf("unexpected error creating surat medis: %v", err)
	}
	if res.ID != 1 {
		t.Fatalf("expected surat ID 1, got %d", res.ID)
	}
	if !strings.Contains(res.NomorSurat, "/SKH/IC-PLUS/") {
		t.Fatalf("expected standard official letter number format, got: %s", res.NomorSurat)
	}
	if !strings.Contains(res.IsiSurat, "24 minggu") {
		t.Fatalf("expected serialized JSON to contain '24 minggu', got: %s", res.IsiSurat)
	}
}

func TestSuratMedis_Create_PatientNotFound(t *testing.T) {
	suratRepo := NewMockSuratMedisRepo()
	pasienRepo := NewMockPasienRepo()
	s := NewSuratMedisService(suratRepo, pasienRepo, nil)
	ctx := context.Background()

	req := dto.CreateSuratMedisRequest{
		JenisSurat: "sks",
		PasienID:   99999, // non-existent patient
		Keperluan:  "Syarat Lamaran Pekerjaan",
	}

	_, err := s.Create(ctx, 1, req)
	if err == nil {
		t.Fatal("expected error on non-existent patient, got nil")
	}
	if !strings.Contains(err.Error(), "pasien tidak ditemukan") {
		t.Fatalf("expected 'pasien tidak ditemukan' error, got: %v", err)
	}
}

func TestSuratMedis_GetMySurat(t *testing.T) {
	suratRepo := NewMockSuratMedisRepo()
	pasienRepo := NewMockPasienRepo()
	s := NewSuratMedisService(suratRepo, pasienRepo, nil)
	ctx := context.Background()

	gol := "A"
	p, _ := pasienRepo.Create(ctx, 11, "Dewi Lestari", time.Now(), "perempuan", "Jl. Cendrawasih", "081388776655", &gol)

	_, _ = s.Create(ctx, 1, dto.CreateSuratMedisRequest{
		JenisSurat: "sks",
		PasienID:   p.ID,
		Keperluan:  "Surat Sehat 1",
	})
	_, _ = s.Create(ctx, 1, dto.CreateSuratMedisRequest{
		JenisSurat: "rujukan",
		PasienID:   p.ID,
		Keperluan:  "Rujukan USG Doppler",
	})

	mySurat, err := s.GetMySurat(ctx, p.ID)
	if err != nil {
		t.Fatalf("unexpected error getting patient letters: %v", err)
	}
	if len(mySurat) != 2 {
		t.Fatalf("expected 2 letters for patient, got %d", len(mySurat))
	}
}
