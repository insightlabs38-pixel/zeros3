package main

import (
	"fmt"
	"math/rand"
	"slices"
	"sync"
	"testing"
)

type array149 struct {
	mu           sync.Mutex
	by           map[remoteReadIndexKey]*remoteReadIndex
	order        []remoteReadIndexKey
	used, budget int64
	tailFast     bool
}

func (c *array149) get(k remoteReadIndexKey) *remoteReadIndex {
	c.mu.Lock()
	defer c.mu.Unlock()
	r := c.by[k]
	if r == nil {
		return nil
	}
	if c.tailFast && len(c.order) != 0 && c.order[len(c.order)-1] == k {
		return r
	}
	if i := slices.Index(c.order, k); i >= 0 {
		c.order = append(slices.Delete(c.order, i, i+1), k)
	}
	return r
}
func (c *array149) add(k remoteReadIndexKey, ri *remoteReadIndex) *remoteReadIndex {
	c.mu.Lock()
	defer c.mu.Unlock()
	if old := c.by[k]; old != nil {
		return old
	}
	c.by[k], c.order, c.used = ri, append(c.order, k), c.used+ri.bytes
	for c.used > c.budget && len(c.order) > 1 {
		v := c.order[0]
		c.order = c.order[1:]
		c.used -= c.by[v].bytes
		delete(c.by, v)
	}
	return ri
}

type node149 struct {
	key          remoteReadIndexKey
	ri           *remoteReadIndex
	older, newer *node149
}
type linked149 struct {
	mu           sync.Mutex
	by           map[remoteReadIndexKey]*node149
	first, last  *node149
	used, budget int64
}

func (c *linked149) detach(n *node149) {
	if n.older == nil {
		c.first = n.newer
	} else {
		n.older.newer = n.newer
	}
	if n.newer == nil {
		c.last = n.older
	} else {
		n.newer.older = n.older
	}
	n.older, n.newer = nil, nil
}
func (c *linked149) recent(n *node149) {
	n.older = c.last
	if c.last == nil {
		c.first = n
	} else {
		c.last.newer = n
	}
	c.last = n
}
func (c *linked149) get(k remoteReadIndexKey) *remoteReadIndex {
	c.mu.Lock()
	defer c.mu.Unlock()
	n := c.by[k]
	if n == nil {
		return nil
	}
	if n != c.last {
		c.detach(n)
		c.recent(n)
	}
	return n.ri
}
func (c *linked149) add(k remoteReadIndexKey, ri *remoteReadIndex) *remoteReadIndex {
	c.mu.Lock()
	defer c.mu.Unlock()
	if n := c.by[k]; n != nil {
		return n.ri
	}
	n := &node149{key: k, ri: ri}
	c.by[k] = n
	c.used += ri.bytes
	c.recent(n)
	for c.used > c.budget && c.first != c.last {
		v := c.first
		c.detach(v)
		delete(c.by, v.key)
		c.used -= v.ri.bytes
	}
	return ri
}
func (c *linked149) order() (ret []remoteReadIndexKey) {
	for n := c.first; n != nil; n = n.newer {
		ret = append(ret, n.key)
	}
	return
}
func keys149(n int) []remoteReadIndexKey {
	a := make([]remoteReadIndexKey, n)
	for i := range a {
		a[i] = remoteReadIndexKey{fmt.Sprintf("scratch/pack-%08d", i>>1), fmt.Sprintf("%064x", i)}
	}
	return a
}
func TestMA149ExactLRU(t *testing.T) {
	for _, budget := range []int64{0, 64, 2048, 65536} {
		a := &array149{by: make(map[remoteReadIndexKey]*remoteReadIndex), budget: budget}
		b := &linked149{by: make(map[remoteReadIndexKey]*node149), budget: budget}
		c := &array149{by: make(map[remoteReadIndexKey]*remoteReadIndex), budget: budget, tailFast: true}
		rr := rand.New(rand.NewSource(149))
		keys := keys149(193)
		for i := 0; i < 25000; i++ {
			id := keys[rr.Intn(len(keys))]
			if rr.Intn(10) < 6 {
				y, x, z := a.get(id), b.get(id), c.get(id)
				if x != y || y != z {
					t.Fatal("hit differs", budget, i)
				}
			} else {
				ri := &remoteReadIndex{bytes: int64(1 + rr.Intn(8192))}
				y, x, z := a.add(id, ri), b.add(id, ri), c.add(id, ri)
				if x != y || y != z {
					t.Fatal("duplicate install differs", budget, i)
				}
			}
			if !slices.Equal(a.order, b.order()) || !slices.Equal(a.order, c.order) || a.used != b.used || a.used != c.used {
				t.Fatal("eviction/recency differs", budget, i)
			}
		}
	}
}
func BenchmarkMA149Cache(b *testing.B) {
	for _, n := range []int{16, 128, 1024, 8192} {
		keys := keys149(n)
		rng := rand.New(rand.NewSource(58790))
		z := rand.NewZipf(rng, 1.08, 1, uint64(n-1))
		for _, kind := range []string{"mru", "uniform", "zipf"} {
			trace := make([]remoteReadIndexKey, 16384)
			for i := range trace {
				j := n - 1
				if kind == "uniform" {
					j = rng.Intn(n)
				} else if kind == "zipf" {
					j = int(z.Uint64())
				}
				trace[i] = keys[j]
			}
			for _, mode := range []string{"stock", "tail", "list"} {
				b.Run(fmt.Sprintf("%d/%s/%s", n, kind, mode), func(b *testing.B) {
					a := &array149{by: make(map[remoteReadIndexKey]*remoteReadIndex), budget: 32 << 20, tailFast: mode == "tail"}
					c := &linked149{by: make(map[remoteReadIndexKey]*node149), budget: 32 << 20}
					get := a.get
					if mode == "list" {
						get = c.get
					}
					for _, k := range keys {
						ri := &remoteReadIndex{bytes: 256}
						if mode == "list" {
							c.add(k, ri)
						} else {
							a.add(k, ri)
						}
					}
					b.ReportAllocs()
					b.ResetTimer()
					for i := 0; i < b.N; i++ {
						if get(trace[i&16383]) == nil {
							b.Fatal("warm index missing")
						}
					}
				})
			}
		}
	}
}
