package services

import (
	"context"
	"crypto/rand"
	"database/sql"
	"fmt"
	"io"
	"strings"
	"time"

	"ic-plus-backend/models"
	"ic-plus-backend/repositories"
	"ic-plus-backend/utils"

	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	userRepo    repositories.UserRepo
	pasienRepo  repositories.PasienRepo
	emailSender EmailSender
	db          *sql.DB
}

func NewAuthService(userRepo repositories.UserRepo, pasienRepo repositories.PasienRepo, emailSender EmailSender, db ...*sql.DB) *AuthService {
	var database *sql.DB
	if len(db) > 0 {
		database = db[0]
	}
	return &AuthService{userRepo: userRepo, pasienRepo: pasienRepo, emailSender: emailSender, db: database}
}

func (s *AuthService) Register(ctx context.Context, email, password, nama, tglLahirStr, jenisKelamin, alamat, noWa, golDarah string) (*models.User, error) {
	return s.RegisterWithDetails(ctx, email, password, nama, tglLahirStr, jenisKelamin, alamat, noWa, golDarah, nil, nil, nil)
}

func (s *AuthService) RegisterWithDetails(ctx context.Context, email, password, nama, tglLahirStr, jenisKelamin, alamat, noWa, golDarah string, nik, alergi, namaSuami *string) (*models.User, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	nama = strings.TrimSpace(nama)
	tglLahirStr = strings.TrimSpace(tglLahirStr)
	jenisKelamin = strings.ToLower(strings.TrimSpace(jenisKelamin))
	alamat = strings.TrimSpace(alamat)
	noWa = strings.TrimSpace(noWa)
	golDarah = strings.TrimSpace(golDarah)

	if email == "" || strings.TrimSpace(password) == "" || nama == "" || noWa == "" {
		return nil, fmt.Errorf("email, password, nama lengkap, dan nomor WhatsApp wajib diisi")
	}

	existing, err := s.userRepo.FindByEmail(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("cek email: %w", err)
	}
	if existing != nil {
		return nil, fmt.Errorf("email sudah terdaftar")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	tglLahir, err := time.Parse("2006-01-02", tglLahirStr)
	if err != nil {
		return nil, fmt.Errorf("format tanggal lahir tidak valid (gunakan YYYY-MM-DD)")
	}
	if tglLahir.After(time.Now()) {
		return nil, fmt.Errorf("tanggal lahir tidak boleh di masa depan")
	}

	var golDarahPtr *string
	if golDarah != "" {
		golDarahPtr = &golDarah
	}

	// Atomic registration using database transaction
	if s.db != nil {
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return nil, fmt.Errorf("gagal memulai transaksi: %w", err)
		}
		defer tx.Rollback()

		user, err := s.userRepo.CreateTx(ctx, tx, email, string(hash), "pasien")
		if err != nil {
			return nil, err
		}

		pasien, err := s.pasienRepo.CreateByBidan(ctx, tx, nama, tglLahir, jenisKelamin, alamat, noWa, golDarahPtr, user.ID)
		if err != nil {
			return nil, err
		}

		if nik != nil || alergi != nil {
			if err := s.pasienRepo.UpdateDetailTx(ctx, tx, pasien.ID, pasien.NamaLengkap, pasien.TanggalLahir, pasien.JenisKelamin, alamat, noWa, golDarahPtr, nik, nil, alergi); err != nil {
				return nil, err
			}
		}
		if namaSuami != nil {
			if err := s.pasienRepo.UpdateExtendedProfileTx(ctx, tx, pasien.ID, nil, nil, namaSuami); err != nil {
				return nil, err
			}
		}

		if err := tx.Commit(); err != nil {
			return nil, fmt.Errorf("gagal menyimpan data pendaftaran: %w", err)
		}

		return user, nil
	}

	// Fallback for mock repository test environments without sql.DB
	user, err := s.userRepo.Create(ctx, email, string(hash), "pasien")
	if err != nil {
		return nil, err
	}

	pasien, err := s.pasienRepo.Create(ctx, user.ID, nama, tglLahir, jenisKelamin, alamat, noWa, golDarahPtr)
	if err != nil {
		return nil, err
	}
	if nik != nil || alergi != nil {
		_ = s.pasienRepo.UpdateDetail(ctx, pasien.ID, pasien.NamaLengkap, pasien.TanggalLahir, pasien.JenisKelamin, alamat, noWa, golDarahPtr, nik, nil, alergi)
	}
	if namaSuami != nil {
		_ = s.pasienRepo.UpdateExtendedProfile(ctx, pasien.ID, nil, nil, namaSuami)
	}

	return user, nil
}

func (s *AuthService) Login(ctx context.Context, email, password string) (string, *models.User, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" || password == "" {
		return "", nil, fmt.Errorf("email dan password wajib diisi")
	}
	user, err := s.userRepo.FindByEmail(ctx, email)
	if err != nil {
		return "", nil, err
	}
	if user == nil {
		return "", nil, fmt.Errorf("email atau password salah")
	}
	if !user.IsActive {
		return "", nil, fmt.Errorf("akun tidak aktif")
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if err != nil {
		return "", nil, fmt.Errorf("email atau password salah")
	}

	token, err := utils.GenerateToken(user.ID, user.Role)
	if err != nil {
		return "", nil, err
	}

	return token, user, nil
}

func (s *AuthService) GetMe(ctx context.Context, userID int) (*models.User, interface{}, error) {
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil || user == nil {
		return nil, nil, fmt.Errorf("user tidak ditemukan")
	}

	if user.Role == "pasien" {
		pasien, err := s.pasienRepo.FindByUserID(ctx, userID)
		if err != nil {
			return nil, nil, err
		}
		return user, pasien, nil
	}

	return user, nil, nil
}

func generateOTP() string {
	var table = [...]byte{'1', '2', '3', '4', '5', '6', '7', '8', '9', '0'}
	b := make([]byte, 6)
	n, err := io.ReadAtLeast(rand.Reader, b, 6)
	if n != 6 || err != nil {
		return fmt.Sprintf("%06d", time.Now().UnixNano()%1000000)
	}
	for i := 0; i < len(b); i++ {
		b[i] = table[int(b[i])%len(table)]
	}
	return string(b)
}

func (s *AuthService) ForgotPassword(ctx context.Context, email string) error {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" {
		return fmt.Errorf("email wajib diisi")
	}
	user, err := s.userRepo.FindByEmail(ctx, email)
	if err != nil {
		return err
	}
	if user == nil {
		return fmt.Errorf("email tidak terdaftar")
	}

	otp := generateOTP()
	expiredAt := time.Now().Add(15 * time.Minute)

	err = s.userRepo.StoreOTP(ctx, user.ID, otp, expiredAt)
	if err != nil {
		return fmt.Errorf("gagal menyimpan OTP: %w", err)
	}

	if s.emailSender != nil {
		if err := SendOTPEmail(s.emailSender, email, otp); err != nil {
			return fmt.Errorf("gagal mengirimkan OTP ke email %s: %w", email, err)
		}
	}

	return nil
}

func (s *AuthService) ResetPassword(ctx context.Context, email, otpCode, newPassword string) error {
	email = strings.ToLower(strings.TrimSpace(email))
	otpCode = strings.TrimSpace(otpCode)
	if email == "" || otpCode == "" || strings.TrimSpace(newPassword) == "" {
		return fmt.Errorf("email, kode OTP, dan password baru wajib diisi")
	}
	userByEmail, err := s.userRepo.FindByEmail(ctx, email)
	if err != nil {
		return err
	}
	if userByEmail == nil {
		return fmt.Errorf("email tidak terdaftar")
	}

	user, err := s.userRepo.FindByIDAndOTP(ctx, userByEmail.ID, otpCode)
	if err != nil {
		return err
	}
	if user == nil {
		return fmt.Errorf("kode OTP salah atau telah kedaluwarsa")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), 12)
	if err != nil {
		return fmt.Errorf("gagal memproses password baru: %w", err)
	}

	err = s.userRepo.UpdatePassword(ctx, user.ID, string(hash))
	if err != nil {
		return fmt.Errorf("gagal memperbarui password: %w", err)
	}

	return nil
}
