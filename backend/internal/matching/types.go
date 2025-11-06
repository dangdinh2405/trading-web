// backend/internal/matching/types.go
package matching

type Side int
const ( Buy Side = iota; Sell )

type OrdType int
const ( Limit OrdType = iota; Market )

type Order struct {
	ID, UserID, Symbol string
	Side   Side
	Type   OrdType
	PriceI int64 // scaled 1e8; nil/0 if market (check Type)
	QtyI   int64
	RemainI int64
	Ts     int64 
}

type Trade struct {
	PriceI int64
	QtyI   int64
	BuyOrderID, SellOrderID string
	Ts int64
}
