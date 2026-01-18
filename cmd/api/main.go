package main

import (
	"be-gin-pg/internal/config"
	"be-gin-pg/internal/database"
	"be-gin-pg/internal/routes"
	"be-gin-pg/internal/logger"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {

	var cfg *config.Config
	var err error
	cfg, err = config.Load()

	if err != nil {
		log.Fatal("Failed to load configuration:", err)
	}

	logger.Init()

	var pool *pgxpool.Pool
	pool, err = database.Connect(cfg.DatabaseURL)

	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	defer pool.Close()

	// ambil router dari package routes
	router := routes.ServiceRouter(pool)

	router.Run(":" + cfg.Port)
}
