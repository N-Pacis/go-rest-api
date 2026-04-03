package main

import (
	"go-rest-api/internal/handler"
	"go-rest-api/internal/repository"
	"go-rest-api/internal/service"
	"go-rest-api/pkg/config"
	"go-rest-api/pkg/db"
	"log"
	"net/http"
)

func main() {
	cfg := config.Load()

	database := db.Connect(cfg)
	defer database.Close()

	userRepo := repository.NewUserRepository(database)
	userSvc := service.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(userSvc)

	mux := http.NewServeMux()
	userHandler.RegisterRoutes(mux)

	log.Printf("server running on port %s", cfg.Port)

	log.Fatal(http.ListenAndServe(":"+cfg.Port, mux))
}
