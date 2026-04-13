package router

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	_ "github.com/skaotico/auth-api/docs"
	"github.com/skaotico/auth-api/internal/auth/application/usecase"
	"github.com/skaotico/auth-api/internal/auth/domain/repository"
	"github.com/skaotico/auth-api/internal/auth/domain/service"
	"github.com/skaotico/auth-api/internal/auth/infrastructure/http/handler"
	"github.com/skaotico/auth-api/internal/auth/infrastructure/http/middleware"
	httpSwagger "github.com/swaggo/http-swagger"
)

func NewRouter(userRepo repository.UserRepository, tokenRepo repository.TokenRepository, tokenService service.TokenService, apiVersion string) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.JSONResponseMiddleware)

	// Dependency Injection: Use Cases
	loginUC := usecase.NewLoginUseCase(userRepo, tokenRepo, tokenService)
	refreshUC := usecase.NewRefreshTokenUseCase(tokenService)

	// Dependency Injection: Handler
	authHandler := handler.NewAuthHandler(loginUC, refreshUC)

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`))
	})

	r.Get("/swagger/*", httpSwagger.WrapHandler)

	r.Route("/api/"+apiVersion, func(r chi.Router) {
		r.Post("/auth/login", authHandler.Login)
		r.Post("/auth/refresh", authHandler.Refresh)
	})

	return r
}
