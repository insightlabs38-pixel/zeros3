package ordinal

import (
	"fmt"
	"math/bits"
	"math/rand/v2"
	"testing"
)

type closure struct {
	id     int
	claims []uint32
}

var absent closure
var sink int

type cache interface {
	get(uint32) (*closure, bool)
	put(uint32, *closure)
}
type dense []*closure

func (d dense) get(i uint32) (*closure, bool) {
	v := d[i]
	if v == &absent {
		return nil, true
	}
	return v, v != nil
}
func (d dense) put(i uint32, v *closure) {
	if v == nil {
		v = &absent
	}
	d[i] = v
}

type split struct {
	guard        bool
	present      []uint64
	seen         []uint64
	positive     map[uint32]*closure
	n, promoteAt int
	all          dense
}

func (s *split) get(i uint32) (*closure, bool) {
	if s.all != nil {
		return s.all.get(i)
	}
	if s.seen[i/64]&(uint64(1)<<(i%64)) == 0 {
		return nil, false
	}
	if s.guard && (s.present == nil || s.present[i/64]&(uint64(1)<<(i%64)) == 0) {
		return nil, true
	}
	return s.positive[i], true
}
func (s *split) put(i uint32, v *closure) {
	if s.all != nil {
		s.all.put(i, v)
		return
	}
	s.seen[i/64] |= uint64(1) << (i % 64)
	if v == nil {
		delete(s.positive, i)
		if s.present != nil {
			s.present[i/64] &^= uint64(1) << (i % 64)
		}
		return
	}
	if s.positive == nil {
		s.positive = map[uint32]*closure{}
	}
	s.positive[i] = v
	if s.guard {
		if s.present == nil {
			s.present = make([]uint64, len(s.seen))
		}
		s.present[i/64] |= uint64(1) << (i % 64)
	}
	if s.promoteAt > 0 && len(s.positive) >= s.promoteAt {
		s.all = make(dense, s.n)
		for wi, word := range s.seen {
			for word != 0 {
				j := uint32(wi*64 + bits.TrailingZeros64(word))
				s.all[j] = &absent
				word &= word - 1
			}
		}
		for j, c := range s.positive {
			s.all[j] = c
		}
		s.positive = nil
		s.seen = nil
		s.present = nil
	}
}
func build(arm string, n int) cache {
	switch arm {
	case "dense":
		return make(dense, n)
	case "splitguard":
		return &split{seen: make([]uint64, (n+63)/64), n: n, guard: true}
	case "split":
		return &split{seen: make([]uint64, (n+63)/64), n: n}
	case "hybrid":
		return &split{seen: make([]uint64, (n+63)/64), n: n, promoteAt: max(1, n/16)}
	}
	panic(arm)
}
func generated(n, per10000 int, seed uint64) ([]uint32, []*closure) {
	order := make([]uint32, n)
	for i := range order {
		order[i] = uint32(i)
	}
	r := rand.New(rand.NewPCG(seed, 13))
	r.Shuffle(n, func(i, j int) { order[i], order[j] = order[j], order[i] })
	expected := make([]*closure, n)
	for i, j := range order {
		if i < n*per10000/10000 {
			expected[j] = &closure{id: int(j) + 1, claims: []uint32{j, j + 1}}
		}
	}
	return order, expected
}
func TestLR186Exact(t *testing.T) {
	for _, n := range []int{1, 63, 64, 65, 511, 4097} {
		for _, rate := range []int{0, 10, 625, 5000, 10000} {
			order, expected := generated(n, rate, 81)
			for _, arm := range []string{"dense", "split", "splitguard", "hybrid"} {
				c := build(arm, n)
				for k, i := range order {
					if v, seen := c.get(i); seen || v != nil {
						t.Fatalf("%s %d premature", arm, i)
					}
					c.put(i, expected[i])
					// A previously missing or faulted result is still a *seen* ordinal.
					for _, j := range []uint32{i, order[k/2]} {
						if v, seen := c.get(j); !seen || v != expected[j] {
							t.Fatalf("%s %d replay", arm, j)
						}
					}
				}
				for i, want := range expected {
					if v, seen := c.get(uint32(i)); !seen || v != want {
						t.Fatalf("%s %d final", arm, i)
					}
				}
			}
		}
	}
}
func BenchmarkLR186(b *testing.B) {
	for _, n := range []int{4096, 65536, 262144} {
		for _, rate := range []int{0, 10, 100, 625, 1250, 5000, 10000} {
			order, want := generated(n, rate, 113)
			for _, arm := range []string{"dense", "split", "splitguard", "hybrid"} {
				b.Run(fmt.Sprintf("%d/%d/%s", n, rate, arm), func(b *testing.B) {
					b.ReportAllocs()
					for b.Loop() {
						c := build(arm, n)
						total := 0
						for _, j := range order {
							if _, ok := c.get(j); ok {
								b.Fatal("early")
							}
							c.put(j, want[j])
						}
						for _, j := range order {
							v, seen := c.get(j)
							if !seen {
								b.Fatal("missing")
							}
							if v != nil {
								total += v.id
							}
						}
						sink = total
					}
				})
			}
		}
	}
}
