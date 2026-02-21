package main

import (
	"log"
	"os"

	"github.com/KirTrub/Infotecs_EWallet/internal/handlers"
	"github.com/KirTrub/Infotecs_EWallet/internal/repo"
	"github.com/KirTrub/Infotecs_EWallet/internal/services"
	"github.com/gofiber/fiber/v3"
)

func main() {

	db, err := repo.NewPostgresDB(repo.Config{
		Host:     os.Getenv("DB_HOST"),
		Port:     os.Getenv("DB_PORT"),
		Username: os.Getenv("DB_USER"),
		DBName:   os.Getenv("DB_NAME"),
		SSLMode:  os.Getenv("DB_SSLMODE"),
		Password: os.Getenv("DB_PASSWORD"),
	})

	if err != nil {
		log.Fatal(err)
	}

	if err := repo.PrepareDB(db); err != nil {
		log.Fatal(err)
	}

	app := fiber.New()

	repo := repo.NewRepository(db)
	service := services.NewService(repo)
	handlers := handlers.NewHandler(service)

	handlers.InitRoutes(app)

	err = app.Listen(":8080")
	if err != nil {
		log.Fatal(err)
	}

}
