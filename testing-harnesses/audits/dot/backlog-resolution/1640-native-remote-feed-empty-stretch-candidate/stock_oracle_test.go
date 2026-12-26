package main

import "math"

// at says that the reader is at pos. It may be called concurrently, in any order.
func (f *remoteFeed) atStock1640(pos int64) {
	if f == nil || pos < f.mid.Load() {
		return
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	win := f.p.bulk()
	for pos >= f.mid.Load() {
		look := int64(0) // bytes of content, of which a window of stored bytes takes several
		for i := range f.ws {
			look += f.ws[i].hi - f.ws[i].lo
		}
		for !f.done && look < 4*win {
			ws, ends, ok := f.next()
			if !ok {
				f.done = true
				break
			}
			for i := range ws {
				look += ws[i].hi - ws[i].lo
			}
			f.ws, f.ends = append(f.ws, ws...), append(f.ends, ends...)
		}
		n := f.p.start(f.ws, win, true)
		if f.done && n == len(f.ws) {
			f.ws, f.ends = nil, nil
			f.mid.Store(math.MaxInt64)
			return
		}
		if n > 0 {
			f.mid.Store(max(f.mid.Load(), f.ends[(n-1)/2]))
			f.ws, f.ends = f.ws[n:], f.ends[n:]
		}
	}
}
