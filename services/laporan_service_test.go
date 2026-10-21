package services

import (
	"context"
	"testing"

	"ic-plus-backend/models"
)

func TestLaporan_GetLaporanKunjungan(t *testing.T) {
	repo := &MockLaporanRepo{
		Laporan: &models.LaporanKunjungan{
			TotalKunjungan: 45,
			TotalANC:       20,
			TotalKB:        15,
			TotalImunisasi: 8,
			TotalUmum:      2,
		},
	}
	s := NewLaporanService(repo)
	ctx := context.Background()

	lap, err := s.GetLaporanKunjungan(ctx, "2026-10-01", "2026-10-31")
	if err != nil {
		t.Fatalf("unexpected error fetching report: %v", err)
	}
	if lap.TotalKunjungan != 45 || lap.TotalANC != 20 || lap.TotalKB != 15 {
		t.Fatalf("mismatched report statistics: %+v", lap)
	}
}
