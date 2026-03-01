package main

import (
	"log"
	"os"

	"payment-api/config"
	"payment-api/routes"
	"payment-api/ws"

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

	hub := ws.NewHub()
	ws.SetDefaultHub(hub)
	go hub.Run()

	r := gin.Default()
	routes.Setup(r, hub)
	log.Printf("listening on :%s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}
