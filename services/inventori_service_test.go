package services

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestInventori_StokMasuk_Success(t *testing.T) {
	repo := NewMockInventoriRepo()
	s := NewInventoriService(repo)
	ctx := context.Background()

	// Seed an initial medicine and inventory
	tgl := time.Date(2028, 6, 30, 0, 0, 0, 0, time.UTC)
	batch := "BTH-202610-001"
	_, _ = repo.CreateObatWithInventori(ctx, "Asam Folat 400 mcg", "Vitamin & Suplemen", "tablet", 50, 100, &tgl, &batch)

	// Add 50 incoming stock (Mutasi Masuk)
	err := s.StokMasuk(ctx, 1, 1, 50, "Penerimaan pengadaan baru", "2028-12-31", "BTH-202610-002")
	if err != nil {
		t.Fatalf("unexpected error adding incoming stock: %v", err)
	}

	inv := repo.InventoriMap[1]
	if inv.JumlahStok != 150 {
		t.Fatalf("expected stock 150 (100 + 50), got %d", inv.JumlahStok)
	}
	if *inv.BatchNumber != "BTH-202610-002" {
		t.Fatalf("expected updated batch number, got %s", *inv.BatchNumber)
	}
	if len(repo.Riwayat) != 1 {
		t.Fatalf("expected 1 riwayat transaction, got %d", len(repo.Riwayat))
	}
	if repo.Riwayat[0].JenisTransaksi != "masuk" || repo.Riwayat[0].Jumlah != 50 {
		t.Fatalf("riwayat record mismatch: %+v", repo.Riwayat[0])
	}
}

func TestInventori_StokMasuk_InvalidDateFormat(t *testing.T) {
	repo := NewMockInventoriRepo()
	s := NewInventoriService(repo)
	ctx := context.Background()

	tgl := time.Now()
	_, _ = repo.CreateObatWithInventori(ctx, "Paracetamol 500 mg", "Analgesik", "tablet", 50, 100, &tgl, nil)

	// Try invalid date format "31-12-2028" instead of "YYYY-MM-DD"
	err := s.StokMasuk(ctx, 1, 1, 20, "Testing format", "31/12/2028", "BTH-ERR")
	if err == nil {
		t.Fatal("expected error on invalid date format, got nil")
	}
	if !strings.Contains(err.Error(), "format tanggal kadaluarsa tidak valid") {
		t.Fatalf("expected invalid date format message, got: %v", err)
	}
}

func TestInventori_StokKeluar_Success(t *testing.T) {
	repo := NewMockInventoriRepo()
	s := NewInventoriService(repo)
	ctx := context.Background()

	tgl := time.Date(2028, 6, 30, 0, 0, 0, 0, time.UTC)
	batch := "BTH-001"
	_, _ = repo.CreateObatWithInventori(ctx, "Amoxicillin 500 mg", "Antibiotik", "kapsul", 30, 80, &tgl, &batch)

	// Mutasi Keluar 15 units
	err := s.StokKeluar(ctx, 1, 1, 15, "Pengeluaran resep pasien")
	if err != nil {
		t.Fatalf("unexpected error on stock out: %v", err)
	}

	inv := repo.InventoriMap[1]
	if inv.JumlahStok != 65 {
		t.Fatalf("expected stock 65 (80 - 15), got %d", inv.JumlahStok)
	}
	if len(repo.Riwayat) != 1 {
		t.Fatalf("expected 1 riwayat record, got %d", len(repo.Riwayat))
	}
	if repo.Riwayat[0].JenisTransaksi != "keluar" || repo.Riwayat[0].Jumlah != 15 {
		t.Fatalf("riwayat record mismatch: %+v", repo.Riwayat[0])
	}
}

func TestInventori_StokKeluar_InsufficientStock(t *testing.T) {
	repo := NewMockInventoriRepo()
	s := NewInventoriService(repo)
	ctx := context.Background()

	tgl := time.Now()
	_, _ = repo.CreateObatWithInventori(ctx, "Oksitosin Injeksi", "Uterotonika", "ampul", 10, 5, &tgl, nil)

	// Try to take out 10 when stock is only 5
	err := s.StokKeluar(ctx, 1, 1, 10, "Percobaan over-dispense")
	if err == nil {
		t.Fatal("expected error on insufficient stock, got nil")
	}
	if !strings.Contains(err.Error(), "stok tidak mencukupi") {
		t.Fatalf("expected insufficient stock message, got: %v", err)
	}

	// Stock must not change or turn negative
	inv := repo.InventoriMap[1]
	if inv.JumlahStok != 5 {
		t.Fatalf("expected stock to remain 5, got %d", inv.JumlahStok)
	}
}
