package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand"
	"os"
	"reflect"
	"sync/atomic"
	"testing"
)

type ma847Local struct {
	key  string
	b    []byte
	root *repRoot
	tail int64
}
type ma847Ret struct {
	g     *ma846Plan
	bytes int64
}
type ma847Ask struct {
	item int
	at   int64
}

func ma847Weight(p *ma846Plan) int64 {
	return int64(cap(p.raw) + 4*(cap(p.starts)+cap(p.metas)+cap(p.rows)) + int(reflect.TypeOf(*p).Size()))
}
func TestMA847GitWorkingSetCachePricing(t *testing.T) {
	l := newAuthLab(t)
	items := []ma847Local{}
	for _, family := range []string{"git", "libarchive"} {
		for _, hash := range []string{"", "-h256"} {
			for _, form := range []string{"-ofs", "-ref"} {
				name := family + hash + form
				b, e := os.ReadFile("testing-harnesses/z3/gitz3/testdata/" + name + ".pack")
				mustOK(t, e)
				l.put(name, b)
				root, _, e := l.s.repConstructAt(l.man(name), nil, nil, 0, true)
				mustOK(t, e)
				d := sha256.Sum256(b)
				mustOK(t, l.s.authPublish(&authRecord{SHA: d, Size: int64(len(b)), Gen: 1, Form: authFormRep, Root: root, Sketch: make([]uint64, 16)}))
				tail := 20
				if hash != "" {
					tail = 32
				}
				items = append(items, ma847Local{name, b, root, int64(len(b) - tail)})
			}
		}
	}
	var mode atomic.Bool
	var logical, stored, reads atomic.Int64
	prior := repSourceObserver
	repSourceObserver = func(v repReadStats, _ repCodecTrace) {
		if mode.Load() {
			logical.Add(v.LogicalBytes)
			stored.Add(v.StoredBytes)
			reads.Add(v.Chunks)
		}
	}
	// Register after newAuthLab's cleanup; finish active sources before reset.
	defer func() { repSourceObserver = prior }()
	for _, shape := range []string{"uniform", "hot", "rotating"} {
		trace := make([]ma847Ask, 192)
		r := rand.New(rand.NewSource(445866))
		for i := range trace {
			who := r.Intn(len(items))
			if r.Intn(100) < 82 {
				if shape == "hot" {
					who = 0
				}
				if shape == "rotating" {
					who = (i / 24) % len(items)
				}
			}
			start := r.Int63n(items[who].tail - 4096 + 1)
			trace[i] = ma847Ask{who, start}
		}
		for _, capB := range []int64{128 << 10, 512 << 10, 2 << 20} {
			for _, arm := range []string{"whole", "compact"} {
				t.Run(fmt.Sprintf("%s/%d/%s", shape, capB, arm), func(t *testing.T) {
					budget := capB
					if arm == "compact" {
						budget = 0
					}
					l.s.SetAuthorityCache(budget)
					stash := map[int]ma847Ret{}
					var order []int
					var retained, peak int64
					var hits, misses int64
					hits0, misses0 := l.s.auth.cacheHits.Load(), l.s.auth.cacheMisses.Load()
					logical.Store(0)
					stored.Store(0)
					reads.Store(0)
					mode.Store(true)
					for _, q := range trace {
						v := items[q.item]
						var got []byte
						if arm == "whole" {
							got = l.read(v.key, byteRange{q.at, q.at + 4095})
							l.s.auth.cacheMu.Lock()
							peak = max(peak, l.s.auth.cacheBytes)
							l.s.auth.cacheMu.Unlock()
						} else {
							src := l.s.newRepSource(v.root.Descs, nil)
							c, e := (&repEnv{Src: src, Limits: repProdLimits}).open(v.root.Rep)
							mustOK(t, e)
							if c.Rep.Kind != repKindGit {
								t.Fatal("not native Git")
							}
							entry, ok := stash[q.item]
							if ok {
								hits++
							} else {
								misses++
								g, e := ma846Compile(c)
								mustOK(t, e)
								entry = ma847Ret{g, ma847Weight(g)}
								if entry.bytes <= capB/2 {
									for retained+entry.bytes > capB {
										v := order[0]
										order = order[1:]
										retained -= stash[v].bytes
										delete(stash, v)
									}
									order = append(order, q.item)
									stash[q.item] = entry
									retained += entry.bytes
									peak = max(peak, retained)
								}
							}
							got, e = entry.g.sample(c, q.at, 4096)
							mustOK(t, e)
							src.close()
						}
						if !bytes.Equal(got, v.b[q.at:q.at+4096]) {
							t.Fatalf("bytes changed for %s", v.key)
						}
					}
					mode.Store(false)
					if arm == "whole" {
						hits = l.s.auth.cacheHits.Load() - hits0
						misses = l.s.auth.cacheMisses.Load() - misses0
					}
					if hits+misses != int64(len(trace)) || peak > capB {
						t.Fatal("the configured cache/model was not exercised")
					}
					t.Logf("MA847 %s budget=%d arm=%s count=%d hits=%d misses=%d retained_peak=%d logical=%d stored=%d chunks=%d", shape, capB, arm, len(trace), hits, misses, peak, logical.Load(), stored.Load(), reads.Load())
				})
			}
		}
	}
}
