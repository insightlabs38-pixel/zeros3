package main

import (
	"crypto/sha256"
	"fmt"
	"math/rand"
	"testing"
)

const ma4534PressureFixed = false

type refEntry4534 struct {
	kind int
	id   string
	sig  repFileSignature
	cost int64
}

func TestMA4534ReferenceMixedFIFO(t *testing.T) {
	const total = 12000
	ids := map[[32]byte]string{}
	for i := 0; i < 97; i++ {
		k := fmt.Sprintf("r-%02d", i)
		ids[sha256.Sum256([]byte(k))] = k
	}
	for seed := int64(1); seed <= 18; seed++ {
		r := rand.New(rand.NewSource(5000 + seed))
		c := newRepReadCache(int64(16384 + int(seed%4)*8192))
		queue := []refEntry4534{}
		remove := func(kind int, key string) {
			for i, n := range queue {
				if n.kind == kind && n.id == key {
					queue = append(queue[:i], queue[i+1:]...)
					return
				}
			}
		}
		get := func(kind int, key string) (refEntry4534, bool) {
			for _, n := range queue {
				if n.kind == kind && n.id == key {
					return n, true
				}
			}
			return refEntry4534{}, false
		}
		cost := func() int64 {
			var n int64
			for _, x := range queue {
				n += x.cost
			}
			return n
		}
		for k := 0; k < total; k++ {
			typ := r.Intn(70)
			i := r.Intn(97)
			key := fmt.Sprintf("r-%02d", i)
			sum := sha256.Sum256([]byte(key))
			if typ == 0 {
				queue = nil
				c.purge()
			} else if typ <= 10 {
				remove(0, key)
				c.dropRoot(key)
			} else if typ <= 32 {
				s := repFileSignature{ino: uint64(1 + r.Intn(6)), size: 123}
				n := int64(r.Intn(1300))
				if o, ok := get(0, key); 6*n+512 <= c.max/4 && (!ok || o.sig != s) {
					remove(0, key)
					queue = append(queue, refEntry4534{kind: 0, id: key, sig: s, cost: 6*n + 512})
				}
				c.putRoot(&repRoot{ManifestUUID: key}, n, s)
			} else if typ <= 49 {
				n := int64(r.Intn(1900))
				if _, ok := get(1, key); !ok && 4*n+256 <= c.max/4 {
					queue = append(queue, refEntry4534{kind: 1, id: key, cost: 4*n + 256})
				}
				c.putRep(sum, &repObject{}, n)
			} else {
				n := int64(1 + r.Intn(1200))
				if _, ok := get(2, key); !ok && n <= c.max/4 {
					queue = append(queue, refEntry4534{kind: 2, id: key, cost: n})
				}
				c.putDerived(sum, i, n)
			}
			for cost() > c.max && len(queue) > 0 {
				queue = queue[1:]
			}
			nr, nd, np := 0, 0, 0
			for _, n := range queue {
				switch n.kind {
				case 0:
					nr++
					v, ok := c.roots[n.id]
					if !ok || v.sig != n.sig || v.cost != n.cost {
						t.Fatalf("root seed=%d step=%d %q", seed, k, n.id)
					}
				case 1:
					np++
					v, ok := c.reps[sha256.Sum256([]byte(n.id))]
					if !ok || v.cost != n.cost {
						t.Fatalf("rep seed=%d step=%d %q", seed, k, n.id)
					}
				case 2:
					nd++
					v, ok := c.derived[sha256.Sum256([]byte(n.id))]
					if !ok || v.cost != n.cost {
						t.Fatalf("derived seed=%d step=%d %q", seed, k, n.id)
					}
				}
			}
			// Count live ordering using only current cache generations.
			order := []refEntry4534{}
			for _, p := range c.order {
				if p.uuid != "" {
					v, ok := c.roots[p.uuid]
					if ok && v.gen == little4534(p.id) {
						order = append(order, refEntry4534{kind: 0, id: p.uuid, cost: v.cost})
					}
				} else if p.derived {
					order = append(order, refEntry4534{kind: 2, id: ids[p.id], cost: c.derived[p.id].cost})
				} else {
					order = append(order, refEntry4534{kind: 1, id: ids[p.id], cost: c.reps[p.id].cost})
				}
			}
			if nr != len(c.roots) || nd != len(c.derived) || np != len(c.reps) || cost() != c.cost || len(order) != len(queue) || len(c.order)-len(queue) != c.staleRootOrder {
				t.Fatalf("mixed FIFO state seed=%d step=%d want=%d cost=%d got=%d order=%d stale=%d", seed, k, len(queue), cost(), c.cost, len(c.order), c.staleRootOrder)
			}
			for j, v := range queue {
				w := order[j]
				if v.kind != w.kind || v.cost != w.cost || v.id != w.id {
					t.Fatalf("chronology seed=%d step=%d index=%d", seed, k, j)
				}
			}
		}
	}
	t.Log("MA4534 exact_reference_transitions=216000 independent_seeds=18")
}
func little4534(id [32]byte) uint64 {
	return uint64(id[0]) | uint64(id[1])<<8 | uint64(id[2])<<16 | uint64(id[3])<<24 | uint64(id[4])<<32 | uint64(id[5])<<40 | uint64(id[6])<<48 | uint64(id[7])<<56
}

// Retire many root keys behind a large live-only FIFO prefix, then evict
// most of that prefix through a normal derived admission. Per-root cleanup
// alone cannot see the newly high stale/live ratio.
func TestMA4534MixedEvictionBound(t *testing.T) {
	c := newRepReadCache(8 << 20)
	for i := 0; i < 201; i++ {
		k := sha256.Sum256([]byte(fmt.Sprintf("small-result-%d", i)))
		c.putRep(k, &repObject{}, 0)
	}
	for i := 0; i < 200; i++ {
		k := fmt.Sprintf("replaced-root-%d", i)
		c.putRoot(&repRoot{ManifestUUID: k}, 3, repFileSignature{ino: 1})
		c.dropRoot(k)
	}
	for i := 0; i < 4; i++ {
		k := sha256.Sum256([]byte(fmt.Sprintf("large-derived-%d", i)))
		cost := c.max / 4
		if i == 3 {
			cost -= (201 - 190) * 256
		}
		c.putDerived(k, i, cost)
	}
	live := len(c.reps) + len(c.derived) + len(c.roots)
	if live != 15 || c.cost != c.max || len(c.order)-live != c.staleRootOrder {
		t.Fatal("unexpected pressure", live, c.cost, len(c.order), c.staleRootOrder)
	}
	var want = 200
	if ma4534PressureFixed {
		want = 0
	}
	if c.staleRootOrder != want {
		t.Fatal("post-pressure stale entries", c.staleRootOrder, want)
	}
	t.Logf("MA4534 pressure_live=%d pressure_stale=%d charged=%d", live, c.staleRootOrder, c.cost)
}
