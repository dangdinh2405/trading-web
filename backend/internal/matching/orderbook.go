package matching

import (
	"sort"
	"sync"
)

type PriceLevel struct {
	PriceI int64
	Q      []*Order
}

type Book struct {
	mu   sync.RWMutex
	sym  string
	bids map[int64]*PriceLevel // price -> level
	asks map[int64]*PriceLevel // price -> level
}

func NewBook(symbol string) *Book {
	return &Book{
		sym:  symbol,
		bids: make(map[int64]*PriceLevel),
		asks: make(map[int64]*PriceLevel),
	}
}

func (b *Book) GetBestBid() *PriceLevel {
	b.mu.RLock()
	defer b.mu.RUnlock()
	if len(b.bids) == 0 {
		return nil
	}
	var maxPrice int64 = -1
	for p := range b.bids {
		if p > maxPrice {
			maxPrice = p
		}
	}
	return b.bids[maxPrice]
}

func (b *Book) GetBestAsk() *PriceLevel {
	b.mu.RLock()
	defer b.mu.RUnlock()
	if len(b.asks) == 0 {
		return nil
	}
	var minPrice int64 = 1e18
	for p := range b.asks {
		if p < minPrice {
			minPrice = p
		}
	}
	return b.asks[minPrice]
}

func (b *Book) AddBid(o *Order) {
	b.mu.Lock()
	defer b.mu.Unlock()
	level, ok := b.bids[o.PriceI]
	if !ok {
		level = &PriceLevel{PriceI: o.PriceI, Q: []*Order{}}
		b.bids[o.PriceI] = level
	}
	level.Q = append(level.Q, o)
}

func (b *Book) AddAsk(o *Order) {
	b.mu.Lock()
	defer b.mu.Unlock()
	level, ok := b.asks[o.PriceI]
	if !ok {
		level = &PriceLevel{PriceI: o.PriceI, Q: []*Order{}}
		b.asks[o.PriceI] = level
	}
	level.Q = append(level.Q, o)
}

func (b *Book) RemoveBidLevel(priceI int64) {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.bids, priceI)
}

func (b *Book) RemoveAskLevel(priceI int64) {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.asks, priceI)
}

func (b *Book) GetDepth(depth int) (bids, asks []PriceLevel) {
	b.mu.RLock()
	defer b.mu.RUnlock()

	var bidPrices []int64
	for p := range b.bids {
		bidPrices = append(bidPrices, p)
	}
	sort.Slice(bidPrices, func(i, j int) bool { return bidPrices[i] > bidPrices[j] })
	for i, p := range bidPrices {
		if i >= depth {
			break
		}
		bids = append(bids, *b.bids[p])
	}

	var askPrices []int64
	for p := range b.asks {
		askPrices = append(askPrices, p)
	}
	sort.Slice(askPrices, func(i, j int) bool { return askPrices[i] < askPrices[j] })
	for i, p := range askPrices {
		if i >= depth {
			break
		}
		asks = append(asks, *b.asks[p])
	}
	return
}