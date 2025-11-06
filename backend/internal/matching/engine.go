package matching

import "time"

func min(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}

func Match(b *Book, in *Order) (fills []Trade, resting *Order) {
	now := time.Now().UnixNano()
	in.Ts = now

	switch in.Side {
	case Buy:
		for in.RemainI > 0 {
			bestAsk := b.GetBestAsk()
			if bestAsk == nil {
				break
			}
			// limit: giá mua phải >= bestAsk.PriceI
			if in.Type == Limit && in.PriceI < bestAsk.PriceI {
				break
			}

			// khớp FIFO ở bestAsk
			for in.RemainI > 0 && len(bestAsk.Q) > 0 {
				top := bestAsk.Q[0]
				q := min(in.RemainI, top.RemainI)
				fills = append(fills, Trade{
					PriceI:      bestAsk.PriceI,
					QtyI:        q,
					BuyOrderID:  in.ID,
					SellOrderID: top.ID,
					Ts:          now,
				})
				in.RemainI -= q
				top.RemainI -= q
				if top.RemainI == 0 {
					bestAsk.Q = bestAsk.Q[1:]
				}
			}
			// nếu level hết FIFO → xoá level
			if len(bestAsk.Q) == 0 {
				b.RemoveAskLevel(bestAsk.PriceI)
			}
		}
		if in.RemainI > 0 && in.Type == Limit {
			// treo vào sổ bid ở level in.PriceI
			resting = in
			b.AddBid(in)
		}
	case Sell:
		for in.RemainI > 0 {
			bestBid := b.GetBestBid()
			if bestBid == nil {
				break
			}
			// limit: giá bán phải <= bestBid.PriceI
			if in.Type == Limit && in.PriceI > bestBid.PriceI {
				break
			}

			// khớp FIFO ở bestBid
			for in.RemainI > 0 && len(bestBid.Q) > 0 {
				top := bestBid.Q[0]
				q := min(in.RemainI, top.RemainI)
				fills = append(fills, Trade{
					PriceI:      bestBid.PriceI,
					QtyI:        q,
					BuyOrderID:  top.ID,
					SellOrderID: in.ID,
					Ts:          now,
				})
				in.RemainI -= q
				top.RemainI -= q
				if top.RemainI == 0 {
					bestBid.Q = bestBid.Q[1:]
				}
			}
			// nếu level hết FIFO → xoá level
			if len(bestBid.Q) == 0 {
				b.RemoveBidLevel(bestBid.PriceI)
			}
		}
		if in.RemainI > 0 && in.Type == Limit {
			// treo vào sổ ask ở level in.PriceI
			resting = in
			b.AddAsk(in)
		}
	}
	return
}