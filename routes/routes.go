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
	resepH *handlers.ResepHandler,
	jadwalH *handlers.JadwalHandler,
	notifH *handlers.NotifikasiHandler,
	invH *handlers.InventoriHandler,
	dashH *handlers.DashboardHandler,
	monitorH *handlers.MonitorHandler,
	billingH *handlers.BillingHandler,
	suratH *handlers.SuratMedisHandler,
	laporanH *handlers.LaporanHandler,
) {
	api := r.Group("/api/v1")

	// === AUTH (public, rate-limited) ===
	auth := api.Group("/auth")
	auth.POST("/register", middleware.RateLimiter(10, 5*time.Minute), authH.Register)
	auth.POST("/login", middleware.RateLimiter(10, 1*time.Minute), authH.Login)
	auth.POST("/logout", middleware.AuthMiddleware(), authH.Logout)
	auth.GET("/me", middleware.AuthMiddleware(), authH.GetMe)
	auth.POST("/forgot-password", middleware.RateLimiter(3, 5*time.Minute), authH.ForgotPassword)
	auth.POST("/reset-password", middleware.RateLimiter(5, 5*time.Minute), authH.ResetPassword)

	// === PUBLIC ===
	api.GET("/klinik/status", klinikH.GetStatus)
	api.GET("/layanan/tarif", billingH.GetTarifLayanan)
	api.GET("/public/antrian/display", antrianH.GetDisplayAntrian)

	// === PASIEN routes ===
	pasien := api.Group("/pasien")
	pasien.Use(middleware.AuthMiddleware(), middleware.RequireRole("pasien"))
	pasien.GET("/profile", pasienH.GetProfile)
	pasien.PUT("/profile", pasienH.UpdateProfile)
	pasien.GET("/kartu-digital", pasienH.GetKartuDigital)
	pasien.POST("/antrian", antrianH.CreateAntrian)
	pasien.GET("/antrian", antrianH.GetMyAntrian)
	pasien.GET("/antrian/:id", antrianH.GetAntrianDetail)
	pasien.GET("/rekam-medis", rmH.GetMyRekamMedis)
	pasien.GET("/rekam-medis/:id", rmH.GetByID)
	pasien.GET("/buku-kia", rmH.GetMyBukuKIA)
	pasien.GET("/surat-medis", suratH.GetMySurat)
	pasien.GET("/surat-medis/:id", suratH.GetByID)
	pasien.GET("/notifikasi", notifH.GetMyNotifikasi)
	pasien.PUT("/notifikasi/:id/read", notifH.MarkAsRead)
	pasien.GET("/jadwal-kontrol", jadwalH.GetMyJadwal)
	pasien.GET("/tagihan", billingH.GetMyTagihan)
	pasien.GET("/tagihan/:id", billingH.GetMyTagihanByID)

	// === BIDAN routes ===
	bidan := api.Group("/bidan")
	bidan.Use(middleware.AuthMiddleware(), middleware.RequireRole("bidan"))

	// Klinik
	bidan.PUT("/klinik/status", klinikH.SetStatus)

	// Dashboard
	bidan.GET("/dashboard", dashH.GetStats)
	bidan.GET("/dashboard/chart-kunjungan", dashH.GetChartKunjungan)
	bidan.GET("/dashboard/chart-obat", dashH.GetChartObat)
	bidan.GET("/dashboard/alerts", dashH.GetAlerts)

	// Antrian
	bidan.GET("/antrian", antrianH.GetTodayAntrian)
	bidan.GET("/antrian/:id", antrianH.GetAntrianDetail)
	bidan.POST("/antrian/walk-in", antrianH.CreateWalkInAntrian)
	bidan.POST("/antrian/:id/panggil", antrianH.PanggilAntrian)
	bidan.PUT("/antrian/:id/batal", antrianH.CancelAntrian)

	// Rekam Medis
	bidan.POST("/rekam-medis", rmH.Create)
	bidan.GET("/rekam-medis/:id", rmH.GetByID)
	bidan.PUT("/rekam-medis/:id", rmH.Update)

	// Resep
	bidan.GET("/resep/:rekam_medis_id", resepH.GetByRekamMedisID)

	// Jadwal Kontrol
	bidan.POST("/jadwal-kontrol", jadwalH.Create)
	bidan.GET("/jadwal-kontrol", jadwalH.GetAll)
	bidan.PUT("/jadwal-kontrol/:id", jadwalH.Update)
	bidan.DELETE("/jadwal-kontrol/:id", jadwalH.Delete)
	bidan.GET("/jadwal-kontrol/waktu-pengingat", jadwalH.GetWaktuPengingat)
	bidan.PUT("/jadwal-kontrol/waktu-pengingat", jadwalH.UpdateWaktuPengingat)

	// Monitor Kunjungan
	bidan.GET("/monitor-kunjungan", monitorH.GetVisitHistory)

	// Data Pasien
	bidan.GET("/pasien", bidanH.GetAllPasien)
	bidan.GET("/pasien/:id", bidanH.GetPasienByID)
	bidan.POST("/pasien", bidanH.CreatePasien)
	bidan.PUT("/pasien/:id", bidanH.UpdatePasien)
	bidan.GET("/pasien/:id/kartu-digital", bidanH.GetKartuDigitalByPasienID)
	bidan.GET("/pasien/:id/rekam-medis", rmH.GetRekamMedisByPasienID)
	bidan.GET("/pasien/:id/buku-kia", rmH.GetBukuKIAByPasienID)

	// Surat Medis & Rujukan
	bidan.GET("/surat-medis", suratH.GetAll)
	bidan.GET("/surat-medis/:id", suratH.GetByID)
	bidan.POST("/surat-medis", suratH.Create)
	bidan.DELETE("/surat-medis/:id", suratH.Delete)

	// Laporan Rekapitulasi Klinik (PWS-KIA & Dinkes)
	bidan.GET("/laporan/kunjungan", laporanH.GetLaporanKunjungan)
	bidan.GET("/laporan/export-csv", laporanH.ExportLaporanCSV)

	// Inventori Obat
	bidan.GET("/obat", invH.GetAllObat)
	bidan.POST("/obat", invH.CreateObat)
	bidan.PUT("/obat/:id", invH.UpdateObat)
	bidan.DELETE("/obat/:id", invH.DeleteObat)
	bidan.GET("/inventori", invH.GetInventori)
	bidan.POST("/inventori/stok-masuk", invH.StokMasuk)
	bidan.POST("/inventori/stok-keluar", invH.StokKeluar)
	bidan.GET("/inventori/riwayat", invH.GetRiwayat)
	bidan.GET("/notifikasi", invH.GetBidanNotifikasi)

	// Billing & Kasir
	bidan.GET("/tarif-layanan", billingH.GetTarifLayanan)
	bidan.POST("/tarif-layanan", billingH.CreateTarifLayanan)
	bidan.PUT("/tarif-layanan/:id", billingH.UpdateTarifLayanan)
	bidan.DELETE("/tarif-layanan/:id", billingH.DeleteTarifLayanan)

	bidan.GET("/tagihan", billingH.GetAllTagihan)
	bidan.GET("/tagihan/:id", billingH.GetTagihanByID)
	bidan.POST("/tagihan", billingH.CreateManualTagihan)
	bidan.POST("/tagihan/:id/bayar", billingH.BayarTagihan)
	bidan.GET("/tagihan/revenue", billingH.GetRevenueStats)
}
