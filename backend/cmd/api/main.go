package main

import (
	"context"
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/gin-gonic/gin"

	"github.com/dangdinh2405/trading-web/backend/internal/data"
	"github.com/dangdinh2405/trading-web/backend/internal/httpapi"
	"github.com/dangdinh2405/trading-web/backend/internal/svc"
)

func main() {
	_ = godotenv.Load()
	ctx := context.Background()

	db, err := data.NewPool(ctx)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	r := gin.Default()
	
	// Initialize candle rollup
	rollup := svc.NewCandleRollup(db)
	svc.StartScheduler(rollup)
	
	httpapi.RegisterRoutes(r)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("Server starting on port %s", port)
	log.Fatal(r.Run(":" + port))
}