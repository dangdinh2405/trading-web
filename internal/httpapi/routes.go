package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"
    "github.com/dangdinh2405/trading-web/internal/svc"
)

func RegisterRoutes(r *gin.Engine) {
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})
	r.GET("/ws/market", MarketWS)

    r.GET("/api/price", func(c *gin.Context) {
        symbol := c.Query("symbol")
        if symbol == "" { symbol = "BTCUSDT" }
        sim := svc.GetSimulator()
        if sim == nil {
            c.JSON(http.StatusServiceUnavailable, gin.H{"error": "price service not ready"})
            return
        }
        // quick subscribe-unsubscribe to get latest tick
        ch, unsub := sim.Subscribe(symbol)
        defer unsub()
        tick := <-ch
        c.JSON(http.StatusOK, tick)
    })
}
