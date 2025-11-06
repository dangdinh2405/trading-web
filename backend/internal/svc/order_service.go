package svc

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/dangdinh2405/trading-web/backend/internal/data"
	"github.com/dangdinh2405/trading-web/backend/internal/matching"
	"github.com/dangdinh2405/trading-web/backend/internal/util"
	"github.com/dangdinh2405/trading-web/backend/internal/ws"
)

type OrderService struct {
	Orders *data.OrderRepo
	Trades *data.TradeRepo
	Rollup *CandleRollup
	books  map[string]*matching.Book
}

func NewOrderService(db *pgxpool.Pool) *OrderService {
	return &OrderService{
		Orders: data.NewOrderRepo(db),
		Trades: data.NewTradeRepo(db),
		Rollup: NewCandleRollup(db),
		books:  make(map[string]*matching.Book),
	}
}

func (s *OrderService) Book(symbol string) *matching.Book {
	if b, ok := s.books[symbol]; ok {
		return b
	}
	b := matching.NewBook(symbol)
	s.books[symbol] = b
	return b
}

type PlaceOrderInput struct {
	UserID string
	Symbol string
	Side   string   // buy|sell
	Type   string   // limit|market
	Price  *float64 // required if limit
	Qty    float64
}

func (s *OrderService) PlaceOrder(ctx context.Context, in PlaceOrderInput) (fills []matching.Trade, resting *matching.Order, err error) {
	o := &matching.Order{
		ID:      util.NewID(),
		UserID:  in.UserID,
		Symbol:  in.Symbol,
		Side:    map[string]matching.Side{"buy": matching.Buy, "sell": matching.Sell}[in.Side],
		Type:    map[string]matching.OrdType{"limit": matching.Limit, "market": matching.Market}[in.Type],
		QtyI:    util.ToInt(in.Qty),
		RemainI: util.ToInt(in.Qty),
	}
	if o.Type == matching.Limit && in.Price != nil {
		o.PriceI = util.ToInt(*in.Price)
	}

	fills, resting = matching.Match(s.Book(in.Symbol), o)

	now := time.Now()
	for _, tr := range fills {
		_ = s.Trades.Save(ctx, in.Symbol, tr.PriceI, tr.QtyI, tr.BuyOrderID, tr.SellOrderID, now)
		s.Rollup.OnTrade(in.Symbol, tr.PriceI, tr.QtyI, now)
		ws.BroadcastTrade(in.Symbol, tr.PriceI, tr.QtyI)
	}
	if resting != nil {
		_ = s.Orders.Save(ctx, resting)
	}
	return
}