package ws

import (
	"log"
	"net/http"
	"time" 
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var marketUpgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

var tradeBroadcast = make(chan map[string]interface{}, 256)

func TradesWS(c *gin.Context) {
	conn, err := marketUpgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Println("upgrade error:", err)
		return
	}
	defer conn.Close()

	for trade := range tradeBroadcast {
		if err := conn.WriteJSON(trade); err != nil {
			log.Println("write error:", err)
			break
		}
	}
}

func BroadcastTrade(symbol string, priceI, qtyI int64) {
	tradeBroadcast <- map[string]interface{}{
		"type":    "trade",
		"symbol":  symbol,
		"price":   float64(priceI) / 1e8,
		"qty":     float64(qtyI) / 1e8,
		"ts":      time.Now().UnixMilli(),
	}
}