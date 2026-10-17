package middleware

import (
	"strings"
	"time"

	"ic-plus-backend/config"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// CORSMiddleware returns a configured CORS middleware.
// It allows origins from config, Vercel domains, and ngrok URLs.
func CORSMiddleware() gin.HandlerFunc {
	cfg := config.GetConfig()

	allowedSet := make(map[string]bool, len(cfg.AllowedOrigins))
	for _, o := range cfg.AllowedOrigins {
		allowedSet[strings.TrimSpace(o)] = true
	}

	return cors.New(cors.Config{
		AllowOriginFunc: func(origin string) bool {
			// Allow explicitly configured origins
			if allowedSet[origin] {
				return true
			}

			// Allow official Indah Care Vercel production domain
			if origin == "https://indah-care.vercel.app" {
				return true
			}

			// In development mode only: allow localhost and verified ngrok subdomains
			if cfg.AppEnv != "production" {
				if strings.HasPrefix(origin, "http://localhost:") ||
					strings.HasPrefix(origin, "http://127.0.0.1:") ||
					strings.HasSuffix(origin, ".ngrok-free.app") ||
					strings.HasSuffix(origin, ".ngrok.io") ||
					strings.HasSuffix(origin, ".ngrok-free.dev") {
					return true
				}
			}

			return false
		},

		AllowMethods: []string{
			"GET",
			"POST",
			"PUT",
			"PATCH",
			"DELETE",
			"OPTIONS",
			"HEAD",
		},

		AllowHeaders: []string{
			"Content-Type",
			"Authorization",
			"Origin",
			"Accept",
			"X-Requested-With",
			"ngrok-skip-browser-warning",
		},

		ExposeHeaders: []string{
			"Content-Length",
			"Content-Type",
		},

		AllowCredentials: true,

		MaxAge: 12 * time.Hour,
	})
}