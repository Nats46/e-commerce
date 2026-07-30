package main

import (
	"e-com/database"
	"e-com/internal/user"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()
	database.OpenDbConn()
	log.Println("Database connection established")

	if err := database.DB.AutoMigrate(&user.User{}, &user.RefreshToken{}); err != nil {
		log.Fatal("Failed to migrate database: ", err)
	}

	service := user.NewUserService(database.DB)
	handler := user.NewHandler(service)
	router := user.NewRouter(handler)

	r := gin.Default()
	router.Init(r)

	log.Println("Listening on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
