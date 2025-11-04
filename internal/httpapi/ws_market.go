package httpapi

import (
    "net/http"

    "github.com/gin-gonic/gin"
    "github.com/gorilla/websocket"

    "github.com/dangdinh2405/trading-web/internal/svc"
)

var upgrader = websocket.Upgrader{ CheckOrigin: func(r *http.Request) bool { return true } }

func MarketWS(c *gin.Context) {
    conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
    if err != nil { return }
    defer conn.Close()

    symbol := c.Query("symbol")
    if symbol == "" { symbol = "BTCUSDT" }

    sim := svc.GetSimulator()
    if sim == nil {
        // service not initialized
        _ = conn.WriteJSON(gin.H{"error": "price service not ready"})
        return
    }
    ch, unsubscribe := sim.Subscribe(symbol)
    defer unsubscribe()

    for tick := range ch {
        if err := conn.WriteJSON(tick); err != nil {
            break
        }
    }
}
