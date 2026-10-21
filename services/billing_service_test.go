package services

import (
	"context"
	"strings"
	"testing"

	"ic-plus-backend/dto"
	"ic-plus-backend/models"
)

func TestBilling_GenerateInvoiceNumber(t *testing.T) {
	s := NewBillingService(NewMockBillingRepo(), nil)
	inv := s.GenerateInvoiceNumber()
	if !strings.HasPrefix(inv, "INV-") {
		t.Fatalf("expected invoice number starting with INV-, got %s", inv)
	}
	parts := strings.Split(inv, "-")
	if len(parts) != 3 {
		t.Fatalf("expected 3 parts separated by hyphen, got %d", len(parts))
	}
}

func TestBilling_CreateAndGetTarifLayanan(t *testing.T) {
	repo := NewMockBillingRepo()
	s := NewBillingService(repo, nil)
	ctx := context.Background()

	id, err := s.CreateTarifLayanan(ctx, dto.CreateTarifLayananRequest{
		NamaLayanan: "Pemeriksaan USG 2D",
		Kategori:    "anc",
		Biaya:       120000,
		Deskripsi:   "Pemeriksaan USG kandungan dasar",
	})
	if err != nil {
		t.Fatalf("unexpected error creating tarif: %v", err)
	}
	if id != 1 {
		t.Fatalf("expected tarif ID 1, got %d", id)
	}

	tarifs, err := s.GetTarifLayanan(ctx, true)
	if err != nil {
		t.Fatalf("unexpected error fetching tarif: %v", err)
	}
	if len(tarifs) != 1 {
		t.Fatalf("expected 1 active tarif, got %d", len(tarifs))
	}
	if tarifs[0].NamaLayanan != "Pemeriksaan USG 2D" || tarifs[0].Biaya != 120000 {
		t.Fatalf("tarif properties mismatch: %+v", tarifs[0])
	}
}

func TestBilling_BayarTagihan_Tunai_Success(t *testing.T) {
	repo := NewMockBillingRepo()
	s := NewBillingService(repo, nil)
	ctx := context.Background()

	// Seed an unpaid bill of 85,000
	tagihan := models.Tagihan{
		NoInvoice:        "INV-20261018-000001",
		PasienID:         1,
		TotalLayanan:     50000,
		TotalObat:        35000,
		TotalTagihan:     85000,
		JumlahBayar:      0,
		Kembalian:        0,
		StatusPembayaran: "belum_lunas",
	}
	tagihanID, _ := repo.CreateTagihanTx(ctx, nil, tagihan, nil)

	// Pay with 100,000 cash (Tunai)
	err := s.BayarTagihan(ctx, tagihanID, dto.BayarTagihanRequest{
		JumlahBayar:      100000,
		MetodePembayaran: "tunai",
	})
	if err != nil {
		t.Fatalf("unexpected error paying bill: %v", err)
	}

	paid, _ := repo.GetTagihanByID(ctx, tagihanID)
	if paid.StatusPembayaran != "lunas" {
		t.Fatalf("expected status lunas, got %s", paid.StatusPembayaran)
	}
	if paid.JumlahBayar != 100000 {
		t.Fatalf("expected jumlah_bayar 100000, got %f", paid.JumlahBayar)
	}
	if paid.Kembalian != 15000 {
		t.Fatalf("expected kembalian 15000, got %f", paid.Kembalian)
	}
}

func TestBilling_BayarTagihan_Tunai_Underpaid(t *testing.T) {
	repo := NewMockBillingRepo()
	s := NewBillingService(repo, nil)
	ctx := context.Background()

	// Seed bill of 50,000
	tagihan := models.Tagihan{
		NoInvoice:        "INV-20261018-000002",
		PasienID:         1,
		TotalTagihan:     50000,
		StatusPembayaran: "belum_lunas",
	}
	tagihanID, _ := repo.CreateTagihanTx(ctx, nil, tagihan, nil)

	// Attempt underpayment with 40,000 cash
	err := s.BayarTagihan(ctx, tagihanID, dto.BayarTagihanRequest{
		JumlahBayar:      40000,
		MetodePembayaran: "tunai",
	})
	if err == nil {
		t.Fatal("expected error on underpayment, but got nil")
	}
	if !strings.Contains(err.Error(), "kurang dari total tagihan") {
		t.Fatalf("expected underpaid error message, got: %v", err)
	}

	// Verify bill remains belum_lunas
	unpaid, _ := repo.GetTagihanByID(ctx, tagihanID)
	if unpaid.StatusPembayaran != "belum_lunas" {
		t.Fatalf("expected status to remain belum_lunas, got %s", unpaid.StatusPembayaran)
	}
}

func TestBilling_BayarTagihan_NonTunai(t *testing.T) {
	repo := NewMockBillingRepo()
	s := NewBillingService(repo, nil)
	ctx := context.Background()

	tagihan := models.Tagihan{
		NoInvoice:        "INV-20261018-000003",
		PasienID:         2,
		TotalTagihan:     75000,
		StatusPembayaran: "belum_lunas",
	}
	tagihanID, _ := repo.CreateTagihanTx(ctx, nil, tagihan, nil)

	// Pay with QRIS
	err := s.BayarTagihan(ctx, tagihanID, dto.BayarTagihanRequest{
		MetodePembayaran: "qris",
	})
	if err != nil {
		t.Fatalf("unexpected error paying via QRIS: %v", err)
	}

	paid, _ := repo.GetTagihanByID(ctx, tagihanID)
	if paid.StatusPembayaran != "lunas" {
		t.Fatalf("expected status lunas, got %s", paid.StatusPembayaran)
	}
	if paid.JumlahBayar != 75000 {
		t.Fatalf("expected jumlah_bayar 75000, got %f", paid.JumlahBayar)
	}
	if paid.Kembalian != 0 {
		t.Fatalf("expected kembalian 0 for non-cash, got %f", paid.Kembalian)
	}
}

func TestBilling_BayarTagihan_AlreadyPaid(t *testing.T) {
	repo := NewMockBillingRepo()
	s := NewBillingService(repo, nil)
	ctx := context.Background()

	tagihan := models.Tagihan{
		NoInvoice:        "INV-20261018-000004",
		PasienID:         3,
		TotalTagihan:     30000,
		StatusPembayaran: "lunas", // already settled
	}
	tagihanID, _ := repo.CreateTagihanTx(ctx, nil, tagihan, nil)

	err := s.BayarTagihan(ctx, tagihanID, dto.BayarTagihanRequest{
		JumlahBayar:      30000,
		MetodePembayaran: "tunai",
	})
	if err == nil {
		t.Fatal("expected error when trying to pay already paid bill, got nil")
	}
	if !strings.Contains(err.Error(), "sudah lunas") {
		t.Fatalf("expected 'sudah lunas' error message, got: %v", err)
	}
}

func TestBilling_BayarTagihan_NotFound(t *testing.T) {
	repo := NewMockBillingRepo()
	s := NewBillingService(repo, nil)
	ctx := context.Background()

	err := s.BayarTagihan(ctx, 99999, dto.BayarTagihanRequest{
		JumlahBayar:      50000,
		MetodePembayaran: "tunai",
	})
	if err == nil {
		t.Fatal("expected error on non-existent bill, got nil")
	}
}
