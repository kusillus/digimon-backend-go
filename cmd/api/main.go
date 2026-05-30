package main

import (
	"database/sql"
	"log"
	"os"

	"digimon-backend/internal/adapters/handlers"
	"digimon-backend/internal/adapters/repositories"
	"digimon-backend/internal/core/services"

	"github.com/gofiber/fiber/v2"
	_ "github.com/lib/pq"
)

func main() {
	dbConnString := os.Getenv("DATABASE_URL")
	if dbConnString == "" {
		dbConnString = "postgres://postgres:postgres@localhost:5432/digimons?sslmode=disable"
	}

	db, err := sql.Open("postgres", dbConnString)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v\n", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("Unable to ping database: %v\n", err)
	}

	repo := repositories.NewPostgresRepository(db)
	service := services.NewDigimonService(repo)
	handler := handlers.NewHTTPHandler(service)

	app := fiber.New()

	app.Get("/digimons", handler.GetAll)
	app.Get("/digimons/:id", handler.GetByID)
	app.Get("/digimons/name/:name", handler.GetByName)

	log.Fatal(app.Listen(":8080"))
}
