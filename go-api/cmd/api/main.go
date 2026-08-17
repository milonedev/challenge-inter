package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"

	"go-api/internal/config"
	"go-api/internal/handlers"
	"go-api/internal/services"

	_ "go-api/docs"

	swagger "github.com/gofiber/swagger"
)

// @title           Matrix QR API
// @version         1.0
// @description     API en Go (Fiber) que calcula la factorizacion QR de una matriz y delega el calculo de estadísticas a la API en Node.js.
// @host            localhost:8080
// @BasePath        /
func main() {
	cfg := config.Load()

	nodeClient := services.NewNodeClient(cfg.NodeAPIURL)
	qrHandler := handlers.NewQRHandler(nodeClient)

	app := fiber.New(fiber.Config{
		AppName: "API GO",
	})

	app.Use(recover.New())
	app.Use(logger.New())
	app.Use(cors.New())

	app.Get("/health", handlers.Health)
	app.Get("/swagger/*", swagger.HandlerDefault)

	api := app.Group("/api/v1")
	api.Post("/matrix/qr", qrHandler.Process)

	log.Printf("Matrix QR API escuchando en el puerto %s (Node API: %s)", cfg.Port, cfg.NodeAPIURL)
	log.Fatal(app.Listen(":" + cfg.Port))
}
