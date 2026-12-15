package main

import (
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
	router := gin.Default()

	logger, err := zap.NewDevelopment()

	if err != nil {
		panic(err)
	}

	defer logger.Sync()

	sugar := logger.Sugar()

	// Repositories
	linkRepo, err := repository.NewLinkRepository(cfg.FileStoragePath)
	if err != nil {
		sugar.Fatal(err)
	}
	// Services
	shortenerService := service.NewShortener(linkRepo)
	// Handlers
	h := handler.NewHandler(shortenerService, cfg.BaseURL)

	router.Use(middleware.WithLogging(sugar))
	router.Use(middleware.GzipMiddleware())

	router.POST("/", h.ShortenURL)
	router.GET("/:id", h.ResolveURL)
	router.GET("/", h.ResolveURL)
	router.POST("/api/shorten", h.ShortenURLJSON)

	if err := router.Run(cfg.ServerAddress); err != nil {
		sugar.Fatal(err)
	}
}
