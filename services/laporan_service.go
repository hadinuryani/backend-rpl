package services

import (
	"context"

	"ic-plus-backend/models"
	"ic-plus-backend/repositories"
)

type LaporanService struct {
	laporanRepo repositories.LaporanRepo
}

func NewLaporanService(laporanRepo repositories.LaporanRepo) *LaporanService {
	return &LaporanService{laporanRepo: laporanRepo}
}

func (s *LaporanService) GetLaporanKunjungan(ctx context.Context, startDate, endDate string) (*models.LaporanKunjungan, error) {
	return s.laporanRepo.GetLaporanKunjungan(ctx, startDate, endDate)
}
