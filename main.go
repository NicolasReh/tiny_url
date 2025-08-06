package main

import (
	"log"
	"tiny_url/config"
	"tiny_url/database"
	"tiny_url/handlers"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

func main() {
	// Cargar configuración
	cfg := config.Load()

	// Conectar a PostgreSQL
	postgres, err := database.NewPostgres(cfg)
	if err != nil {
		log.Fatal("Error conectando a PostgreSQL:", err)
	}
	defer postgres.Close()

	// Conectar a Redis
	redis := database.NewRedis(cfg)
	defer redis.Close()

	// Crear handler
	urlHandler := handlers.NewURLHandler(postgres, redis, cfg)

	// Crear aplicación Fiber
	app := fiber.New(fiber.Config{
		AppName: "TinyURL Service v1.0.0",
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			return c.Status(code).JSON(fiber.Map{
				"error": err.Error(),
			})
		},
	})

	// Middlewares
	app.Use(logger.New())
	app.Use(recover.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,HEAD,PUT,DELETE,PATCH,OPTIONS",
		AllowHeaders: "Origin,Content-Type,Accept,Authorization",
	}))

	// Ruta de salud
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "ok",
			"service": "TinyURL",
		})
	})

	// API routes
	api := app.Group("/api/v1")

	// Crear URL corta
	api.Post("/shorten", urlHandler.ShortenURL)

	// Obtener estadísticas de una URL
	api.Get("/stats/:code", urlHandler.GetURLStats)

	// Ruta de redirección
	app.Get("/:code", urlHandler.RedirectToOriginal)

	// Iniciar servidor
	log.Printf("🚀 Servidor iniciado en puerto %s", cfg.Port)
	log.Fatal(app.Listen(":" + cfg.Port))
}
