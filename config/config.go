package config

import (
	"log"
	"os"
	"strconv"
	"strings"
	"sync"

	"github.com/joho/godotenv"
)

// Config holds all configuration values loaded from environment variables.
type Config struct {
	AppHost        string
	AppPort        string
	AppEnv         string
	DatabaseURL    string
	JWTSecret      string
	JWTExpireHours int
	SMTPHost           string
	SMTPPort           string
	SMTPUser           string
	SMTPPass           string
	SMTPFrom           string
	DokuClientID       string
	DokuSecretKey      string
	DokuIsProduction   bool
	AllowedOrigins     []string
}

var (
	config *Config
	once   sync.Once
)

// GetConfig returns the singleton Config instance, loading from .env on first call.
func GetConfig() *Config {
	once.Do(func() {
		err := godotenv.Load(".env", "../.env", "../../.env")
		if err != nil {
			log.Println("Notice: .env loaded or fallback to system environment variables")
		}

		expireHours, err := strconv.Atoi(getEnv("JWT_EXPIRE_HOURS", "24"))
		if err != nil {
			expireHours = 24
		}

		origins := strings.Split(getEnv("ALLOWED_ORIGINS", "http://localhost:5173,http://localhost:3000"), ",")
		for i := range origins {
			origins[i] = strings.TrimSpace(origins[i])
		}

		dbUser := getEnv("DB_USER", "root")
		dbPass := getEnv("DB_PASSWORD", "")
		dbHost := getEnv("DB_HOST", "localhost")
		dbPort := getEnv("DB_PORT", "3306")
		dbName := getEnv("DB_NAME", "klinik_ic")

		dbURL := os.Getenv("DATABASE_URL")
		if dbURL == "" {
			dbURL = dbUser + ":" + dbPass + "@tcp(" + dbHost + ":" + dbPort + ")/" + dbName + "?parseTime=true&loc=Local"
		}

		appEnv := getEnv("APP_ENV", "development")
		jwtSecret := getEnv("JWT_SECRET", "")
		if jwtSecret == "" || jwtSecret == "default-secret-change-me" || jwtSecret == "your-super-secret-jwt-key-change-this" {
			if appEnv == "production" {
				log.Fatal("CRITICAL SECURITY ERROR: JWT_SECRET must be set to a secure custom secret in production!")
			}
			jwtSecret = "default-dev-secret-change-me"
			log.Println("WARNING: Using default development JWT_SECRET. Do NOT use this in production.")
		}

		config = &Config{
			AppHost: getEnv("APP_HOST", "localhost"),
			AppPort: getEnv("APP_PORT", "8080"),
			AppEnv:  appEnv,

			DatabaseURL: dbURL,

			JWTSecret:      jwtSecret,
			JWTExpireHours: expireHours,

			SMTPHost: getEnv("SMTP_HOST", "smtp.gmail.com"),
			SMTPPort: getEnv("SMTP_PORT", "587"),
			SMTPUser: getEnv("SMTP_USER", ""),
			SMTPPass: getEnv("SMTP_PASS", ""),
			SMTPFrom: getEnv("SMTP_FROM", "Klinik Indah Care Plus <noreply@indahcare.id>"),

			DokuClientID:     strings.TrimSpace(getEnv("DOKU_CLIENT_ID", "")),
			DokuSecretKey:    strings.TrimSpace(getEnv("DOKU_SECRET_KEY", "")),
			DokuIsProduction: strings.EqualFold(strings.TrimSpace(getEnv("DOKU_IS_PRODUCTION", "false")), "true"),

			AllowedOrigins: origins,
		}
	})

	return config
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}
