package httpapi

import (
	"net/http"
	"time"
	"github.com/gin-gonic/gin"
	"github.com/dangdinh2405/trading-web/backend/internal/util"
	"github.com/dangdinh2405/trading-web/backend/internal/matching"
	"github.com/dangdinh2405/trading-web/backend/internal/ws"
)

type PlaceOrderReq struct {
	UserID string   `json:"user_id"`
	Symbol string   `json:"symbol"`
	Side   string   `json:"side"`   // buy|sell
	Type   string   `json:"type"`   // limit|market
	Price  *float64 `json:"price"`  // required if limit
	Qty    float64  `json:"qty"`
}

func (h *Handler) PlaceOrder(c *gin.Context) {
	var req PlaceOrderReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	o := &matching.Order{
		ID:      util.NewID(),
		UserID:  req.UserID,
		Symbol:  req.Symbol,
		Side:    map[string]matching.Side{"buy": matching.Buy, "sell": matching.Sell}[req.Side],
		Type:    map[string]matching.OrdType{"limit": matching.Limit, "market": matching.Market}[req.Type],
		QtyI:    util.ToInt(req.Qty),
		RemainI: util.ToInt(req.Qty),
	}
	if o.Type == matching.Limit && req.Price != nil {
		o.PriceI = util.ToInt(*req.Price)
	}

	fills, resting := matching.Match(h.Book(req.Symbol), o)
	
	// persist orders/trades + emit WS + rollup.OnTrade for each fill
	for _, tr := range fills {
		h.TradesRepo.Save(c, req.Symbol, tr.PriceI, tr.QtyI, tr.BuyOrderID, tr.SellOrderID, time.Now())
		h.Rollup.OnTrade(req.Symbol, tr.PriceI, tr.QtyI, time.Now())
		ws.BroadcastTrade(req.Symbol, tr.PriceI, tr.QtyI)
	}
	if resting != nil {
		h.OrdersRepo.Save(c, resting)
	}

	c.JSON(http.StatusOK, gin.H{"fills": fills, "resting": resting})
}