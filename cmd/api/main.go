package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"ic-plus-backend/config"
	"ic-plus-backend/database"
	"ic-plus-backend/handlers"
	"ic-plus-backend/middleware"
	"ic-plus-backend/repositories"
	"ic-plus-backend/routes"
	"ic-plus-backend/services"

	"github.com/gin-gonic/gin"
)

func main() {
	// 1. Load config
	cfg := config.GetConfig()
	log.Println("Starting IC+ Backend API Server...")
	log.Printf("Environment: %s", cfg.AppEnv)
	log.Printf("Port: %s", cfg.AppPort)

	// 2. Connect to database
	if err := database.Connect(cfg.DatabaseURL); err != nil {
		log.Fatalf("Database connection failed: %v", err)
	}
	defer database.Close()
	db := database.GetDB()

	// 3. Initialize repositories
	userRepo := repositories.NewUserRepository(db)
	pasienRepo := repositories.NewPasienRepository(db)
	antrianRepo := repositories.NewAntrianRepository(db)
	rmRepo := repositories.NewRekamMedisRepository(db)
	jadwalRepo := repositories.NewJadwalRepository(db)
	notifRepo := repositories.NewNotifikasiRepository(db)
	invRepo := repositories.NewInventoriRepository(db)
	klinikRepo := repositories.NewKlinikRepository(db)
	bidanRepo := repositories.NewBidanRepository(db)
	pengaturanRepo := repositories.NewPengaturanRepository(db)
	billingRepo := repositories.NewBillingRepository(db)
	suratRepo := repositories.NewSuratMedisRepository(db)
	pengeluaranRepo := repositories.NewPengeluaranRepository(db)
	jpRepo := repositories.NewJadwalPraktikRepository(db)

	// 4. Initialize services
	billingService := services.NewBillingService(billingRepo, db)
	antrianService := services.NewAntrianService(antrianRepo, klinikRepo)
	rmService := services.NewRekamMedisService(rmRepo, antrianRepo, jadwalRepo, pasienRepo, billingService, db)
	jadwalService := services.NewJadwalService(jadwalRepo)
	invService := services.NewInventoriService(invRepo)
	suratService := services.NewSuratMedisService(suratRepo, pasienRepo, rmRepo)

	// 5. Initialize Email Service (SMTP)
	emailService := services.NewSMTPEmailService(cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUser, cfg.SMTPPass, cfg.SMTPFrom)
	if cfg.SMTPUser != "" && cfg.SMTPPass != "" {
		log.Printf("Email Service: SMTP (%s:%s)", cfg.SMTPHost, cfg.SMTPPort)
	} else {
		log.Println("Email Service: Stub (console only — set SMTP_USER & SMTP_PASS in .env to enable)")
	}
	scheduler := services.NewSchedulerService(jadwalRepo, notifRepo, pengaturanRepo, emailService)

	authService := services.NewAuthService(userRepo, pasienRepo, emailService, db)

	// 6. Initialize handlers
	authHandler := handlers.NewAuthHandler(authService, pasienRepo, bidanRepo)
	pasienHandler := handlers.NewPasienHandler(pasienRepo, pengaturanRepo)
	bidanHandler := handlers.NewBidanHandler(pasienRepo, userRepo, bidanRepo, pengaturanRepo, db)
	klinikHandler := handlers.NewKlinikHandler(klinikRepo, bidanRepo, pengaturanRepo, jpRepo)
	antrianHandler := handlers.NewAntrianHandler(antrianService, antrianRepo, pasienRepo, pengaturanRepo, klinikRepo, userRepo, db)
	rmHandler := handlers.NewRekamMedisHandler(rmService, rmRepo, pasienRepo, bidanRepo, klinikRepo)
	jadwalHandler := handlers.NewJadwalHandler(jadwalService, jadwalRepo, pasienRepo, bidanRepo, pengaturanRepo, scheduler)
	jpHandler := handlers.NewJadwalPraktikHandler(jpRepo, antrianRepo, klinikRepo)
	pengaturanHandler := handlers.NewPengaturanHandler(pengaturanRepo)
	invHandler := handlers.NewInventoriHandler(invService, invRepo, bidanRepo, pengeluaranRepo, db)
	dashHandler := handlers.NewDashboardHandler(antrianRepo, invRepo, pasienRepo, klinikRepo, jadwalRepo, billingRepo)
	dokuService := services.NewDokuService(cfg.DokuClientID, cfg.DokuSecretKey, cfg.DokuIsProduction)
	if dokuService.IsConfigured() {
		mode := "Sandbox"
		if cfg.DokuIsProduction {
			mode = "Production"
		}
		log.Printf("Payment Gateway: DOKU QRIS (%s)", mode)
	} else {
		log.Println("Payment Gateway: DOKU QRIS Stub (demo mode — set DOKU_CLIENT_ID & DOKU_SECRET_KEY in .env to enable)")
	}
	billingHandler := handlers.NewBillingHandler(billingService, pasienRepo, pengeluaranRepo, emailService, dokuService)
	suratHandler := handlers.NewSuratMedisHandler(suratService, pasienRepo, bidanRepo)

	// 7. Setup Gin router
	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.Default()
	r.Use(middleware.CORSMiddleware())

	// 8. Register routes
	routes.RegisterRoutes(r, authHandler, pasienHandler, bidanHandler, klinikHandler, antrianHandler, rmHandler, jadwalHandler, jpHandler, pengaturanHandler, invHandler, dashHandler, billingHandler, suratHandler)

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "time": time.Now().Format(time.RFC3339)})
	})

	// 9. Start scheduler
	scheduler.Start()
	defer scheduler.Stop()

	// 10. Start server with graceful shutdown
	srv := &http.Server{
		Addr:    ":" + cfg.AppPort,
		Handler: r,
	}

	go func() {
		log.Printf("Server running on http://%s:%s", cfg.AppHost, cfg.AppPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("\nShutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced shutdown: %v", err)
	}
	log.Println("Server stopped gracefully")
}
