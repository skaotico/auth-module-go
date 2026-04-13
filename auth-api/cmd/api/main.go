// ============================================================
// @file: main.go
// @author: Yosemar Andrade
// @date: 2026-01-29
// @lastModified: 2026-01-29
// @description: Punto de entrada de la aplicación API de autenticación.
// ============================================================
package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/skaotico/auth-api/internal/auth/infrastructure/http/router"
	postgresRepo "github.com/skaotico/auth-api/internal/auth/infrastructure/persistence/postgres"
	redisRepo "github.com/skaotico/auth-api/internal/auth/infrastructure/persistence/redis"
	"github.com/skaotico/auth-api/internal/auth/infrastructure/security/jwt"
	"github.com/skaotico/auth-api/internal/shared/config"
	"github.com/skaotico/auth-api/internal/shared/infrastructure/persistence/postgres"
	"github.com/skaotico/auth-api/internal/shared/infrastructure/persistence/redis"
	_ "github.com/swaggo/http-swagger"
)

// @title           Auth API
// @version         1.0
// @description     Servicio de autenticación y gestión de usuarios.
// @termsOfService  http://swagger.io/terms/

// @contact.name   Soporte API
// @contact.email  yos.andrade@gmail.com

// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html

// @host      localhost:8081
// @BasePath  /api/v1

func main() {
	cfg := config.Load()

	poolConfig := &postgres.PoolConfig{
		MaxConns:               cfg.DBMaxConns,
		MinConns:               cfg.DBMinConns,
		MaxConnLifetimeMinutes: cfg.DBMaxConnLifetimeMinutes,
		MaxConnIdleTimeMinutes: cfg.DBMaxConnIdleTimeMinutes,
	}
	dbPool := postgres.NewConnection(cfg.DatabaseURL, poolConfig)
	defer dbPool.Close()

	userRepo := postgresRepo.NewUserRepository(dbPool)

	redisClient, err := redis.NewRedisClient(cfg.RedisHost, cfg.RedisPort, cfg.RedisPassword, cfg.RedisDB)
	if err != nil {
		log.Fatalf("Error conectando a Redis: %v", err)
	}
	defer redisClient.Close()

	tokenRepo := redisRepo.NewTokenRepository(redisClient)

	// Inyectamos como service.TokenService (Dominio)
	tokenService := jwt.NewJWTService(cfg.JWTSecret)

	httpRouter := router.NewRouter(userRepo, tokenRepo, tokenService, cfg.APIVersion)

	addr := fmt.Sprintf(":%d", cfg.Port)

	printStartupBanner(cfg, httpRouter)

	log.Fatal(http.ListenAndServe(addr, httpRouter))
}

func printStartupBanner(cfg *config.Config, r http.Handler) {
	fmt.Println(`
    _         _   _        _    ____ ___ 
   / \  _   _| |_| |__    / \  |  _ \_ _|
  / _ \| | | | __| '_ \  / _ \ | |_) | | 
 / ___ \ |_| | |_| | | |/ ___ \|  __/| | 
/_/   \_\__,_|\__|_| |_/_/   \_\_|  |___|
                                         `)
	fmt.Println("==================================================")
	fmt.Printf(" Servicio Iniciado Exitosamente\n")
	fmt.Println("==================================================")
	fmt.Printf(" Ambiente      : %s\n", cfg.Env)
	fmt.Printf(" Puerto        : %d\n", cfg.Port)
	fmt.Println("--------------------------------------------------")
	fmt.Printf(" Base de Datos : %s\n", cfg.DBName)
	fmt.Printf(" Host DB       : %s:%s\n", cfg.DBHost, cfg.DBPort)
	fmt.Println("--------------------------------------------------")
	fmt.Printf(" Pool Conexiones\n")
	fmt.Printf("   ├─ Max Conexiones : %d\n", cfg.DBMaxConns)
	fmt.Printf("   ├─ Min Conexiones : %d\n", cfg.DBMinConns)
	fmt.Printf("   ├─ Max Vida (min) : %d\n", cfg.DBMaxConnLifetimeMinutes)
	fmt.Printf("   └─ Max Idle (min) : %d\n", cfg.DBMaxConnIdleTimeMinutes)
	fmt.Println("--------------------------------------------------")
	fmt.Printf(" Redis\n")
	fmt.Printf("   ├─ Host : %s:%d\n", cfg.RedisHost, cfg.RedisPort)
	fmt.Printf("   └─ DB   : %d\n", cfg.RedisDB)
	fmt.Println("--------------------------------------------------")
	fmt.Println(" Endpoints Disponibles")

	if routes, ok := r.(chi.Routes); ok {
		if err := chi.Walk(routes, func(method string, route string, handler http.Handler, middlewares ...func(http.Handler) http.Handler) error {
			fmt.Printf("   %-7s %s\n", method, route)
			return nil
		}); err != nil {
			fmt.Printf("   Error al listar rutas: %s\n", err)
		}
	}

	fmt.Println("--------------------------------------------------")
	fmt.Println(" Documentación")
	fmt.Printf("   Swagger UI  : http://localhost:%d/swagger/index.html\n", cfg.Port)
	fmt.Printf("   Swagger JSON: http://localhost:%d/swagger/doc.json\n", cfg.Port)
	fmt.Println("==================================================")
	fmt.Println(" Esperando peticiones...")
	fmt.Println("")
}
