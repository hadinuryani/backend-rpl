package handlers

import (
	"strings"

	"ic-plus-backend/dto"
	"ic-plus-backend/repositories"
	"ic-plus-backend/services"
	"ic-plus-backend/utils"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type AuthHandler struct {
	service    *services.AuthService
	pasienRepo repositories.PasienRepo
	bidanRepo  repositories.BidanRepo
	validate   *validator.Validate
}

func NewAuthHandler(service *services.AuthService, pasienRepo repositories.PasienRepo, bidanRepo repositories.BidanRepo) *AuthHandler {
	return &AuthHandler{
		service:    service,
		pasienRepo: pasienRepo,
		bidanRepo:  bidanRepo,
		validate:   validator.New(),
	}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req dto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Data tidak valid")
		return
	}
	utils.TrimStrings(
		&req.Email, &req.NamaLengkap, &req.NIK, &req.TanggalLahir,
		&req.JenisKelamin, &req.Alamat, &req.NoWa, &req.GolonganDarah,
		&req.NamaSuami, &req.RiwayatAlergi,
	)
	req.Email = strings.ToLower(req.Email)
	if err := h.validate.Struct(req); err != nil {
		utils.ValidationErrorResponse(c, "Validasi gagal", err.Error())
		return
	}

	jk := strings.ToLower(req.JenisKelamin)
	if jk != "laki-laki" {
		jk = "perempuan"
	}

	var nikPtr, alergiPtr, suamiPtr *string
	if req.NIK != "" {
		nikPtr = &req.NIK
	}
	if req.RiwayatAlergi != "" {
		alergiPtr = &req.RiwayatAlergi
	}
	if req.NamaSuami != "" {
		suamiPtr = &req.NamaSuami
	}

	user, err := h.service.RegisterWithDetails(c.Request.Context(), req.Email, req.Password, req.NamaLengkap, req.TanggalLahir, jk, req.Alamat, req.NoWa, req.GolonganDarah, nikPtr, alergiPtr, suamiPtr)
	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	var profile interface{}
	if h.pasienRepo != nil {
		if pasien, err := h.pasienRepo.FindByUserID(c.Request.Context(), user.ID); err == nil && pasien != nil {
			profile = pasien
		}
	}

	token, _ := utils.GenerateToken(user.ID, user.Role)

	utils.CreatedResponse(c, "Registrasi berhasil", gin.H{
		"token":   token,
		"user":    gin.H{"id": user.ID, "email": user.Email, "role": user.Role},
		"profile": profile,
	})
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Data tidak valid")
		return
	}
	utils.TrimStrings(&req.Email)
	req.Email = strings.ToLower(req.Email)
	if err := h.validate.Struct(req); err != nil {
		utils.ValidationErrorResponse(c, "Validasi gagal", err.Error())
		return
	}

	token, user, err := h.service.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		utils.Unauthorized(c, err.Error())
		return
	}

	var profile interface{}
	if user.Role == "pasien" && h.pasienRepo != nil {
		profile, _ = h.pasienRepo.FindByUserID(c.Request.Context(), user.ID)
	} else if user.Role == "bidan" && h.bidanRepo != nil {
		profile, _ = h.bidanRepo.GetProfileByUserID(c.Request.Context(), user.ID)
	}

	utils.SuccessResponse(c, "Login berhasil", gin.H{
		"token":   token,
		"user":    gin.H{"id": user.ID, "email": user.Email, "role": user.Role},
		"profile": profile,
	})
}

func (h *AuthHandler) Logout(c *gin.Context) {
	// JWT is stateless — client should discard the token
	utils.SuccessResponse(c, "Logout berhasil", nil)
}

func (h *AuthHandler) GetMe(c *gin.Context) {
	userID := c.GetInt("user_id")
	user, profile, err := h.service.GetMe(c.Request.Context(), userID)
	if err != nil {
		utils.NotFound(c, err.Error())
		return
	}
	if user.Role == "bidan" && profile == nil && h.bidanRepo != nil {
		profile, _ = h.bidanRepo.GetProfileByUserID(c.Request.Context(), user.ID)
	}
	utils.SuccessResponse(c, "Berhasil", dto.UserProfileResponse{ID: user.ID, Email: user.Email, Role: user.Role, Profile: profile})
}

func (h *AuthHandler) ForgotPassword(c *gin.Context) {
	var req struct {
		Email string `json:"email" binding:"required,email"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Format email tidak valid")
		return
	}
	utils.TrimStrings(&req.Email)
	req.Email = strings.ToLower(req.Email)
	if req.Email == "" {
		utils.BadRequest(c, "Email wajib diisi")
		return
	}
	if err := h.service.ForgotPassword(c.Request.Context(), req.Email); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}
	utils.SuccessResponse(c, "Kode OTP reset password telah dikirim ke email Anda", nil)
}

func (h *AuthHandler) ResetPassword(c *gin.Context) {
	var req struct {
		Email       string `json:"email" binding:"required,email"`
		OTPCode     string `json:"otp_code" binding:"required"`
		NewPassword string `json:"new_password" binding:"required,min=6"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Data reset password tidak valid (password minimal 6 karakter)")
		return
	}
	utils.TrimStrings(&req.Email, &req.OTPCode)
	req.Email = strings.ToLower(req.Email)
	if req.Email == "" || req.OTPCode == "" || strings.TrimSpace(req.NewPassword) == "" {
		utils.BadRequest(c, "Email, kode OTP, dan password baru tidak boleh kosong")
		return
	}
	if err := h.service.ResetPassword(c.Request.Context(), req.Email, req.OTPCode, req.NewPassword); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}
	utils.SuccessResponse(c, "Password berhasil diperbarui. Silakan login kembali.", nil)
}
