// ============================================================
// @file: router.go
// @author: Yosemar Andrade
// @date: 2026-01-29
// @lastModified: 2026-01-29
// @description: Configuración del enrutador HTTP y definición de rutas.
// ============================================================
package router

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	_ "github.com/skaotico/auth-api/docs"
	"github.com/skaotico/auth-api/internal/auth/domain/repository"
	"github.com/skaotico/auth-api/internal/auth/infrastructure/http/handler"
	"github.com/skaotico/auth-api/internal/auth/infrastructure/http/middleware"
	"github.com/skaotico/auth-api/internal/auth/infrastructure/security/jwt"
	httpSwagger "github.com/swaggo/http-swagger"
)

func NewRouter(userRepo repository.UserRepository, tokenRepo repository.TokenRepository, jwtService jwt.JWTService, apiVersion string) http.Handler {
	r := chi.NewRouter()

	// global middleware for consistent JSON envelope
	r.Use(middleware.JSONResponseMiddleware)

	authHandler := handler.NewAuthHandler(userRepo, tokenRepo, jwtService)

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})

	r.Get("/swagger/*", httpSwagger.WrapHandler)

	r.Route("/api/"+apiVersion, func(r chi.Router) {
		r.Post("/auth/login", authHandler.Login)
	})

	return r
}
