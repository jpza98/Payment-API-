package main

import (
	"log"
	"os"

	"payment-api/config"
	"payment-api/routes"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	if err := config.ConnectMongo(); err != nil {
		log.Fatalf("mongodb: %v", err)
	}

	r := gin.Default()
	routes.Setup(r)
	log.Printf("listening on :%s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}
