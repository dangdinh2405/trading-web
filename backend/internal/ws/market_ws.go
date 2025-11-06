package ws

import (
	"log"
	"net/http"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/dangdinh2405/trading-web/backend/internal/matching"
)

var tradesUpgrader  = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func MarketWS(c *gin.Context, book *matching.Book) {
	conn, err := tradesUpgrader .Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Println("upgrade error:", err)
		return
	}
	defer conn.Close()

	// Send initial depth
	bids, asks := book.GetDepth(20)
	if err := conn.WriteJSON(gin.H{
		"type": "depth",
		"bids": bids,
		"asks": asks,
	}); err != nil {
		log.Println("write error:", err)
		return
	}

	// Keep connection alive
	for {
		if _, _, err := conn.NextReader(); err != nil {
			break
		}
	}
}