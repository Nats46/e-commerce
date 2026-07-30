package main

import (
	"e-com/database"
	"e-com/internal/middleware"
	"e-com/internal/user"
	"log/slog"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()
	setupLogger()

	database.OpenDbConn()
	slog.Info("database connection established")

	if err := database.DB.AutoMigrate(&user.User{}, &user.RefreshToken{}); err != nil {
		slog.Error("failed to migrate database", "error", err)
		os.Exit(1)
	}

	service := user.NewUserService(database.DB)
	handler := user.NewHandler(service)
	router := user.NewRouter(handler)

	r := gin.New()
	r.Use(middleware.RequestLogger(), gin.Recovery())
	router.Init(r)

	slog.Info("server listening", "addr", ":8080")
	if err := r.Run(":8080"); err != nil {
		slog.Error("server failed", "error", err)
		os.Exit(1)
	}
}

// setupLogger configures the default slog logger to emit structured JSON
// to stdout. Level is controlled by the LOG_LEVEL env var (default: info).
// The app never writes log files itself; the environment captures stdout.
func setupLogger() {
	var level slog.LevelVar
	if err := level.UnmarshalText([]byte(os.Getenv("LOG_LEVEL"))); err != nil {
		level.Set(slog.LevelInfo)
	}
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: &level})))
}
