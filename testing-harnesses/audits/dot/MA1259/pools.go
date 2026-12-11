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
	free      [4]sync.Pool
	mu        sync.Mutex
	exact     [4][]*[]byte
	idle, cap int
}
type lease struct {
	b    *[]byte
	slot int
}

var classes = [4]int{128 << 10, 512 << 10, 2 << 20, full}

func (c *cache) get(n int, clipped bool) lease {
	slot := 3
	if clipped {
		for i, sz := range classes {
			if n <= sz {
				slot = i
				break
			}
		}
	}
	var b *[]byte
	if c.cap == 0 {
		b, _ = c.free[slot].Get().(*[]byte)
	} else {
		c.mu.Lock()
		q := c.exact[slot]
		if l := len(q); l > 0 {
			b = q[l-1]
			q[l-1] = nil
			c.exact[slot] = q[:l-1]
			c.idle -= classes[slot]
		}
		c.mu.Unlock()
	}
	if b == nil {
		x := make([]byte, classes[slot])
		b = &x
	}
	if cap(*b) != classes[slot] || cap(*b) < n {
		panic("wrong slab")
	}
	(*b)[n-1] = 1
	return lease{b, slot}
}
func (c *cache) release(l lease) {
	if c.cap == 0 {
		c.free[l.slot].Put(l.b)
		return
	}
	c.mu.Lock()
	if size := classes[l.slot]; c.idle+size <= c.cap {
		c.exact[l.slot] = append(c.exact[l.slot], l.b)
		c.idle += size
	}
	c.mu.Unlock()
}
func (c *cache) burst(shape, phase, workers int, clipped bool) int64 {
	var b [slots]lease
	n := []int{80 << 10, 380 << 10, 1300 << 10, full}
	var wg sync.WaitGroup
	for w := range workers {
		wg.Go(func() {
			for i := w; i < len(b); i += workers {
				size := n[phase%4]
				if shape == 1 {
					size = n[(phase+i)%4]
				}
				if shape == 2 {
					size = n[i%3]
				}
				b[i] = c.get(size, clipped)
			}
		})
	}
	wg.Wait()
	z := int64(0)
	for _, v := range b {
		z += int64(cap(*v.b))
	}
	if z > slots*full {
		panic("active charge mismatch")
	}
	for w := range workers {
		wg.Go(func() {
			for i := w; i < len(b); i += workers {
				c.release(b[i])
				b[i].b = nil
			}
		})
	}
	wg.Wait()
	if c.cap > 0 && c.idle > c.cap {
		panic("idle cap crossed")
	}
	return z
}
func snap() runtime.MemStats { var m runtime.MemStats; runtime.ReadMemStats(&m); return m }
func main() {
	old := debug.SetGCPercent(-1)
	defer debug.SetGCPercent(old)
	for _, workers := range []int{2, 8} {
		runtime.GOMAXPROCS(workers)
		for shape := range 3 {
			for pair := range 5 {
				for arm := range 4 {
					mode := (pair + arm) % 4
					runtime.GC()
					runtime.GC()
					c := &cache{}
					if mode == 2 {
						c.cap = 24 << 20
					}
					if mode == 3 {
						c.cap = 48 << 20
					}
					before := snap()
					high := int64(0)
					for phase := range 8 {
						high = max(high, c.burst(shape, phase, workers, mode != 0))
					}
					idle := snap()
					tracked := c.idle
					runtime.GC()
					first := snap()
					runtime.KeepAlive(c)
					runtime.GC()
					second := snap()
					runtime.KeepAlive(c)
					fmt.Printf("workers=%d shape=%d pair=%d mode=%d leased=%d alloc=%d beforegc=%d firstgc=%d secondgc=%d tracked_idle=%d\n",
						workers, shape, pair, mode, high, idle.TotalAlloc-before.TotalAlloc, int64(idle.HeapAlloc)-int64(before.HeapAlloc), int64(first.HeapAlloc)-int64(before.HeapAlloc), int64(second.HeapAlloc)-int64(before.HeapAlloc), tracked)
				}
			}
		}
	}
}
