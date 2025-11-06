package httpapi

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/dangdinh2405/trading-web/backend/internal/data"
	"github.com/dangdinh2405/trading-web/backend/internal/matching"
	"github.com/dangdinh2405/trading-web/backend/internal/svc"
	"github.com/dangdinh2405/trading-web/backend/internal/ws"  
)

type Handler struct {
	OrdersRepo *data.OrderRepo
	TradesRepo *data.TradeRepo
	CandleRepo *data.CandleRepo
	Rollup     *svc.CandleRollup
	DB         *pgxpool.Pool
	books      map[string]*matching.Book
}

func NewHandler(db *pgxpool.Pool) *Handler {
	books := make(map[string]*matching.Book)
	books["BTCUSDT"] = matching.NewBook("BTCUSDT")
	books["ETHUSDT"] = matching.NewBook("ETHUSDT")
	books["AAPL"] = matching.NewBook("AAPL")

	return &Handler{
		OrdersRepo: data.NewOrderRepo(db),
		TradesRepo: data.NewTradeRepo(db),
		CandleRepo: data.NewCandleRepo(db),
		Rollup:     svc.NewCandleRollup(db),
		DB:         db,
		books:      books,
	}
}

func (h *Handler) Book(symbol string) *matching.Book {
	if b, ok := h.books[symbol]; ok {
		return b
	}
	b := matching.NewBook(symbol)
	h.books[symbol] = b
	return b
}

func RegisterRoutes(r *gin.Engine) {
	db := data.GetPool()
	if db == nil {
		panic("database not initialized")
	}
	h := NewHandler(db)

	r.GET("/health", h.HealthCheck)
	r.GET("/api/candles", h.GetCandles)
	r.POST("/api/orders", h.PlaceOrder)
	r.GET("/ws/market", h.MarketWS)
	r.GET("/ws/trades", h.TradesWS)
}

func (h *Handler) MarketWS(c *gin.Context) {
	symbol := c.Query("symbol")
	if symbol == "" {
		c.JSON(400, gin.H{"error": "symbol required"})
		return
	}
	ws.MarketWS(c, h.Book(symbol))
}

func (h *Handler) TradesWS(c *gin.Context) {
	ws.TradesWS(c)
}