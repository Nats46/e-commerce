package main

import (
	"log/slog"
	"orders/database"
	"orders/internal/handler"
	"orders/internal/middleware"
	"orders/internal/model"
	"orders/internal/repository"
	"orders/internal/router"
	"orders/internal/service"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()
	setupLogger()

	database.OpenDbConn()
	slog.Info("database connection established")

	if err := database.DB.AutoMigrate(&model.Order{}, &model.OrderItem{}); err != nil {
		slog.Error("failed to migrate database", "error", err)
		os.Exit(1)
	}

	repo := repository.NewRepository(database.DB)
	svc := service.NewOrderService(repo)
	h := handler.NewHandler(svc)
	rtr := router.NewRouter(h)

	r := gin.New()
	r.Use(middleware.RequestLogger(), gin.Recovery())
	rtr.Init(r)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8082"
	}
	addr := ":" + port

	slog.Info("orders service listening", "addr", addr)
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
