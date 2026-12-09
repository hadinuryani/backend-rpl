package repositories

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"ic-plus-backend/models"
)

type PengeluaranRepo interface {
	Create(ctx context.Context, p *models.PengeluaranKas) (int, error)
	CreateTx(ctx context.Context, tx *sql.Tx, p *models.PengeluaranKas) (int, error)
	FindAll(ctx context.Context, kategoriKey, search string, limit, offset int) ([]models.PengeluaranKas, int, error)
	Delete(ctx context.Context, id int) error
	GetTotalNominal(ctx context.Context) (float64, error)
}

type PengeluaranRepository struct {
	db *sql.DB
}

func NewPengeluaranRepository(db *sql.DB) *PengeluaranRepository {
	return &PengeluaranRepository{db: db}
}

func (r *PengeluaranRepository) Create(ctx context.Context, p *models.PengeluaranKas) (int, error) {
	return r.CreateTx(ctx, nil, p)
}

func (r *PengeluaranRepository) CreateTx(ctx context.Context, tx *sql.Tx, p *models.PengeluaranKas) (int, error) {
	p.KodePengeluaran = strings.TrimSpace(p.KodePengeluaran)
	p.Tanggal = strings.TrimSpace(p.Tanggal)
	p.Waktu = strings.TrimSpace(p.Waktu)
	p.NoBukti = strings.TrimSpace(p.NoBukti)
	p.Kategori = strings.TrimSpace(p.Kategori)
	p.KategoriKey = strings.TrimSpace(p.KategoriKey)
	p.Deskripsi = strings.TrimSpace(p.Deskripsi)
	p.Penerima = strings.TrimSpace(p.Penerima)
	p.MetodeBayar = strings.TrimSpace(p.MetodeBayar)
	p.Petugas = strings.TrimSpace(p.Petugas)
	p.Status = strings.TrimSpace(p.Status)

	if p.KodePengeluaran == "" {
		p.KodePengeluaran = fmt.Sprintf("EXP-%d-%04d", time.Now().Year(), time.Now().UnixNano()%10000)
	}
	if p.Tanggal == "" {
		p.Tanggal = time.Now().Format("2006-01-02")
	}
	if p.Waktu == "" {
		loc, _ := time.LoadLocation("Asia/Jakarta")
		p.Waktu = time.Now().In(loc).Format("15:04") + " WIB"
	}
	if p.KategoriKey == "" {
		p.KategoriKey = "operasional"
	}
	if p.MetodeBayar == "" {
		p.MetodeBayar = "Tunai Kas"
	}
	if p.Status == "" {
		p.Status = "Lunas"
	}

	query := `
		INSERT INTO pengeluaran_kas (
			bidan_id, kode_pengeluaran, tanggal, waktu, no_bukti,
			kategori, kategori_key, deskripsi, penerima, nominal,
			metode_bayar, petugas, status
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	var res sql.Result
	var err error
	if tx != nil {
		res, err = tx.ExecContext(ctx, query,
			p.BidanID, p.KodePengeluaran, p.Tanggal, p.Waktu, p.NoBukti,
			p.Kategori, p.KategoriKey, p.Deskripsi, p.Penerima, p.Nominal,
			p.MetodeBayar, p.Petugas, p.Status)
	} else {
		res, err = r.db.ExecContext(ctx, query,
			p.BidanID, p.KodePengeluaran, p.Tanggal, p.Waktu, p.NoBukti,
			p.Kategori, p.KategoriKey, p.Deskripsi, p.Penerima, p.Nominal,
			p.MetodeBayar, p.Petugas, p.Status)
	}
	if err != nil {
		return 0, fmt.Errorf("insert pengeluaran_kas: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	p.ID = int(id)
	return int(id), nil
}

func (r *PengeluaranRepository) FindAll(ctx context.Context, kategoriKey, search string, limit, offset int) ([]models.PengeluaranKas, int, error) {
	kategoriKey = strings.TrimSpace(kategoriKey)
	search = strings.TrimSpace(search)
	var total int
	err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM pengeluaran_kas
		WHERE (? = '' OR ? = 'semua' OR kategori_key = ?)
		  AND (? = '' OR deskripsi LIKE CONCAT('%', ?, '%') OR penerima LIKE CONCAT('%', ?, '%') OR no_bukti LIKE CONCAT(?, '%') OR kode_pengeluaran LIKE CONCAT(?, '%'))
	`, kategoriKey, kategoriKey, kategoriKey, search, search, search, search, search).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("count pengeluaran: %w", err)
	}

	rows, err := r.db.QueryContext(ctx, `
		SELECT id, bidan_id, kode_pengeluaran, DATE_FORMAT(tanggal, '%Y-%m-%d'), COALESCE(waktu, ''),
		       COALESCE(no_bukti, ''), kategori, kategori_key, deskripsi, penerima, nominal,
		       metode_bayar, COALESCE(petugas, 'Bidan Indah, S.Tr.Keb'), status, created_at
		FROM pengeluaran_kas
		WHERE (? = '' OR ? = 'semua' OR kategori_key = ?)
		  AND (? = '' OR deskripsi LIKE CONCAT('%', ?, '%') OR penerima LIKE CONCAT('%', ?, '%') OR no_bukti LIKE CONCAT(?, '%') OR kode_pengeluaran LIKE CONCAT(?, '%'))
		ORDER BY tanggal DESC, created_at DESC
		LIMIT ? OFFSET ?
	`, kategoriKey, kategoriKey, kategoriKey, search, search, search, search, search, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("query pengeluaran: %w", err)
	}
	defer rows.Close()

	var list []models.PengeluaranKas
	for rows.Next() {
		var item models.PengeluaranKas
		var bidanID sql.NullInt32
		if err := rows.Scan(
			&item.ID, &bidanID, &item.KodePengeluaran, &item.Tanggal, &item.Waktu,
			&item.NoBukti, &item.Kategori, &item.KategoriKey, &item.Deskripsi, &item.Penerima, &item.Nominal,
			&item.MetodeBayar, &item.Petugas, &item.Status, &item.CreatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scan pengeluaran: %w", err)
		}
		if bidanID.Valid {
			v := int(bidanID.Int32)
			item.BidanID = &v
		}
		list = append(list, item)
	}
	return list, total, rows.Err()
}

func (r *PengeluaranRepository) Delete(ctx context.Context, id int) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM pengeluaran_kas WHERE id = ?`, id)
	return err
}

func (r *PengeluaranRepository) GetTotalNominal(ctx context.Context) (float64, error) {
	var total float64
	err := r.db.QueryRowContext(ctx, `SELECT COALESCE(SUM(nominal), 0) FROM pengeluaran_kas`).Scan(&total)
	return total, err
}
