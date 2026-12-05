package main

func lr38BlockBegin() func() (int, int64, int64) {
	lr38Log.Lock()
	lr38Log.ids, lr38Log.rows = map[[32]byte]int{}, make([]lr38Row, 0, 8192)
	lr38Log.Unlock()
	return func() (int, int64, int64) {
		lr38Log.Lock()
		defer lr38Log.Unlock()
		var peak, sum int64
		n := 0
		for _, e := range lr38Log.rows {
			if e.kind == "B" {
				n++
				sum += e.ns
			}
			peak = max(peak, e.used)
		}
		lr38Log.ids = nil
		return n, sum, peak
	}
}
