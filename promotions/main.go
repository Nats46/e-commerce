package main

import (
	"log/slog"
	"os"
	"promotions/database"
	"promotions/internal/handler"
	"promotions/internal/middleware"
	"promotions/internal/model"
	"promotions/internal/repository"
	"promotions/internal/router"
	"promotions/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()
	setupLogger()

	database.OpenDbConn()
	slog.Info("database connection established")

	if err := database.DB.AutoMigrate(&model.Coupon{}, &model.Campaign{}); err != nil {
		slog.Error("failed to migrate database", "error", err)
		os.Exit(1)
	}

	repo := repository.NewRepository(database.DB)
	svc := service.NewPromotionService(repo)
	h := handler.NewHandler(svc)
	rtr := router.NewRouter(h)

	r := gin.New()
	r.Use(middleware.RequestLogger(), gin.Recovery())
	rtr.Init(r)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8083"
	}
	addr := ":" + port

	slog.Info("promotions service listening", "addr", addr)
	if err := r.Run(addr); err != nil {
		slog.Error("server failed", "error", err)
		os.Exit(1)
	}
}

func setupLogger() {
	var level slog.LevelVar
	if err := level.UnmarshalText([]byte(os.Getenv("LOG_LEVEL"))); err != nil {
		level.Set(slog.LevelInfo)
	}
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: &level})))
}
