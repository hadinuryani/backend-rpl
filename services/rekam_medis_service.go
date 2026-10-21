package services

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"ic-plus-backend/dto"
	"ic-plus-backend/models"
	"ic-plus-backend/repositories"
)

type RekamMedisService struct {
	rmRepo         repositories.RekamMedisRepo
	antrianRepo    repositories.AntrianRepo
	jadwalRepo     repositories.JadwalRepo
	pasienRepo     repositories.PasienRepo
	billingService *BillingService
	db             *sql.DB
}

func NewRekamMedisService(
	rmRepo repositories.RekamMedisRepo,
	antrianRepo repositories.AntrianRepo,
	jadwalRepo repositories.JadwalRepo,
	pasienRepo repositories.PasienRepo,
	billingService *BillingService,
	db *sql.DB,
) *RekamMedisService {
	return &RekamMedisService{
		rmRepo:         rmRepo,
		antrianRepo:    antrianRepo,
		jadwalRepo:     jadwalRepo,
		pasienRepo:     pasienRepo,
		billingService: billingService,
		db:             db,
	}
}

// CreateWithResep creates rekam medis + resep + detail_resep + billing + marks antrian as selesai in one transaction.
func (s *RekamMedisService) CreateWithResep(ctx context.Context, bidanID int, req dto.CreateRekamMedisRequest) (int, int, int, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback()

	var tekananDarah *string
	if req.TekananDarah != "" {
		tekananDarah = &req.TekananDarah
	}
	var kondisiJanin *string
	if req.KondisiJanin != "" {
		kondisiJanin = &req.KondisiJanin
	}
	var catatanTambahan *string
	if req.CatatanTambahan != "" {
		catatanTambahan = &req.CatatanTambahan
	}

	var hpht, hpl, usiaKehamilan, gpa, posisiJanin, metodeKB, tglKembaliKB, namaAnak, tglLahirAnak, jenisVaksin *string
	if req.HPHT != "" {
		hpht = &req.HPHT
	}
	if req.HPL != "" {
		hpl = &req.HPL
	}
	if req.UsiaKehamilan != "" {
		usiaKehamilan = &req.UsiaKehamilan
	}
	if req.GPA != "" {
		gpa = &req.GPA
	}
	if req.PosisiJanin != "" {
		posisiJanin = &req.PosisiJanin
	}
	if req.MetodeKB != "" {
		metodeKB = &req.MetodeKB
	}
	if req.TanggalKembaliKB != "" {
		tglKembaliKB = &req.TanggalKembaliKB
	}
	if req.NamaAnak != "" {
		namaAnak = &req.NamaAnak
	}
	if req.TanggalLahirAnak != "" {
		tglLahirAnak = &req.TanggalLahirAnak
	}
	if req.JenisVaksin != "" {
		jenisVaksin = &req.JenisVaksin
	}

	details := make([]struct {
		ObatID      int
		Jumlah      int
		Dosis       string
		AturanPakai string
		Catatan     *string
	}, len(req.Resep))
	for i, d := range req.Resep {
		details[i].ObatID = d.ObatID
		details[i].Jumlah = d.Jumlah
		details[i].Dosis = d.Dosis
		details[i].AturanPakai = d.AturanPakai
		if d.Catatan != "" {
			cat := d.Catatan
			details[i].Catatan = &cat
		}
	}

	params := repositories.CreateRekamMedisParams{
		AntrianID:         req.AntrianID,
		BidanID:           bidanID,
		KategoriKunjungan: req.KategoriKunjungan,
		KeluhanUtama:      req.KeluhanUtama,
		HPHT:              hpht,
		HPL:               hpl,
		UsiaKehamilan:     usiaKehamilan,
		GPA:               gpa,
		TekananDarah:      tekananDarah,
		BeratBadan:        req.BeratBadan,
		TinggiBadan:       req.TinggiBadan,
		LingkarKepala:     req.LingkarKepala,
		SuhuTubuh:         req.SuhuTubuh,
		TinggiFundusUteri: req.TinggiFundusUteri,
		KondisiJanin:      kondisiJanin,
		DJJ:               req.DJJ,
		LILA:              req.LILA,
		PosisiJanin:       posisiJanin,
		MetodeKB:          metodeKB,
		TanggalKembaliKB:  tglKembaliKB,
		NamaAnak:          namaAnak,
		TanggalLahirAnak:  tglLahirAnak,
		JenisVaksin:       jenisVaksin,
		CatatanTambahan:   catatanTambahan,
		Details:           details,
	}

	rmID, resepID, err := s.rmRepo.CreateWithParamsTx(ctx, tx, params)
	if err != nil {
		return 0, 0, 0, err
	}

	err = s.antrianRepo.UpdateStatusTx(ctx, tx, req.AntrianID, "selesai")
	if err != nil {
		return 0, 0, 0, err
	}

	// Retrieve antrian and pasien ID
	antrian, err := s.antrianRepo.FindByID(ctx, req.AntrianID)
	if err != nil || antrian == nil {
		return 0, 0, 0, fmt.Errorf("antrian tidak ditemukan")
	}
	pasienID := antrian.PasienID

	// Update pregnancy status if provided or if categorized as ANC
	if req.IsHamil != nil {
		err = s.pasienRepo.UpdateIsHamilTx(ctx, tx, pasienID, *req.IsHamil)
		if err != nil {
			return 0, 0, 0, fmt.Errorf("update status kehamilan: %w", err)
		}
	} else if req.KategoriKunjungan == "anc" {
		_ = s.pasienRepo.UpdateIsHamilTx(ctx, tx, pasienID, true)
	}

	// Auto-generate invoice/billing for the examination and prescription
	var tagihanID int
	if s.billingService != nil {
		tagihanID, err = s.billingService.CreateTagihanFromExamTx(ctx, tx, pasienID, req.AntrianID, rmID, req.LayananIDs, req.Resep)
		if err != nil {
			return 0, 0, 0, fmt.Errorf("create billing: %w", err)
		}

		// Direct Settlement if requested (1-Click Cash / QRIS Settle)
		if req.BayarLangsung && tagihanID > 0 {
			metode := "tunai"
			if req.MetodePembayaran != "" {
				metode = req.MetodePembayaran
			}
			var totalTagihan float64
			_ = tx.QueryRowContext(ctx, "SELECT total_tagihan FROM tagihan WHERE id = ?", tagihanID).Scan(&totalTagihan)
			jml := totalTagihan
			if req.JumlahBayar != nil && *req.JumlahBayar > 0 {
				jml = *req.JumlahBayar
			}
			kembalian := 0.0
			if jml >= totalTagihan {
				kembalian = jml - totalTagihan
			}
			_ = s.billingService.UpdatePembayaranTx(ctx, tx, tagihanID, jml, kembalian, metode, req.CatatanPembayaran)
		}
	}

	// Auto-create control schedule if requested or if KB return date is present
	effectiveControlDate := req.TanggalKontrol
	effectiveCatatan := req.CatatanKontrol
	if req.PerluKontrol && effectiveControlDate != "" {
		// keep as is
	} else if req.TanggalKembaliKB != "" && (req.KategoriKunjungan == "kb" || req.MetodeKB != "") {
		effectiveControlDate = req.TanggalKembaliKB
		effectiveCatatan = fmt.Sprintf("Kontrol / Suntik KB Kembali (%s)", req.MetodeKB)
	}

	if effectiveControlDate != "" {
		tanggalKontrol, err := time.Parse("2006-01-02", effectiveControlDate)
		if err == nil {
			var catatanPtr *string
			if effectiveCatatan != "" {
				catatanPtr = &effectiveCatatan
			} else {
				def := "Kontrol Rutin"
				catatanPtr = &def
			}
			_, _ = s.jadwalRepo.CreateTx(ctx, tx, pasienID, bidanID, tanggalKontrol, catatanPtr)
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, 0, 0, fmt.Errorf("commit transaction: %w", err)
	}

	return rmID, resepID, tagihanID, nil
}

// GetBukuKIAPasien compiles the complete digital maternal & child health card
func (s *RekamMedisService) GetBukuKIAPasien(ctx context.Context, pasienID int) (*dto.BukuKIAResponse, error) {
	pasien, err := s.pasienRepo.FindByID(ctx, pasienID)
	if err != nil || pasien == nil {
		return nil, fmt.Errorf("pasien tidak ditemukan: %w", err)
	}

	records, _, err := s.rmRepo.FindByPasienID(ctx, pasienID, 100, 0)
	if err != nil {
		return nil, fmt.Errorf("ambil riwayat rekam medis: %w", err)
	}

	resp := &dto.BukuKIAResponse{
		PasienID:           pasien.ID,
		NamaPasien:         pasien.NamaLengkap,
		TanggalLahir:       pasien.TanggalLahir.Format("2006-01-02"),
		Umur:               pasien.Umur,
		GolonganDarah:      "",
		IsHamil:            pasien.IsHamil,
		RiwayatANC:         []models.RekamMedis{},
		RiwayatKB:          []models.RekamMedis{},
		RiwayatImunisasi:   []models.RekamMedis{},
		ImunisasiChecklist: []dto.ImunisasiStatus{},
	}
	if pasien.GolonganDarah != nil {
		resp.GolonganDarah = *pasien.GolonganDarah
	}

	// Filter and categorize records
	for _, r := range records {
		kat := strings.ToLower(r.KategoriKunjungan)
		if kat == "anc" || (r.HPHT != nil && *r.HPHT != "") || (r.GPA != nil && *r.GPA != "") || (r.TinggiFundusUteri != nil && *r.TinggiFundusUteri > 0) {
			resp.RiwayatANC = append(resp.RiwayatANC, r)
		}
		if kat == "kb" || (r.MetodeKB != nil && *r.MetodeKB != "") {
			resp.RiwayatKB = append(resp.RiwayatKB, r)
		}
		if kat == "imunisasi" || (r.JenisVaksin != nil && *r.JenisVaksin != "") {
			resp.RiwayatImunisasi = append(resp.RiwayatImunisasi, r)
		}
	}

	// Active pregnancy summary
	if len(resp.RiwayatANC) > 0 {
		latestANC := resp.RiwayatANC[0]
		summary := &dto.ANCRecordSummary{
			TanggalPeriksa: latestANC.TanggalKunjungan,
			TFU:            latestANC.TinggiFundusUteri,
			DJJ:            latestANC.DJJ,
			LILA:           latestANC.LILA,
			BeratBadan:     latestANC.BeratBadan,
		}
		if latestANC.HPHT != nil {
			summary.HPHT = *latestANC.HPHT
		}
		if latestANC.HPL != nil {
			summary.HPL = *latestANC.HPL
		}
		if latestANC.UsiaKehamilan != nil {
			summary.UsiaKehamilan = *latestANC.UsiaKehamilan
		}
		if latestANC.GPA != nil {
			summary.GPA = *latestANC.GPA
		}
		if latestANC.TekananDarah != nil {
			summary.TekananDarah = *latestANC.TekananDarah
		}
		if latestANC.PosisiJanin != nil {
			summary.PosisiJanin = *latestANC.PosisiJanin
		}
		resp.KehamilanAktif = summary
	}

	// Active KB summary
	if len(resp.RiwayatKB) > 0 {
		latestKB := resp.RiwayatKB[0]
		kbSum := &dto.KBRecordSummary{
			TanggalPasang: latestKB.TanggalKunjungan,
		}
		if latestKB.MetodeKB != nil {
			kbSum.MetodeKB = *latestKB.MetodeKB
		}
		if latestKB.TanggalKembaliKB != nil {
			kbSum.TanggalKembaliKB = *latestKB.TanggalKembaliKB
		}
		if latestKB.CatatanTambahan != nil {
			kbSum.Catatan = *latestKB.CatatanTambahan
		}
		resp.KBRecord = kbSum
	}

	// Standard Kemenkes Immunization Schedule
	standardVaksin := []struct {
		Vaksin          string
		UsiaRekomendasi string
	}{
		{"Hepatitis B (HB0)", "0 - 24 Jam"},
		{"BCG", "1 Bulan"},
		{"Polio 1", "1 Bulan"},
		{"DPT-HB-Hib 1", "2 Bulan"},
		{"Polio 2", "2 Bulan"},
		{"PCV 1", "2 Bulan"},
		{"Rotavirus 1", "2 Bulan"},
		{"DPT-HB-Hib 2", "3 Bulan"},
		{"Polio 3", "3 Bulan"},
		{"PCV 2", "3 Bulan"},
		{"DPT-HB-Hib 3", "4 Bulan"},
		{"Polio 4 (IPV)", "4 Bulan"},
		{"Campak-Rubella (MR)", "9 Bulan"},
		{"PCV 3", "12 Bulan"},
		{"DPT-HB-Hib Lanjutan", "18 Bulan"},
		{"MR Lanjutan", "18 Bulan"},
	}

	for _, v := range standardVaksin {
		status := dto.ImunisasiStatus{
			Vaksin:          v.Vaksin,
			UsiaRekomendasi: v.UsiaRekomendasi,
			SudahDiberikan:   false,
		}

		for _, rec := range resp.RiwayatImunisasi {
			if rec.JenisVaksin != nil && strings.Contains(strings.ToLower(*rec.JenisVaksin), strings.ToLower(v.Vaksin)) {
				status.SudahDiberikan = true
				tgl := rec.TanggalKunjungan
				status.TanggalDiberikan = &tgl
				if rec.NamaAnak != nil {
					status.Keterangan = fmt.Sprintf("Untuk: %s", *rec.NamaAnak)
				}
				break
			}
		}
		resp.ImunisasiChecklist = append(resp.ImunisasiChecklist, status)
	}

	return resp, nil
}
