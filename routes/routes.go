package routes

import (
	"time"

	"ic-plus-backend/handlers"
	"ic-plus-backend/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine,
	authH *handlers.AuthHandler,
	pasienH *handlers.PasienHandler,
	bidanH *handlers.BidanHandler,
	klinikH *handlers.KlinikHandler,
	antrianH *handlers.AntrianHandler,
	rmH *handlers.RekamMedisHandler,
	jadwalH *handlers.JadwalHandler,
	jpH *handlers.JadwalPraktikHandler,
	pengaturanH *handlers.PengaturanHandler,
	invH *handlers.InventoriHandler,
	dashH *handlers.DashboardHandler,
	billingH *handlers.BillingHandler,
	suratH *handlers.SuratMedisHandler,
) {
	api := r.Group("/api/v1")

	// === AUTH (public, rate-limited) ===
	auth := api.Group("/auth")
	auth.POST("/register", middleware.RateLimiter(10, 5*time.Minute), authH.Register)
	auth.POST("/login", middleware.RateLimiter(20, 1*time.Minute), authH.Login)
	auth.POST("/forgot-password", middleware.RateLimiter(5, 5*time.Minute), authH.ForgotPassword)
	auth.POST("/reset-password", middleware.RateLimiter(10, 5*time.Minute), authH.ResetPassword)
	auth.POST("/logout", middleware.AuthMiddleware(), authH.Logout)
	auth.GET("/me", middleware.AuthMiddleware(), authH.GetMe)

	// === PUBLIC ===
	api.GET("/klinik/status", klinikH.GetStatus)
	api.GET("/public/klinik", klinikH.GetPublicClinicData)
	api.GET("/public/jadwal-praktik", jpH.GetJadwalPraktik)
	api.GET("/layanan/tarif", billingH.GetTarifLayanan)
	api.GET("/public/antrian/display", antrianH.GetDisplayAntrian)
	api.POST("/public/doku/notification", billingH.DokuNotification)

	// === PASIEN routes ===
	pasien := api.Group("/pasien")
	pasien.Use(middleware.AuthMiddleware(), middleware.RequireRole("pasien"))
	pasien.GET("/profile", pasienH.GetProfile)
	pasien.PUT("/profile", pasienH.UpdateProfile)
	pasien.GET("/antrian/validasi", jpH.ValidateBookingDate)
	pasien.POST("/antrian", antrianH.CreateAntrian)
	pasien.GET("/antrian", antrianH.GetMyAntrian)
	pasien.GET("/antrian/:id", antrianH.GetAntrianDetail)
	pasien.PUT("/antrian/:id/batal", antrianH.CancelByPasien)
	pasien.GET("/rekam-medis", rmH.GetMyRekamMedis)
	pasien.GET("/rekam-medis/:id", rmH.GetByID)
	pasien.GET("/surat-medis", suratH.GetMySurat)
	pasien.GET("/surat-medis/:id", suratH.GetByID)
	pasien.GET("/jadwal-kontrol", jadwalH.GetMyJadwal)
	pasien.GET("/tagihan", billingH.GetMyTagihan)
	pasien.GET("/tagihan/:id", billingH.GetMyTagihanByID)

	// === BIDAN routes ===
	bidan := api.Group("/bidan")
	bidan.Use(middleware.AuthMiddleware(), middleware.RequireRole("bidan"))

	// Klinik, Pengaturan & Profil Bidan
	bidan.PUT("/klinik/status", klinikH.SetStatus)
	bidan.GET("/pengaturan", pengaturanH.GetAll)
	bidan.PUT("/pengaturan", pengaturanH.UpdateBulk)
	bidan.GET("/profil", bidanH.GetProfile)
	bidan.PUT("/profil", bidanH.UpdateProfile)

	// Dashboard
	bidan.GET("/dashboard", dashH.GetStats)

	// Jadwal Praktik & Hari Libur
	bidan.GET("/jadwal-praktik", jpH.GetJadwalPraktik)
	bidan.PUT("/jadwal-praktik", jpH.UpdateWeeklySchedule)
	bidan.POST("/hari-libur", jpH.CreateHoliday)
	bidan.DELETE("/hari-libur/:id", jpH.DeleteHoliday)

	// Antrian & Kunjungan
	bidan.GET("/antrian", antrianH.GetTodayAntrian)
	bidan.GET("/antrian/:id", antrianH.GetAntrianDetail)
	bidan.POST("/antrian/walk-in", antrianH.CreateWalkInAntrian)
	bidan.POST("/antrian/:id/panggil", antrianH.PanggilAntrian)
	bidan.PUT("/antrian/:id/status", antrianH.UpdateStatus)
	bidan.PUT("/antrian/:id/batal", antrianH.CancelAntrian)

	// Rekam Medis
	bidan.GET("/rekam-medis", rmH.GetAll)
	bidan.POST("/rekam-medis", rmH.Create)
	bidan.GET("/rekam-medis/:id", rmH.GetByID)
	bidan.PUT("/rekam-medis/:id", rmH.Update)

	// Jadwal Kontrol
	bidan.POST("/jadwal-kontrol", jadwalH.Create)
	bidan.GET("/jadwal-kontrol", jadwalH.GetAll)
	bidan.PUT("/jadwal-kontrol/:id", jadwalH.Update)
	bidan.DELETE("/jadwal-kontrol/:id", jadwalH.Delete)
	bidan.GET("/jadwal-kontrol/waktu-pengingat", jadwalH.GetWaktuPengingat)
	bidan.PUT("/jadwal-kontrol/waktu-pengingat", jadwalH.UpdateWaktuPengingat)

	// Data Pasien
	bidan.GET("/pasien", bidanH.GetAllPasien)
	bidan.GET("/pasien/:id", bidanH.GetPasienByID)
	bidan.POST("/pasien", bidanH.CreatePasien)
	bidan.PUT("/pasien/:id", bidanH.UpdatePasien)
	bidan.GET("/pasien/:id/rekam-medis", rmH.GetRekamMedisByPasienID)

	// Surat Medis & Rujukan
	bidan.GET("/surat-medis", suratH.GetAll)
	bidan.GET("/surat-medis/:id", suratH.GetByID)
	bidan.POST("/surat-medis", suratH.Create)
	bidan.DELETE("/surat-medis/:id", suratH.Delete)

	// Inventori Obat
	bidan.GET("/obat", invH.GetAllObat)
	bidan.POST("/obat", invH.CreateObat)
	bidan.PUT("/obat/:id", invH.UpdateObat)
	bidan.DELETE("/obat/:id", invH.DeleteObat)
	bidan.GET("/inventori", invH.GetInventori)
	bidan.POST("/inventori/stok-masuk", invH.StokMasuk)
	bidan.GET("/inventori/riwayat", invH.GetRiwayat)

	// Billing, Kasir & Pengeluaran Kas
	bidan.GET("/tarif-layanan", billingH.GetTarifLayanan)
	bidan.POST("/tarif-layanan", billingH.CreateTarifLayanan)
	bidan.PUT("/tarif-layanan/:id", billingH.UpdateTarifLayanan)
	bidan.DELETE("/tarif-layanan/:id", billingH.DeleteTarifLayanan)

	bidan.GET("/tagihan/revenue", billingH.GetRevenueStats)
	bidan.GET("/tagihan", billingH.GetAllTagihan)
	bidan.GET("/tagihan/:id", billingH.GetTagihanByID)
	bidan.POST("/tagihan/:id/bayar", billingH.BayarTagihan)
	bidan.POST("/tagihan/:id/qris", billingH.CreateQRISPayment)
	bidan.GET("/tagihan/:id/qris/status", billingH.CheckQRISStatus)
	bidan.POST("/tagihan/:id/qris/simulate", billingH.SimulateQRISPayment)
	bidan.POST("/tagihan/:id/kirim-email", billingH.MarkEmailSent)

	bidan.GET("/pengeluaran", billingH.GetPengeluaran)
	bidan.POST("/pengeluaran", billingH.CreatePengeluaran)
	bidan.DELETE("/pengeluaran/:id", billingH.DeletePengeluaran)
}
