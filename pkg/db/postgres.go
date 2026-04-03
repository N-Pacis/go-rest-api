package db

import (
	"database/sql"
	"fmt"
	"go-rest-api/pkg/config"
	"log"

	_ "github.com/lib/pq"
)

func Connect(cfg *config.Config) *sql.DB {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName,
	)

	database, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}

	if err := database.Ping(); err != nil {
		log.Fatalf("database unreachable: %v", err)
	}

	log.Println("database connected")
	return database
}
