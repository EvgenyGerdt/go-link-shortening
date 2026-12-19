package main

import (
	"log"

	"github.com/EvgenyGerdt/go-link-shortening.git/internal/config"
	"github.com/EvgenyGerdt/go-link-shortening.git/internal/handler"
	"github.com/EvgenyGerdt/go-link-shortening.git/internal/middleware"
	"github.com/EvgenyGerdt/go-link-shortening.git/internal/repository"
	"github.com/EvgenyGerdt/go-link-shortening.git/internal/service"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func main() {
	cfg := config.NewConfig()
	router := gin.New()

	logger, err := zap.NewDevelopment()

	if err != nil {
		log.Fatalf("can't initialize zap logger: %v", err)
	}

	defer logger.Sync()

	sugar := logger.Sugar()

	// Repositories
	fileRepo, err := repository.NewFileRepository(cfg.FileStoragePath)
	if err != nil {
		sugar.Fatal(err)
	}
	// Services
	shortenerService := service.NewShortener(fileRepo)
	// Handlers
	h := handler.NewHandler(shortenerService, cfg.BaseURL)

	router.Use(middleware.WithLogging(sugar))
	router.Use(gin.Recovery())
	router.Use(middleware.GzipMiddleware())

	router.POST("/", h.ShortenURL)
	router.GET("/:id", h.ResolveURL)
	router.GET("/", h.ResolveURL)
	router.POST("/api/shorten", h.ShortenURLJSON)

	if err := router.Run(cfg.ServerAddress); err != nil {
		sugar.Fatal(err)
	}
}
