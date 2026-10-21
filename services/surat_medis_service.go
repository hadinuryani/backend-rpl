package services

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"ic-plus-backend/dto"
	"ic-plus-backend/models"
	"ic-plus-backend/repositories"
)

type SuratMedisService struct {
	suratRepo  repositories.SuratMedisRepo
	pasienRepo repositories.PasienRepo
	rmRepo     repositories.RekamMedisRepo
}

func NewSuratMedisService(
	suratRepo repositories.SuratMedisRepo,
	pasienRepo repositories.PasienRepo,
	rmRepo repositories.RekamMedisRepo,
) *SuratMedisService {
	return &SuratMedisService{
		suratRepo:  suratRepo,
		pasienRepo: pasienRepo,
		rmRepo:     rmRepo,
	}
}

func (s *SuratMedisService) Create(ctx context.Context, bidanID int, req dto.CreateSuratMedisRequest) (*models.SuratMedis, error) {
	// Verify patient exists
	pasien, err := s.pasienRepo.FindByID(ctx, req.PasienID)
	if err != nil || pasien == nil {
		return nil, fmt.Errorf("pasien tidak ditemukan")
	}

	tanggalSurat := req.TanggalSurat
	if tanggalSurat == "" {
		tanggalSurat = time.Now().Format("2006-01-02")
	}

	isiBytes, err := json.Marshal(req.IsiSurat)
	if err != nil {
		return nil, fmt.Errorf("serialize isi_surat: %w", err)
	}

	surat := &models.SuratMedis{
		JenisSurat:   req.JenisSurat,
		PasienID:     req.PasienID,
		BidanID:      bidanID,
		RekamMedisID: req.RekamMedisID,
		TanggalSurat: tanggalSurat,
		Keperluan:    req.Keperluan,
		IsiSurat:     string(isiBytes),
	}

	id, err := s.suratRepo.Create(ctx, surat)
	if err != nil {
		return nil, err
	}

	return s.suratRepo.FindByID(ctx, id)
}

func (s *SuratMedisService) GetByID(ctx context.Context, id int) (*models.SuratMedis, error) {
	surat, err := s.suratRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if surat == nil {
		return nil, fmt.Errorf("surat medis tidak ditemukan")
	}
	return surat, nil
}

func (s *SuratMedisService) GetMySurat(ctx context.Context, pasienID int) ([]models.SuratMedis, error) {
	return s.suratRepo.FindByPasienID(ctx, pasienID)
}

func (s *SuratMedisService) GetAll(ctx context.Context, jenis, search string, limit, offset int) ([]models.SuratMedis, int, error) {
	if limit <= 0 {
		limit = 20
	}
	return s.suratRepo.FindAll(ctx, jenis, search, limit, offset)
}

func (s *SuratMedisService) Delete(ctx context.Context, id int) error {
	return s.suratRepo.Delete(ctx, id)
}
