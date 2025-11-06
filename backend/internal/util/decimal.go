package util

const SCALE int64 = 1_0000_0000 // 1e8

func ToInt(f float64) int64  { return int64(f*float64(SCALE) + 0.5) }
func ToFloat(i int64) float64 { return float64(i) / float64(SCALE) }