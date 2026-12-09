package services

import (
	"context"
	"fmt"
	"strings"
	"time"

	"ic-plus-backend/models"
	"ic-plus-backend/repositories"
	"ic-plus-backend/utils"
)

type AntrianService struct {
	antrianRepo repositories.AntrianRepo
	klinikRepo  repositories.KlinikRepo
}

func NewAntrianService(antrianRepo repositories.AntrianRepo, klinikRepo repositories.KlinikRepo) *AntrianService {
	return &AntrianService{antrianRepo: antrianRepo, klinikRepo: klinikRepo}
}

// CreateAntrian registers a new visit. Auto-generates queue number, checks clinic status.
func (s *AntrianService) CreateAntrian(ctx context.Context, pasienID int, tanggalStr, keluhan string, isCito bool, prioritasAlasan string) (*models.Antrian, error) {
	tanggalStr = strings.TrimSpace(tanggalStr)
	keluhan = strings.TrimSpace(keluhan)
	prioritasAlasan = strings.TrimSpace(prioritasAlasan)

	if keluhan == "" {
		return nil, fmt.Errorf("keluhan wajib diisi")
	}

	klinikStatus := s.klinikRepo.GetStatusString(ctx)
	if klinikStatus != "buka" && !isCito {
		return nil, fmt.Errorf("klinik sedang tutup, pendaftaran tidak tersedia")
	}

	tanggal, err := time.Parse("2006-01-02", tanggalStr)
	if err != nil {
		return nil, fmt.Errorf("format tanggal tidak valid (gunakan YYYY-MM-DD)")
	}

	today := time.Now().Truncate(24 * time.Hour)
	if tanggal.Before(today) {
		return nil, fmt.Errorf("tanggal kunjungan tidak boleh di masa lampau")
	}

	count, err := s.antrianRepo.CountToday(ctx, tanggalStr)
	if err != nil {
		return nil, err
	}

	noAntrian := utils.GenerateNoAntrian(count, tanggal.Weekday(), isCito)
	var alasanPtr *string
	if prioritasAlasan != "" {
		alasanPtr = &prioritasAlasan
	}
	return s.antrianRepo.Create(ctx, pasienID, tanggal, noAntrian, keluhan, isCito, alasanPtr)
}
