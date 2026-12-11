package main

import (
	"fmt"
	"runtime"
	"runtime/debug"
	"sync"
)

const full = 4 << 20
const slots = 16

type cache struct {
	full  sync.Pool
	small [3]sync.Pool
}
type lease struct {
	b *[]byte
	p *sync.Pool
}

func (c *cache) get(n int, clipped bool) lease {
	p, size := &c.full, full
	if clipped {
		for i, x := range [...]int{128 << 10, 512 << 10, 2 << 20} {
			if n <= x {
				p, size = &c.small[i], x
				break
			}
		}
	}
	b, _ := p.Get().(*[]byte)
	if b == nil {
		bb := make([]byte, size)
		b = &bb
	}
	if cap(*b) < n {
		panic("class does not fit request")
	}
	(*b)[n-1] = 1
	return lease{b, p}
}
func (c *cache) burst(sizes [slots]int, clipped bool, workers int) int64 {
	var a [slots]lease
	var wg sync.WaitGroup
	for w := range workers {
		wg.Go(func() {
			for i := w; i < len(a); i += workers {
				a[i] = c.get(sizes[i], clipped)
			}
		})
	}
	wg.Wait()
	var leased int64
	for _, e := range a {
		leased += int64(cap(*e.b))
	}
	if leased > slots*full {
		panic("charge itself crossed")
	}
	for w := range workers {
		wg.Go(func() {
			for i := w; i < len(a); i += workers {
				l := &a[i]
				l.p.Put(l.b)
				l.b = nil
				l.p = nil
			}
		})
	}
	wg.Wait()
	return leased
}
func snapshot() uint64        { var m runtime.MemStats; runtime.ReadMemStats(&m); return m.HeapAlloc }
func delta(v, b uint64) int64 { return int64(v) - int64(b) }
func main() {
	beforeGC := debug.SetGCPercent(-1)
	defer debug.SetGCPercent(beforeGC)
	opts := []int{80 << 10, 380 << 10, 1300 << 10, full}
	for _, workers := range []int{1, 2, 8} {
		runtime.GOMAXPROCS(max(2, workers))
		for shape := range 3 {
			for pair := range 5 {
				for j := range 2 {
					mode := (pair + j) % 2
					runtime.GC()
					runtime.GC()
					c := &cache{}
					b := snapshot()
					high := int64(0)
					for phase := range 8 {
						var sizes [slots]int
						for i := range sizes {
							x := opts[phase%4]
							if shape == 1 {
								x = opts[(phase+i)%4]
							}
							if shape == 2 {
								x = opts[i%3]
							}
							sizes[i] = x
						}
						high = max(high, c.burst(sizes, mode != 0, workers))
					}
					idle := snapshot()
					runtime.GC()
					first := snapshot()
					runtime.KeepAlive(c)
					runtime.GC()
					second := snapshot()
					runtime.KeepAlive(c)
					fmt.Printf("workers=%d shape=%d pair=%d mode=%d max_leased=%d heap_before_gc=%d after_one_gc=%d after_two_gc=%d\n", workers, shape, pair, mode, high, delta(idle, b), delta(first, b), delta(second, b))
				}
			}
		}
	}
}
