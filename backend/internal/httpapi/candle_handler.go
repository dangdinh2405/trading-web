package httpapi

import (
	"net/http"
	"strconv"
	"time"
	"github.com/gin-gonic/gin"
	"github.com/dangdinh2405/trading-web/backend/internal/util"
)

func (h *Handler) GetCandles(c *gin.Context) {
	sym := c.Query("symbol")
	if sym == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "symbol required"})
		return
	}
	limit := 500
	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil {
			limit = parsed
		}
	}

	rows, err := h.DB.Query(c, `
		SELECT open_time, open_i, high_i, low_i, close_i, volume_i, close_time
		FROM candles
		WHERE symbol=$1 AND interval='1d'
		ORDER BY open_time DESC LIMIT $2
	`, sym, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	type Item struct {
		OpenTime  int64   `json:"openTime"`
		Open      float64 `json:"open"`
		High      float64 `json:"high"`
		Low       float64 `json:"low"`
		Close     float64 `json:"close"`
		Volume    float64 `json:"volume"`
		CloseTime int64   `json:"closeTime"`
	}

	var out []Item
	for rows.Next() {
		var ot, ct time.Time
		var oi, hi, li, ci, vi int64
		if err := rows.Scan(&ot, &oi, &hi, &li, &ci, &vi, &ct); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		out = append(out, Item{
			OpenTime:  ot.UnixMilli(),
			Open:      util.ToFloat(oi),
			High:      util.ToFloat(hi),
			Low:       util.ToFloat(li),
			Close:     util.ToFloat(ci),
			Volume:    util.ToFloat(vi),
			CloseTime: ct.UnixMilli(),
		})
	}
	c.JSON(http.StatusOK, out)
}