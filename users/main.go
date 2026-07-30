package main

import (
	"e-com/database"
	"log"

	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()
	database.OpenDbConn()
	if database.DB != nil {
		log.Println("Database connection established")
	}

	log.Println("Opened on port :8080")
}