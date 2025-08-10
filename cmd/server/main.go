package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"tiny_url/internal/analytics"
	"tiny_url/internal/config"
	"tiny_url/internal/database"
	"tiny_url/internal/handlers"
	"tiny_url/internal/middleware"
	"tiny_url/internal/repository"
	"tiny_url/internal/service"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

func main() {
	cfg := config.Load()

	postgres, err := database.NewPostgres(cfg)
	if err != nil {
		log.Fatal("Error connecting to PostgreSQL:", err)
	}
	defer postgres.Close()

	redis := database.NewRedis(cfg)
	defer redis.Close()

	kafkaProducer := analytics.NewKafkaProducer(cfg)
	defer kafkaProducer.Close()

	influxStore := analytics.NewInfluxStore(cfg)
	defer influxStore.Close()

	kafkaConsumer := analytics.NewKafkaConsumer(cfg, influxStore)
	defer kafkaConsumer.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		kafkaConsumer.Start(ctx)
	}()

	urlRepo := repository.NewPostgresRepository(postgres)
	cacheRepo := repository.NewRedisRepository(redis)

	urlService := service.NewURLService(urlRepo, cacheRepo, cfg)

	urlHandler := handlers.NewURLHandler(urlService)
	analyticsHandler := handlers.NewAnalyticsHandler(influxStore)
	analyticsMiddleware := middleware.NewAnalyticsMiddleware(kafkaProducer)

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

	app.Use(logger.New())
	app.Use(recover.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,HEAD,PUT,DELETE,PATCH,OPTIONS",
		AllowHeaders: "Origin,Content-Type,Accept,Authorization",
	}))

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "ok",
			"service": "TinyURL",
		})
	})

	api := app.Group("/api/v1")

	api.Post("/shorten", middleware.APIKeyAuth(cfg.APIKey), urlHandler.ShortenURL)

	api.Delete("/delete/:code", middleware.APIKeyAuth(cfg.APIKey), urlHandler.DeleteURL)

	api.Get("/stats/:code", middleware.APIKeyAuth(cfg.APIKey), analyticsHandler.GetURLStats)

	app.Get("/:code", analyticsMiddleware.TrackRedirect(), urlHandler.RedirectToOriginal)

	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan
		log.Println("🛑 Shutting down server...")
		cancel()
		if err := app.Shutdown(); err != nil {
			log.Printf("Error during app shutdown: %v", err)
		}
		wg.Wait()
		log.Println("✅ Background workers stopped")
	}()

	log.Printf("🚀 Server started on port %s", cfg.Port)
	log.Fatal(app.Listen(":" + cfg.Port))
}
