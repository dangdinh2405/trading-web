package main

import (
	"context"
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/gin-gonic/gin"

	"github.com/dangdinh2405/trading-web/internal/data"
	"github.com/dangdinh2405/trading-web/internal/httpapi"
    "github.com/dangdinh2405/trading-web/internal/svc"
)

func main() {
	_ = godotenv.Load()
	ctx := context.Background()

	// DB (có thể tạm bỏ qua nếu chưa cần)
	if _, err := data.NewPool(ctx); err != nil {
		log.Println("DB not connected (dev ok):", err)
	}

	r := gin.Default()
    // init price simulator service
    svc.InitGlobalSimulator([]string{"BTCUSDT","ETHUSDT","AAPL"})
	httpapi.RegisterRoutes(r)

	port := os.Getenv("PORT")
	if port == "" { port = "8080" }
	log.Fatal(r.Run(":" + port))
}
