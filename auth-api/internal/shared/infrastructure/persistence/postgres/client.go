// ============================================================
// @file: client.go
// @author: Yosemar Andrade
// @date: 2026-01-29
// @lastModified: 2026-01-29
// @description: Cliente y configuración de conexión a PostgreSQL.
// ============================================================
package postgres

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PoolConfig struct {
	MaxConns               int32
	MinConns               int32
	MaxConnLifetimeMinutes int
	MaxConnIdleTimeMinutes int
}

func NewConnection(databaseURL string, poolConfig *PoolConfig) *pgxpool.Pool {
	log.Println("URL de base de datos:", databaseURL)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		log.Fatalf("no se pudo parsear la URL de la base de datos: %v", err)
	}

	if poolConfig != nil {
		config.MaxConns = poolConfig.MaxConns
		config.MinConns = poolConfig.MinConns
		config.MaxConnLifetime = time.Duration(poolConfig.MaxConnLifetimeMinutes) * time.Minute
		config.MaxConnIdleTime = time.Duration(poolConfig.MaxConnIdleTimeMinutes) * time.Minute
	} else {

		config.MaxConns = 10
		config.MinConns = 2
		config.MaxConnLifetime = 30 * time.Minute
		config.MaxConnIdleTime = 15 * time.Minute
	}

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		log.Fatalf("no se pudo conectar a la base de datos: %v", err)
	}

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("no se pudo hacer ping a la base de datos: %v", err)
	}

	fmt.Println("Conexión exitosa a PostgreSQL")
	return pool
}
