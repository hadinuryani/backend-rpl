package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"ic-plus-backend/dto"
	"ic-plus-backend/models"
)

// MockUserRepo implements repositories.UserRepo for unit testing
type MockUserRepo struct {
	Users        map[int]*models.User
	UsersByEmail map[string]*models.User
	NextID       int
	OTPStore     map[int]struct {
		Code    string
		Expired time.Time
	}
	ErrorToReturn error
}

func NewMockUserRepo() *MockUserRepo {
	return &MockUserRepo{
		Users:        make(map[int]*models.User),
		UsersByEmail: make(map[string]*models.User),
		NextID:       1,
		OTPStore: make(map[int]struct {
			Code    string
			Expired time.Time
		}),
	}
}

func (m *MockUserRepo) Create(ctx context.Context, email, passwordHash, role string) (*models.User, error) {
	if m.ErrorToReturn != nil {
		return nil, m.ErrorToReturn
	}
	if _, ok := m.UsersByEmail[email]; ok {
		return nil, errors.New("email already exists")
	}
	user := &models.User{
		ID:           m.NextID,
		Email:        email,
		PasswordHash: passwordHash,
		Role:         role,
		IsActive:     true,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	m.Users[m.NextID] = user
	m.UsersByEmail[email] = user
	m.NextID++
	return user, nil
}

func (m *MockUserRepo) CreateTx(ctx context.Context, tx *sql.Tx, email, passwordHash, role string) (*models.User, error) {
	return m.Create(ctx, email, passwordHash, role)
}

func (m *MockUserRepo) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	if m.ErrorToReturn != nil {
		return nil, m.ErrorToReturn
	}
	return m.UsersByEmail[email], nil
}

func (m *MockUserRepo) FindByID(ctx context.Context, id int) (*models.User, error) {
	if m.ErrorToReturn != nil {
		return nil, m.ErrorToReturn
	}
	return m.Users[id], nil
}

func (m *MockUserRepo) StoreOTP(ctx context.Context, userID int, otpCode string, expiredAt time.Time) error {
	if m.ErrorToReturn != nil {
		return m.ErrorToReturn
	}
	m.OTPStore[userID] = struct {
		Code    string
		Expired time.Time
	}{Code: otpCode, Expired: expiredAt}
	return nil
}

func (m *MockUserRepo) FindByIDAndOTP(ctx context.Context, userID int, otpCode string) (*models.User, error) {
	if m.ErrorToReturn != nil {
		return nil, m.ErrorToReturn
	}
	otp, ok := m.OTPStore[userID]
	if !ok || otp.Code != otpCode || otp.Expired.Before(time.Now()) {
		return nil, nil
	}
	return m.Users[userID], nil
}

func (m *MockUserRepo) UpdatePassword(ctx context.Context, userID int, passwordHash string) error {
	if m.ErrorToReturn != nil {
		return m.ErrorToReturn
	}
	if user, ok := m.Users[userID]; ok {
		user.PasswordHash = passwordHash
		user.UpdatedAt = time.Now()
		return nil
	}
	return errors.New("user not found")
}

// MockPasienRepo implements repositories.PasienRepo
type MockPasienRepo struct {
	Pasiens       map[int]*models.Pasien
	PasiensByWa   map[string]*models.Pasien
	PasiensByUser map[int]*models.Pasien
	NextID        int
	ErrorToReturn error
}

func NewMockPasienRepo() *MockPasienRepo {
	return &MockPasienRepo{
		Pasiens:       make(map[int]*models.Pasien),
		PasiensByWa:   make(map[string]*models.Pasien),
		PasiensByUser: make(map[int]*models.Pasien),
		NextID:        1,
	}
}

func (m *MockPasienRepo) Create(ctx context.Context, userID int, nama string, tglLahir time.Time, jenisKelamin, alamat, noWa string, golDarah *string) (*models.Pasien, error) {
	if m.ErrorToReturn != nil {
		return nil, m.ErrorToReturn
	}
	pasien := &models.Pasien{
		ID:            m.NextID,
		UserID:        userID,
		NamaLengkap:   nama,
		TanggalLahir:  tglLahir,
		JenisKelamin:  jenisKelamin,
		Alamat:        &alamat,
		NoWa:          noWa,
		GolonganDarah: golDarah,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}
	m.Pasiens[m.NextID] = pasien
	m.PasiensByWa[noWa] = pasien
	m.PasiensByUser[userID] = pasien
	m.NextID++
	return pasien, nil
}

func (m *MockPasienRepo) CreateByBidan(ctx context.Context, tx *sql.Tx, nama string, tglLahir time.Time, jenisKelamin, alamat, noWa string, golDarah *string, userID int) (*models.Pasien, error) {
	return m.Create(ctx, userID, nama, tglLahir, jenisKelamin, alamat, noWa, golDarah)
}

func (m *MockPasienRepo) FindByUserID(ctx context.Context, userID int) (*models.Pasien, error) {
	if m.ErrorToReturn != nil {
		return nil, m.ErrorToReturn
	}
	return m.PasiensByUser[userID], nil
}

func (m *MockPasienRepo) FindByID(ctx context.Context, id int) (*models.Pasien, error) {
	if m.ErrorToReturn != nil {
		return nil, m.ErrorToReturn
	}
	return m.Pasiens[id], nil
}

func (m *MockPasienRepo) FindByNoWa(ctx context.Context, noWa string) (*models.Pasien, error) {
	if m.ErrorToReturn != nil {
		return nil, m.ErrorToReturn
	}
	return m.PasiensByWa[noWa], nil
}

func (m *MockPasienRepo) Update(ctx context.Context, id int, nama string, tglLahir time.Time, jenisKelamin, alamat, noWa string, golDarah *string) error {
	if m.ErrorToReturn != nil {
		return m.ErrorToReturn
	}
	p, ok := m.Pasiens[id]
	if !ok {
		return errors.New("pasien not found")
	}
	p.NamaLengkap = nama
	p.TanggalLahir = tglLahir
	p.JenisKelamin = jenisKelamin
	p.Alamat = &alamat
	p.NoWa = noWa
	p.GolonganDarah = golDarah
	p.UpdatedAt = time.Now()
	return nil
}

func (m *MockPasienRepo) FindAll(ctx context.Context, search string, limit, offset int) ([]models.Pasien, int, error) {
	if m.ErrorToReturn != nil {
		return nil, 0, m.ErrorToReturn
	}
	var res []models.Pasien
	for _, p := range m.Pasiens {
		res = append(res, *p)
	}
	return res, len(res), nil
}

func (m *MockPasienRepo) UpdateDetail(ctx context.Context, id int, nama string, tglLahir time.Time, jenisKelamin, alamat, noWa string, golDarah, nik, kategori, alergi *string) error {
	p, ok := m.Pasiens[id]
	if ok && alergi != nil {
		p.RiwayatAlergi = alergi
	}
	return m.Update(ctx, id, nama, tglLahir, jenisKelamin, alamat, noWa, golDarah)
}

func (m *MockPasienRepo) UpdateDetailTx(ctx context.Context, tx *sql.Tx, id int, nama string, tglLahir time.Time, jenisKelamin, alamat, noWa string, golDarah, nik, kategori, alergi *string) error {
	return m.UpdateDetail(ctx, id, nama, tglLahir, jenisKelamin, alamat, noWa, golDarah, nik, kategori, alergi)
}

func (m *MockPasienRepo) UpdateIsHamil(ctx context.Context, id int, isHamil bool) error {
	if m.ErrorToReturn != nil {
		return m.ErrorToReturn
	}
	p, ok := m.Pasiens[id]
	if !ok {
		return errors.New("pasien not found")
	}
	p.IsHamil = isHamil
	return nil
}

func (m *MockPasienRepo) UpdateIsHamilTx(ctx context.Context, tx *sql.Tx, id int, isHamil bool) error {
	return m.UpdateIsHamil(ctx, id, isHamil)
}

func (m *MockPasienRepo) UpdateExtendedProfile(ctx context.Context, id int, kontakDaruratNama, kontakDaruratHp, namaSuami *string) error {
	if m.ErrorToReturn != nil {
		return m.ErrorToReturn
	}
	p, ok := m.Pasiens[id]
	if !ok {
		return errors.New("pasien not found")
	}
	p.KontakDaruratNama = kontakDaruratNama
	p.KontakDaruratHp = kontakDaruratHp
	p.NamaSuami = namaSuami
	p.UpdatedAt = time.Now()
	return nil
}

func (m *MockPasienRepo) UpdateExtendedProfileTx(ctx context.Context, tx *sql.Tx, id int, kontakDaruratNama, kontakDaruratHp, namaSuami *string) error {
	return m.UpdateExtendedProfile(ctx, id, kontakDaruratNama, kontakDaruratHp, namaSuami)
}

// MockAntrianRepo implements repositories.AntrianRepo
type MockAntrianRepo struct {
	CountTodayVal int
	CreateVal     *models.Antrian
	ErrorToReturn error
}

func (m *MockAntrianRepo) CountToday(ctx context.Context, dateStr string) (int, error) {
	return m.CountTodayVal, m.ErrorToReturn
}

func (m *MockAntrianRepo) Create(ctx context.Context, pasienID int, tanggal time.Time, noAntrian, keluhan string, isCito bool, prioritasAlasan *string) (*models.Antrian, error) {
	if m.ErrorToReturn != nil {
		return nil, m.ErrorToReturn
	}
	if m.CreateVal != nil {
		return m.CreateVal, nil
	}
	return &models.Antrian{
		ID:              1,
		PasienID:        pasienID,
		NoAntrian:       noAntrian,
		Keluhan:         keluhan,
		IsCito:          isCito,
		PrioritasAlasan: prioritasAlasan,
		Status:          "menunggu",
	}, nil
}

func (m *MockAntrianRepo) FindByPasienID(ctx context.Context, pasienID, limit, offset int) ([]models.Antrian, int, error) {
	return nil, 0, m.ErrorToReturn
}

func (m *MockAntrianRepo) FindByID(ctx context.Context, id int) (*models.Antrian, error) {
	return nil, m.ErrorToReturn
}

func (m *MockAntrianRepo) FindByIDTx(ctx context.Context, tx *sql.Tx, id int) (*models.Antrian, error) {
	return m.FindByID(ctx, id)
}

func (m *MockAntrianRepo) FindByDateAndStatus(ctx context.Context, dateStr string, status string, limit, offset int) ([]models.Antrian, int, error) {
	return nil, 0, m.ErrorToReturn
}

func (m *MockAntrianRepo) UpdateStatus(ctx context.Context, id int, status string) error {
	return m.ErrorToReturn
}

func (m *MockAntrianRepo) UpdateStatusTx(ctx context.Context, tx *sql.Tx, id int, status string) error {
	return m.ErrorToReturn
}

func (m *MockAntrianRepo) UpdateVisitMeta(ctx context.Context, id int, noRegistrasi, layananNama, layananID, jamJanji, jamHadir, statusKedatangan, catatanPasien string) error {
	return m.ErrorToReturn
}

func (m *MockAntrianRepo) CountActiveByDate(ctx context.Context, dateStr string) (int, error) {
	return m.CountTodayVal, m.ErrorToReturn
}

func (m *MockAntrianRepo) UpdateStatusWithNote(ctx context.Context, id int, status, catatanBidan string) error {
	return m.ErrorToReturn
}

func (m *MockAntrianRepo) CancelWithReason(ctx context.Context, id int, reason, cancelledBy string) error {
	return m.ErrorToReturn
}

func (m *MockAntrianRepo) FindAllBidan(ctx context.Context, statusFilter, search string, limit, offset int) ([]models.Antrian, int, error) {
	return nil, 0, m.ErrorToReturn
}

func (m *MockAntrianRepo) Panggil(ctx context.Context, id int, ruang string) (*models.Antrian, error) {
	return nil, m.ErrorToReturn
}

func (m *MockAntrianRepo) GetDisplayData(ctx context.Context, dateStr string) (currentCalled *models.Antrian, upcoming []models.Antrian, total, waiting, done int, err error) {
	return nil, nil, 0, 0, 0, m.ErrorToReturn
}

func (m *MockAntrianRepo) GetDashboardStats(ctx context.Context, dateStr string) (total, waiting, done int, err error) {
	return 0, 0, 0, m.ErrorToReturn
}

func (m *MockAntrianRepo) GetWeeklyVisitCounts(ctx context.Context, days int) ([]models.WeeklyVisit, error) {
	return nil, m.ErrorToReturn
}

// MockKlinikRepo implements repositories.KlinikRepo
type MockKlinikRepo struct {
	Status        string
	Catatan       string
	ErrorToReturn error
}

func (m *MockKlinikRepo) GetStatus(ctx context.Context) (status string, catatan string, err error) {
	return m.Status, m.Catatan, m.ErrorToReturn
}

func (m *MockKlinikRepo) SetStatus(ctx context.Context, bidanID int, status, catatan string) error {
	if m.ErrorToReturn != nil {
		return m.ErrorToReturn
	}
	m.Status = status
	m.Catatan = catatan
	return nil
}

func (m *MockKlinikRepo) GetStatusString(ctx context.Context) string {
	return m.Status
}

// MockJadwalRepo implements repositories.JadwalRepo
type MockJadwalRepo struct {
	Schedules     map[int]*models.JadwalKontrol
	NextID        int
	ErrorToReturn error
}

func NewMockJadwalRepo() *MockJadwalRepo {
	return &MockJadwalRepo{
		Schedules: make(map[int]*models.JadwalKontrol),
		NextID:    1,
	}
}

func (m *MockJadwalRepo) Create(ctx context.Context, pasienID, bidanID int, tanggal time.Time, catatan *string) (*models.JadwalKontrol, error) {
	if m.ErrorToReturn != nil {
		return nil, m.ErrorToReturn
	}
	jk := &models.JadwalKontrol{
		ID:             m.NextID,
		PasienID:       pasienID,
		BidanID:        bidanID,
		TanggalKontrol: tanggal,
		Catatan:        catatan,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}
	m.Schedules[m.NextID] = jk
	m.NextID++
	return jk, nil
}

func (m *MockJadwalRepo) CreateTx(ctx context.Context, tx *sql.Tx, pasienID, bidanID int, tanggal time.Time, catatan *string) (*models.JadwalKontrol, error) {
	return m.Create(ctx, pasienID, bidanID, tanggal, catatan)
}

func (m *MockJadwalRepo) FindAll(ctx context.Context, limit, offset int) ([]models.JadwalKontrol, int, error) {
	if m.ErrorToReturn != nil {
		return nil, 0, m.ErrorToReturn
	}
	var res []models.JadwalKontrol
	for _, s := range m.Schedules {
		res = append(res, *s)
	}
	return res, len(res), nil
}

func (m *MockJadwalRepo) FindByPasienID(ctx context.Context, pasienID, limit, offset int) ([]models.JadwalKontrol, int, error) {
	if m.ErrorToReturn != nil {
		return nil, 0, m.ErrorToReturn
	}
	var res []models.JadwalKontrol
	for _, s := range m.Schedules {
		if s.PasienID == pasienID {
			res = append(res, *s)
		}
	}
	return res, len(res), nil
}

func (m *MockJadwalRepo) FindUpcomingForNotification(ctx context.Context, targetDate time.Time) ([]models.JadwalKontrol, error) {
	if m.ErrorToReturn != nil {
		return nil, m.ErrorToReturn
	}
	var res []models.JadwalKontrol
	for _, s := range m.Schedules {
		// Compare date strings to simulate our fix
		if s.TanggalKontrol.Format("2006-01-02") == targetDate.Format("2006-01-02") && s.StatusNotifikasi == "belum" {
			res = append(res, *s)
		}
	}
	return res, nil
}

func (m *MockJadwalRepo) Update(ctx context.Context, id int, tanggal time.Time, catatan *string) error {
	if m.ErrorToReturn != nil {
		return m.ErrorToReturn
	}
	if s, ok := m.Schedules[id]; ok {
		s.TanggalKontrol = tanggal
		s.Catatan = catatan
		s.UpdatedAt = time.Now()
		return nil
	}
	return errors.New("schedule not found")
}

func (m *MockJadwalRepo) Delete(ctx context.Context, id int) error {
	if m.ErrorToReturn != nil {
		return m.ErrorToReturn
	}
	delete(m.Schedules, id)
	return nil
}

func (m *MockJadwalRepo) UpdateNotifStatus(ctx context.Context, id int, status string) error {
	if m.ErrorToReturn != nil {
		return m.ErrorToReturn
	}
	if s, ok := m.Schedules[id]; ok {
		s.StatusNotifikasi = status
		s.UpdatedAt = time.Now()
		return nil
	}
	return errors.New("schedule not found")
}

func (m *MockJadwalRepo) FindTodaySchedules(ctx context.Context, dateStr string) ([]models.JadwalKontrol, error) {
	if m.ErrorToReturn != nil {
		return nil, m.ErrorToReturn
	}
	var res []models.JadwalKontrol
	for _, s := range m.Schedules {
		if s.TanggalKontrol.Format("2006-01-02") == dateStr {
			res = append(res, *s)
		}
	}
	return res, nil
}

// MockNotifikasiRepo implements repositories.NotifikasiRepo
type MockNotifikasiRepo struct {
	Notifs        []*models.Notifikasi
	ErrorToReturn error
}

func NewMockNotifikasiRepo() *MockNotifikasiRepo {
	return &MockNotifikasiRepo{
		Notifs: make([]*models.Notifikasi, 0),
	}
}

func (m *MockNotifikasiRepo) Create(ctx context.Context, pasienID int, jadwalKontrolID *int, judul, pesan, statusKirim string, sentAt *time.Time) error {
	if m.ErrorToReturn != nil {
		return m.ErrorToReturn
	}
	m.Notifs = append(m.Notifs, &models.Notifikasi{
		ID:              len(m.Notifs) + 1,
		PasienID:        pasienID,
		JadwalKontrolID: jadwalKontrolID,
		Judul:           judul,
		Pesan:           pesan,
		StatusKirim:     statusKirim,
		SentAt:          sentAt,
	})
	return nil
}

func (m *MockNotifikasiRepo) FindByPasienID(ctx context.Context, pasienID, limit, offset int) ([]models.Notifikasi, int, error) {
	return nil, 0, m.ErrorToReturn
}

func (m *MockNotifikasiRepo) MarkAsRead(ctx context.Context, id, pasienID int) error {
	return m.ErrorToReturn
}

// MockPengaturanRepo implements repositories.PengaturanRepo
type MockPengaturanRepo struct {
	Settings      map[string]string
	ErrorToReturn error
}

func NewMockPengaturanRepo() *MockPengaturanRepo {
	return &MockPengaturanRepo{
		Settings: make(map[string]string),
	}
}

func (m *MockPengaturanRepo) GetAll(ctx context.Context) (map[string]string, error) {
	if m.ErrorToReturn != nil {
		return nil, m.ErrorToReturn
	}
	return m.Settings, nil
}

func (m *MockPengaturanRepo) Upsert(ctx context.Context, kunci, nilai string) error {
	if m.ErrorToReturn != nil {
		return m.ErrorToReturn
	}
	m.Settings[kunci] = nilai
	return nil
}

func (m *MockPengaturanRepo) GetByKey(ctx context.Context, key string) (string, error) {
	if m.ErrorToReturn != nil {
		return "", m.ErrorToReturn
	}
	return m.Settings[key], nil
}

// MockBillingRepo implements repositories.BillingRepo
type MockBillingRepo struct {
	TarifMap      map[int]*models.TarifLayanan
	TagihanMap    map[int]*models.Tagihan
	TagihanItems  map[int][]models.TagihanItem
	NextTarifID   int
	NextTagihanID int
	Revenue       *models.RevenueStats
	ErrorToReturn error
}

func NewMockBillingRepo() *MockBillingRepo {
	return &MockBillingRepo{
		TarifMap:      make(map[int]*models.TarifLayanan),
		TagihanMap:    make(map[int]*models.Tagihan),
		TagihanItems:  make(map[int][]models.TagihanItem),
		NextTarifID:   1,
		NextTagihanID: 1,
		Revenue: &models.RevenueStats{
			PendapatanHariIni:  0,
			PendapatanBulanIni: 0,
		},
	}
}

func (m *MockBillingRepo) GetTarifLayanan(ctx context.Context, aktifOnly bool) ([]models.TarifLayanan, error) {
	if m.ErrorToReturn != nil {
		return nil, m.ErrorToReturn
	}
	var res []models.TarifLayanan
	for _, t := range m.TarifMap {
		if !aktifOnly || t.IsAktif {
			res = append(res, *t)
		}
	}
	return res, nil
}

func (m *MockBillingRepo) GetTarifLayananByID(ctx context.Context, id int) (*models.TarifLayanan, error) {
	if m.ErrorToReturn != nil {
		return nil, m.ErrorToReturn
	}
	t, ok := m.TarifMap[id]
	if !ok {
		return nil, nil
	}
	return t, nil
}

func (m *MockBillingRepo) CreateTarifLayanan(ctx context.Context, t models.TarifLayanan) (int, error) {
	if m.ErrorToReturn != nil {
		return 0, m.ErrorToReturn
	}
	id := m.NextTarifID
	m.NextTarifID++
	t.ID = id
	t.IsAktif = true
	m.TarifMap[id] = &t
	return id, nil
}

func (m *MockBillingRepo) UpdateTarifLayanan(ctx context.Context, id int, req dto.UpdateTarifLayananRequest) error {
	if m.ErrorToReturn != nil {
		return m.ErrorToReturn
	}
	t, ok := m.TarifMap[id]
	if !ok {
		return errors.New("tarif tidak ditemukan")
	}
	if req.NamaLayanan != "" {
		t.NamaLayanan = req.NamaLayanan
	}
	if req.Kategori != "" {
		t.Kategori = req.Kategori
	}
	if req.Biaya != nil {
		t.Biaya = *req.Biaya
	}
	if req.Deskripsi != "" {
		t.Deskripsi = &req.Deskripsi
	}
	if req.IsAktif != nil {
		t.IsAktif = *req.IsAktif
	}
	return nil
}

func (m *MockBillingRepo) DeleteTarifLayanan(ctx context.Context, id int) error {
	if m.ErrorToReturn != nil {
		return m.ErrorToReturn
	}
	delete(m.TarifMap, id)
	return nil
}

func (m *MockBillingRepo) CreateTagihanTx(ctx context.Context, tx *sql.Tx, tagihan models.Tagihan, items []models.TagihanItem) (int, error) {
	if m.ErrorToReturn != nil {
		return 0, m.ErrorToReturn
	}
	id := m.NextTagihanID
	m.NextTagihanID++
	tagihan.ID = id
	m.TagihanMap[id] = &tagihan
	m.TagihanItems[id] = items
	return id, nil
}

func (m *MockBillingRepo) GetTagihanByID(ctx context.Context, id int) (*models.Tagihan, error) {
	if m.ErrorToReturn != nil {
		return nil, m.ErrorToReturn
	}
	t, ok := m.TagihanMap[id]
	if !ok {
		return nil, nil
	}
	copyTagihan := *t
	copyTagihan.Items = m.TagihanItems[id]
	return &copyTagihan, nil
}

func (m *MockBillingRepo) GetTagihanByPasienID(ctx context.Context, pasienID int) ([]models.Tagihan, error) {
	if m.ErrorToReturn != nil {
		return nil, m.ErrorToReturn
	}
	var res []models.Tagihan
	for id, t := range m.TagihanMap {
		if t.PasienID == pasienID {
			cp := *t
			cp.Items = m.TagihanItems[id]
			res = append(res, cp)
		}
	}
	return res, nil
}

func (m *MockBillingRepo) GetAllTagihan(ctx context.Context, status string, search string, limit, offset int) ([]models.Tagihan, error) {
	if m.ErrorToReturn != nil {
		return nil, m.ErrorToReturn
	}
	var res []models.Tagihan
	for id, t := range m.TagihanMap {
		if status == "" || t.StatusPembayaran == status {
			cp := *t
			cp.Items = m.TagihanItems[id]
			res = append(res, cp)
		}
	}
	return res, nil
}

func (m *MockBillingRepo) UpdatePembayaranTx(ctx context.Context, tx *sql.Tx, id int, jumlahBayar, kembalian float64, metode, catatan string) error {
	if m.ErrorToReturn != nil {
		return m.ErrorToReturn
	}
	t, ok := m.TagihanMap[id]
	if !ok {
		return errors.New("tagihan tidak ditemukan")
	}
	t.JumlahBayar = jumlahBayar
	t.Kembalian = kembalian
	t.MetodePembayaran = metode
	t.StatusPembayaran = "lunas"
	if catatan != "" {
		t.Catatan = &catatan
	}
	now := time.Now()
	t.DibayarPada = &now
	return nil
}

func (m *MockBillingRepo) GetRevenueStats(ctx context.Context) (*models.RevenueStats, error) {
	if m.ErrorToReturn != nil {
		return nil, m.ErrorToReturn
	}
	return m.Revenue, nil
}

func (m *MockBillingRepo) MarkEmailSent(ctx context.Context, id int) error {
	if m.ErrorToReturn != nil {
		return m.ErrorToReturn
	}
	if t, ok := m.TagihanMap[id]; ok {
		t.EmailTerkirim = true
		return nil
	}
	return errors.New("tagihan tidak ditemukan")
}

func (m *MockBillingRepo) SaveQRISInfo(ctx context.Context, id int, orderID, txID, qrisURL, qrisString string, expiredAt time.Time) error {
	if m.ErrorToReturn != nil {
		return m.ErrorToReturn
	}
	t, ok := m.TagihanMap[id]
	if !ok {
		return errors.New("tagihan tidak ditemukan")
	}
	t.MidtransOrderID = &orderID
	t.MidtransTransactionID = &txID
	t.QRISUrl = &qrisURL
	t.QRISString = &qrisString
	t.QRISExpiredAt = &expiredAt
	return nil
}

func (m *MockBillingRepo) GetTagihanByOrderID(ctx context.Context, orderID string) (*models.Tagihan, error) {
	if m.ErrorToReturn != nil {
		return nil, m.ErrorToReturn
	}
	for id, t := range m.TagihanMap {
		if t.MidtransOrderID != nil && *t.MidtransOrderID == orderID {
			cp := *t
			cp.Items = m.TagihanItems[id]
			return &cp, nil
		}
	}
	return nil, nil
}

// MockInventoriRepo implements repositories.InventoriRepo
type MockInventoriRepo struct {
	ObatMap       map[int]*models.Obat
	InventoriMap  map[int]*models.Inventori
	Riwayat       []models.RiwayatStok
	NextObatID    int
	NextInvID     int
	ErrorToReturn error
}

func NewMockInventoriRepo() *MockInventoriRepo {
	return &MockInventoriRepo{
		ObatMap:      make(map[int]*models.Obat),
		InventoriMap: make(map[int]*models.Inventori),
		Riwayat:      make([]models.RiwayatStok, 0),
		NextObatID:   1,
		NextInvID:    1,
	}
}

func (m *MockInventoriRepo) FindAllObat(ctx context.Context, search string, status string, limit, offset int) ([]models.Obat, int, error) {
	if m.ErrorToReturn != nil {
		return nil, 0, m.ErrorToReturn
	}
	var res []models.Obat
	for _, o := range m.ObatMap {
		res = append(res, *o)
	}
	return res, len(res), nil
}

func (m *MockInventoriRepo) CreateObatWithInventori(ctx context.Context, nama, kategori, satuan string, stokMin, jumlahStok int, tanggalKadaluarsa *time.Time, batchNumber *string) (*models.Obat, error) {
	if m.ErrorToReturn != nil {
		return nil, m.ErrorToReturn
	}
	id := m.NextObatID
	m.NextObatID++
	obat := &models.Obat{
		ID:          id,
		NamaObat:    nama,
		Kategori:    &kategori,
		Satuan:      satuan,
		StokMinimum: stokMin,
	}
	m.ObatMap[id] = obat

	invID := m.NextInvID
	m.NextInvID++
	inv := &models.Inventori{
		ID:                invID,
		ObatID:            id,
		JumlahStok:        jumlahStok,
		TanggalKadaluarsa: tanggalKadaluarsa,
		BatchNumber:       batchNumber,
		StatusStok:        "aman",
	}
	m.InventoriMap[invID] = inv
	return obat, nil
}

func (m *MockInventoriRepo) UpdateObat(ctx context.Context, id int, nama, kategori, satuan string, stokMin *int, jumlahStok *int, tglKadaluarsa *time.Time) error {
	if m.ErrorToReturn != nil {
		return m.ErrorToReturn
	}
	o, ok := m.ObatMap[id]
	if !ok {
		return errors.New("obat tidak ditemukan")
	}
	o.NamaObat = nama
	o.Kategori = &kategori
	o.Satuan = satuan
	if stokMin != nil {
		o.StokMinimum = *stokMin
	}
	return nil
}

func (m *MockInventoriRepo) UpdateObatMeta(ctx context.Context, id int, kodeObat, suhuSimpan *string, hargaBeli, hargaJual *float64) error {
	if m.ErrorToReturn != nil {
		return m.ErrorToReturn
	}
	o, ok := m.ObatMap[id]
	if !ok {
		return errors.New("obat tidak ditemukan")
	}
	if kodeObat != nil {
		o.KodeObat = *kodeObat
	}
	if suhuSimpan != nil {
		o.SuhuSimpan = *suhuSimpan
	}
	if hargaBeli != nil {
		o.HargaBeli = *hargaBeli
	}
	if hargaJual != nil {
		o.HargaJual = *hargaJual
	}
	return nil
}

func (m *MockInventoriRepo) DeleteObat(ctx context.Context, id int) error {
	if m.ErrorToReturn != nil {
		return m.ErrorToReturn
	}
	delete(m.ObatMap, id)
	return nil
}

func (m *MockInventoriRepo) FindAllInventori(ctx context.Context, statusFilter string, limit, offset int) ([]models.Inventori, int, error) {
	if m.ErrorToReturn != nil {
		return nil, 0, m.ErrorToReturn
	}
	var res []models.Inventori
	for _, inv := range m.InventoriMap {
		if statusFilter == "" || inv.StatusStok == statusFilter {
			res = append(res, *inv)
		}
	}
	return res, len(res), nil
}

func (m *MockInventoriRepo) StokMasuk(ctx context.Context, inventoriID, bidanID, jumlah int, keterangan *string, tanggalKadaluarsa *time.Time, batchNumber *string) error {
	return m.StokMasukTx(ctx, nil, inventoriID, bidanID, jumlah, keterangan, tanggalKadaluarsa, batchNumber)
}

func (m *MockInventoriRepo) StokMasukTx(ctx context.Context, tx *sql.Tx, inventoriID, bidanID, jumlah int, keterangan *string, tanggalKadaluarsa *time.Time, batchNumber *string) error {
	if m.ErrorToReturn != nil {
		return m.ErrorToReturn
	}
	inv, ok := m.InventoriMap[inventoriID]
	if !ok {
		return errors.New("inventori tidak ditemukan")
	}
	inv.JumlahStok += jumlah
	if tanggalKadaluarsa != nil {
		inv.TanggalKadaluarsa = tanggalKadaluarsa
	}
	if batchNumber != nil {
		inv.BatchNumber = batchNumber
	}
	m.Riwayat = append(m.Riwayat, models.RiwayatStok{
		ID:             len(m.Riwayat) + 1,
		InventoriID:    inventoriID,
		BidanID:        bidanID,
		JenisTransaksi: "masuk",
		Jumlah:         jumlah,
		Keterangan:     keterangan,
	})
	return nil
}

func (m *MockInventoriRepo) StokKeluar(ctx context.Context, inventoriID, bidanID, jumlah int, keterangan *string) error {
	if m.ErrorToReturn != nil {
		return m.ErrorToReturn
	}
	inv, ok := m.InventoriMap[inventoriID]
	if !ok {
		return errors.New("inventori tidak ditemukan")
	}
	if inv.JumlahStok < jumlah {
		return errors.New("stok tidak mencukupi")
	}
	inv.JumlahStok -= jumlah
	m.Riwayat = append(m.Riwayat, models.RiwayatStok{
		ID:             len(m.Riwayat) + 1,
		InventoriID:    inventoriID,
		BidanID:        bidanID,
		JenisTransaksi: "keluar",
		Jumlah:         jumlah,
		Keterangan:     keterangan,
	})
	return nil
}

func (m *MockInventoriRepo) GetRiwayat(ctx context.Context, limit, offset int) ([]models.RiwayatStok, int, error) {
	if m.ErrorToReturn != nil {
		return nil, 0, m.ErrorToReturn
	}
	return m.Riwayat, len(m.Riwayat), nil
}

func (m *MockInventoriRepo) CountCritical(ctx context.Context) (int, error) {
	if m.ErrorToReturn != nil {
		return 0, m.ErrorToReturn
	}
	return 0, nil
}

func (m *MockInventoriRepo) GetCriticalMedicines(ctx context.Context) ([]models.Inventori, error) {
	if m.ErrorToReturn != nil {
		return nil, m.ErrorToReturn
	}
	return nil, nil
}

func (m *MockInventoriRepo) GetStockStatusSummary(ctx context.Context) (map[string]int, error) {
	if m.ErrorToReturn != nil {
		return nil, m.ErrorToReturn
	}
	return map[string]int{"aman": len(m.InventoriMap)}, nil
}

// MockSuratMedisRepo implements repositories.SuratMedisRepo
type MockSuratMedisRepo struct {
	Surats        map[int]*models.SuratMedis
	NextID        int
	ErrorToReturn error
}

func NewMockSuratMedisRepo() *MockSuratMedisRepo {
	return &MockSuratMedisRepo{
		Surats: make(map[int]*models.SuratMedis),
		NextID: 1,
	}
}

func (m *MockSuratMedisRepo) Create(ctx context.Context, s *models.SuratMedis) (int, error) {
	if m.ErrorToReturn != nil {
		return 0, m.ErrorToReturn
	}
	id := m.NextID
	m.NextID++
	s.ID = id
	if s.NomorSurat == "" {
		s.NomorSurat = fmt.Sprintf("%03d/%s/IC-PLUS/%s", id, strings.ToUpper(s.JenisSurat), time.Now().Format("2006"))
	}
	m.Surats[id] = s
	return id, nil
}

func (m *MockSuratMedisRepo) FindByID(ctx context.Context, id int) (*models.SuratMedis, error) {
	if m.ErrorToReturn != nil {
		return nil, m.ErrorToReturn
	}
	s, ok := m.Surats[id]
	if !ok {
		return nil, nil
	}
	return s, nil
}

func (m *MockSuratMedisRepo) FindByPasienID(ctx context.Context, pasienID int) ([]models.SuratMedis, error) {
	if m.ErrorToReturn != nil {
		return nil, m.ErrorToReturn
	}
	var res []models.SuratMedis
	for _, s := range m.Surats {
		if s.PasienID == pasienID {
			res = append(res, *s)
		}
	}
	return res, nil
}

func (m *MockSuratMedisRepo) FindAll(ctx context.Context, jenis string, search string, limit, offset int) ([]models.SuratMedis, int, error) {
	if m.ErrorToReturn != nil {
		return nil, 0, m.ErrorToReturn
	}
	var res []models.SuratMedis
	for _, s := range m.Surats {
		if jenis == "" || s.JenisSurat == jenis {
			res = append(res, *s)
		}
	}
	return res, len(res), nil
}

func (m *MockSuratMedisRepo) Delete(ctx context.Context, id int) error {
	if m.ErrorToReturn != nil {
		return m.ErrorToReturn
	}
	delete(m.Surats, id)
	return nil
}

func (m *MockSuratMedisRepo) GenerateNomorSurat(ctx context.Context, jenis string) (string, error) {
	return fmt.Sprintf("%03d/%s/IC-PLUS/%s", m.NextID, strings.ToUpper(jenis), time.Now().Format("2006")), nil
}

// MockLaporanRepo implements repositories.LaporanRepo
type MockLaporanRepo struct {
	Laporan       *models.LaporanKunjungan
	ErrorToReturn error
}

func (m *MockLaporanRepo) GetLaporanKunjungan(ctx context.Context, startDate, endDate string) (*models.LaporanKunjungan, error) {
	if m.ErrorToReturn != nil {
		return nil, m.ErrorToReturn
	}
	return m.Laporan, nil
}

