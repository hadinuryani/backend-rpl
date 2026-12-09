package services

import (
	"context"
	"fmt"
	"strings"
	"time"

	"ic-plus-backend/models"
	"ic-plus-backend/repositories"
)

type JadwalService struct {
	repo repositories.JadwalRepo
}

func NewJadwalService(repo repositories.JadwalRepo) *JadwalService {
	return &JadwalService{repo: repo}
}

func (s *JadwalService) Create(ctx context.Context, pasienID, bidanID int, tanggalStr, catatan string) (*models.JadwalKontrol, error) {
	tanggalStr = strings.TrimSpace(tanggalStr)
	catatan = strings.TrimSpace(catatan)
	tanggal, err := time.Parse("2006-01-02", tanggalStr)
	if err != nil {
		return nil, fmt.Errorf("format tanggal tidak valid (gunakan YYYY-MM-DD)")
	}
	today := time.Now().Truncate(24 * time.Hour)
	if tanggal.Before(today) {
		return nil, fmt.Errorf("tanggal kontrol tidak boleh di masa lampau")
	}
	var catatanPtr *string
	if catatan != "" {
		catatanPtr = &catatan
	}
	return s.repo.Create(ctx, pasienID, bidanID, tanggal, catatanPtr)
}

func (s *JadwalService) Update(ctx context.Context, id int, tanggalStr, catatan string) error {
	tanggalStr = strings.TrimSpace(tanggalStr)
	catatan = strings.TrimSpace(catatan)
	tanggal, err := time.Parse("2006-01-02", tanggalStr)
	if err != nil {
		return fmt.Errorf("format tanggal tidak valid")
	}
	today := time.Now().Truncate(24 * time.Hour)
	if tanggal.Before(today) {
		return fmt.Errorf("tanggal kontrol tidak boleh di masa lampau")
	}
	var catatanPtr *string
	if catatan != "" {
		catatanPtr = &catatan
	}
	return s.repo.Update(ctx, id, tanggal, catatanPtr)
}

func (s *JadwalService) Delete(ctx context.Context, id int) error {
	return s.repo.Delete(ctx, id)
}
