package svc

import (
	"math/rand"
	"sync"
	"time"

	"github.com/dangdinh2405/trading-web/internal/domain"
)

type PriceSimulator struct {
	mu       sync.RWMutex
	streams  map[string]*symbolStream
	started  bool
}

type symbolStream struct {
	price   float64
	subs    map[chan domain.Tick]struct{}
	closing chan struct{}
}

var globalSim *PriceSimulator
var once sync.Once

func InitGlobalSimulator(symbols []string) *PriceSimulator {
	once.Do(func() {
		globalSim = &PriceSimulator{ streams: make(map[string]*symbolStream) }
		for _, s := range symbols {
			globalSim.ensureSymbol(s, seedPrice(s))
		}
		globalSim.started = true
	})
	return globalSim
}

func GetSimulator() *PriceSimulator { return globalSim }

func (p *PriceSimulator) ensureSymbol(symbol string, initial float64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if _, ok := p.streams[symbol]; ok { return }
	ss := &symbolStream{
		price:   initial,
		subs:    make(map[chan domain.Tick]struct{}),
		closing: make(chan struct{}),
	}
	p.streams[symbol] = ss
	go ss.run(symbol)
}

func (p *PriceSimulator) Subscribe(symbol string) (<-chan domain.Tick, func()) {
	// auto-provision symbol if missing
	p.mu.RLock()
	_, exists := p.streams[symbol]
	p.mu.RUnlock()
	if !exists {
		p.ensureSymbol(symbol, seedPrice(symbol))
	}

	ch := make(chan domain.Tick, 8)
	p.mu.Lock()
	ss := p.streams[symbol]
	ss.subs[ch] = struct{}{}
	p.mu.Unlock()

	unsub := func() {
		p.mu.Lock()
		if _, ok := ss.subs[ch]; ok {
			delete(ss.subs, ch)
			close(ch)
		}
		p.mu.Unlock()
	}
	return ch, unsub
}

func (s *symbolStream) run(symbol string) {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			// random walk within reasonable bounds
			delta := rand.Float64()*20 - 10
			s.price += delta
			if s.price < 0 { s.price = 0 }
			tick := domain.Tick{ Symbol: symbol, Price: s.price, Ts: time.Now().UnixMilli() }
			for ch := range s.subs {
				select { case ch <- tick: default: }
			}
		case <-s.closing:
			return
		}
	}
}

func seedPrice(symbol string) float64 {
	switch symbol {
	case "BTCUSDT":
		return 68000
	case "ETHUSDT":
		return 3500
	case "AAPL":
		return 200
	default:
		return 100
	}
}


