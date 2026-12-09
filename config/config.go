package config

import (
	"crypto/tls"
	"crypto/x509"
	"log"
	"os"
	"strconv"
	"strings"
	"sync"

	"github.com/go-sql-driver/mysql"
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

		dbUser := strings.TrimSpace(getEnv("DB_USER", "root"))
		dbPass := getEnv("DB_PASSWORD", getEnv("DB_PASS", ""))
		dbHost := strings.TrimSpace(getEnv("DB_HOST", "localhost"))
		dbPort := strings.TrimSpace(getEnv("DB_PORT", "3306"))
		dbName := strings.TrimSpace(getEnv("DB_NAME", "klinik_ic"))
		dbCAPath := strings.TrimSpace(getEnv("DB_CA_PATH", getEnv("DB_SSL_CA", "")))
		useTLS := strings.EqualFold(strings.TrimSpace(getEnv("DB_TLS", "")), "true") ||
			strings.Contains(strings.ToLower(dbHost), "tidbcloud.com") ||
			dbPort == "4000" ||
			(dbCAPath != "" && dbCAPath != "<CA_PATH>")

		tlsSuffix := ""
		if useTLS {
			tlsCfg := &tls.Config{
				MinVersion: tls.VersionTLS12,
				ServerName: dbHost,
			}
			if dbCAPath != "" && dbCAPath != "<CA_PATH>" {
				pemBytes, pemErr := os.ReadFile(dbCAPath)
				if pemErr != nil {
					log.Printf("WARNING: gagal membaca DB_CA_PATH (%s): %v", dbCAPath, pemErr)
				} else {
					rootCertPool := x509.NewCertPool()
					if ok := rootCertPool.AppendCertsFromPEM(pemBytes); ok {
						tlsCfg.RootCAs = rootCertPool
					} else {
						log.Printf("WARNING: file CA (%s) tidak berisi sertifikat PEM yang valid", dbCAPath)
					}
				}
			}
			if err := mysql.RegisterTLSConfig("tidb", tlsCfg); err != nil {
				log.Printf("WARNING: gagal mendaftarkan TLS config MySQL/TiDB: %v", err)
			} else {
				tlsSuffix = "&tls=tidb"
			}
		}

		dbURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
		if dbURL == "" {
			dbURL = dbUser + ":" + dbPass + "@tcp(" + dbHost + ":" + dbPort + ")/" + dbName + "?parseTime=true&loc=Local" + tlsSuffix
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

		appPort := strings.TrimSpace(os.Getenv("PORT"))
		if appPort == "" {
			appPort = getEnv("APP_PORT", "8080")
		}

		config = &Config{
			AppHost: getEnv("APP_HOST", "localhost"),
			AppPort: appPort,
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
