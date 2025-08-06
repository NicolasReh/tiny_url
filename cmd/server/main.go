package main

import (
	"tiny_url/internal/config"
	"tiny_url/internal/database"
	"tiny_url/internal/handlers"
	"tiny_url/internal/logger"
	"tiny_url/internal/middleware"
	"tiny_url/internal/repository"
	"tiny_url/internal/service"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"go.uber.org/zap"
)

func main() {
	logger.Init()
	defer logger.Sync()

	cfg := config.Load()

	postgres, err := database.NewPostgres(cfg)
	if err != nil {
		logger.Fatal("Error connecting to PostgreSQL", zap.Error(err))
	}
	defer postgres.Close()

	redis := database.NewRedis(cfg)
	defer redis.Close()

	urlRepo := repository.NewPostgresRepository(postgres)
	cacheRepo := repository.NewRedisRepository(redis)

	urlService := service.NewURLService(urlRepo, cacheRepo, cfg)

	urlHandler := handlers.NewURLHandler(urlService)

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

	app.Use(middleware.StructuredLogging())
	app.Use(recover.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,HEAD,PUT,DELETE,PATCH,OPTIONS",
		AllowHeaders: "Origin,Content-Type,Accept,Authorization",
	}))
	app.Use(middleware.PrometheusMiddleware())

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "ok",
			"service": "TinyURL",
		})
	})

	app.Get("/metrics", middleware.MetricsHandler())

	api := app.Group("/api/v1")

	api.Post("/shorten", middleware.APIKeyAuth(cfg.APIKey), urlHandler.ShortenURL)

	api.Get("/stats/:code", urlHandler.GetURLStats)

	api.Delete("/delete/:code", middleware.APIKeyAuth(cfg.APIKey), urlHandler.DeleteURL)

	app.Get("/:code", urlHandler.RedirectToOriginal)

	logger.Info("🚀 Server started", zap.String("port", cfg.Port))
	if err := app.Listen(":" + cfg.Port); err != nil {
		logger.Fatal("Server stopped", zap.Error(err))
	}
}
