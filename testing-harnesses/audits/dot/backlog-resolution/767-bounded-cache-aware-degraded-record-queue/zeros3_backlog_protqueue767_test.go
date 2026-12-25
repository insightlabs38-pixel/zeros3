package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"sync"
	"testing"
	"time"
)

func record759Batch(src *healSource, ids [][32]byte) ([][]byte, error) {
	src.mu.Lock()
	defer src.mu.Unlock()
	qs := make([]range756, len(ids))
	es := make([]packEntry, len(ids))
	for j, h := range ids {
		e, ok := src.entries[h]
		if !ok {
			return nil, fmt.Errorf("record unavailable")
		}
		es[j] = e
		rh := e.recHdr()
		qs[j] = range756{int64(e.off) - rh, int(rh) + int(e.stored)}
	}
	raw, e := grouped756(src.r, qs)
	if e != nil {
		return nil, e
	}
	out := make([][]byte, len(ids))
	for j, ent := range es {
		rh := ent.recHdr()
		b := raw[j]
		if !packRecordHeaderOK(b, ent) {
			return nil, errChunkCorrupt
		}
		out[j], e = decodePackPayloadD(ent.codec, b[rh:], ent.logical, ids[j], nil, src.dict.at(ent.codec, ent.off), false)
		if e != nil {
			return nil, e
		}
	}
	return out, nil
}
func TestBacklogProtQueue767(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_767_ROOT")
	for _, fam := range []string{"A", "B"} {
		if os.Getenv("ZEROS3_767_RACE_SMALL") != "" && fam != "A" {
			continue
		}
		for _, compressed := range []bool{false, true} {
			if os.Getenv("ZEROS3_767_RACE_SMALL") != "" && !compressed {
				continue
			}
			t.Run(fmt.Sprintf("%s/compressed=%v", fam, compressed), func(t *testing.T) {
				raw, e := os.ReadFile(filepath.Join(root, "ext94", "tree"+fam, "bin", "zeros3"))
				if e != nil {
					t.Fatal(e)
				}
				raw = raw[:min(len(raw), 8<<20)]
				s, e := OpenStore(t.TempDir())
				if e != nil {
					t.Fatal(e)
				}
				defer s.Close()
				all := map[[32]byte][]byte{}
				var batch []compactCandidate
				for off := 0; off < len(raw); {
					n := min(len(raw)-off, 8192+int(raw[off])*32)
					b := raw[off : off+n]
					off += n
					h := sha256.Sum256(b)
					if all[h] == nil {
						all[h] = b
						batch = append(batch, compactCandidate{sum: h, size: int64(n)})
					}
				}
				var comp *packCompressor
				tier := tierHot
				if compressed {
					comp = newPackCompressor()
					tier = tierWarm
				}
				p, _, e := s.stagePack(tier, batch, func(h [32]byte) ([]byte, error) {
					if b := all[h]; b != nil {
						return b, nil
					}
					return nil, fmt.Errorf("missing")
				}, func(_ compactCandidate, e error) error { return e }, comp)
				if e != nil {
					t.Fatal(e)
				}
				defer os.Remove(p)
				info, entries, e := verifyPackFile(p)
				if e != nil {
					t.Fatal(e)
				}
				original, e := os.ReadFile(p)
				if e != nil {
					t.Fatal(e)
				}
				var data []packEntry
				codecs := map[byte]int{}
				for _, ent := range entries {
					if all[ent.sha] != nil {
						data = append(data, ent)
						codecs[ent.codec]++
					}
				}
				if len(data) != len(batch) {
					t.Fatal("full native data inventory", len(data), len(batch))
				}
				sort.Slice(data, func(i, j int) bool { return data[i].off < data[j].off })
				for _, sl := range []int64{16384} {
					t.Run(fmt.Sprintf("slice=%d", sl), func(t *testing.T) {
						g := protGeom{k: 8, m: 2, slice: sl, size: int64(len(original))}
						if !g.valid() {
							t.Fatal("geometry")
						}
						f, e := os.CreateTemp(s.root, "record-columns-")
						if e != nil {
							t.Fatal(e)
						}
						defer os.Remove(f.Name())
						defer f.Close()
						offsets := make([]int64, g.k+g.m)
						for j := 1; j < len(offsets); j++ {
							offsets[j] = offsets[j-1] + g.colBytes(j-1)
						}
						var st protEncodeStats
						proof, e := protEncode(bytes.NewReader(original), info.id, g, &st, func(j int, off int64, b []byte) error { _, e := f.WriteAt(b, offsets[j]+off); return e }, func(j int, off int64, b []byte) error { _, e := f.WriteAt(b, offsets[g.k+j]+off); return e })
						if e != nil {
							t.Fatal(e)
						}
						if e = f.Sync(); e != nil {
							t.Fatal(e)
						}
						for _, loss := range []int{1, 2} {
							fresh := func() *healSource {
								r := &protReader{g: g, id: info.id, src: make([][]protSource, g.k+g.m), sums: proof, cache: map[[2]int][]byte{}}
								for j := range r.src {
									if j >= loss {
										r.src[j] = []protSource{{f, offsets[j]}}
									}
								}
								es, id, e := readPackLayout(r, g.size)
								if e != nil || hex.EncodeToString(id[:]) != info.id {
									t.Fatal("exact protected layout", e)
								}
								m := map[[32]byte]packEntry{}
								for _, ent := range es {
									m[ent.sha] = ent
								}
								return &healSource{r: r, entries: m, dict: fileDictFunc(r, es)}
							}
							rng := rand.New(rand.NewPCG(759, uint64(sl+int64(loss))))
							var byRow [2]map[int][]packEntry
							for j := range byRow {
								byRow[j] = map[int][]packEntry{}
							}
							for _, ent := range data {
								pos := int64(ent.off) - ent.recHdr()
								col := int(pos / g.colLen())
								if col < 2 {
									row := int((pos % g.colLen()) / sl)
									byRow[col][row] = append(byRow[col][row], ent)
								}
							}
							var paired []int
							for row := range byRow[0] {
								if len(byRow[1][row]) > 0 {
									paired = append(paired, row)
								}
							}
							sort.Ints(paired)
							for _, profile := range []string{"random", "paired-native"} {
								ids := make([][32]byte, 0, 128)
								switch profile {
								case "random":
									for j := 0; j < 128; j++ {
										ids = append(ids, data[rng.IntN(len(data))].sha)
									}
								case "paired-native":
									if len(paired) == 0 {
										t.Fatal("no paired native rows")
									}
									for j := 0; j < 64; j++ {
										row := paired[rng.IntN(len(paired))]
										for c := 0; c < 2; c++ {
											a := byRow[c][row]
											ids = append(ids, a[rng.IntN(len(a))].sha)
										}
									}
									rng.Shuffle(len(ids), func(i, j int) { ids[i], ids[j] = ids[j], ids[i] })
								case "sequential":
									for j := 0; j < min(128, len(data)); j++ {
										ids = append(ids, data[j].sha)
									}
								}
								for _, clients := range []int{1, 4, 16, 32} {
									if os.Getenv("ZEROS3_767_RACE_SMALL") != "" && clients != 4 && clients != 16 {
										continue
									}
									for rep := 0; rep < 3; rep++ {
										for arm := 0; arm < 2; arm++ {
											mode := (rep + arm) % 2
											src := fresh()
											readStart := src.r.read
											runtime.GC()
											var a, b runtime.MemStats
											runtime.ReadMemStats(&a)
											q := &batcher762{src: src}
											out := make([][]byte, len(ids))
											errs := make([]error, len(ids))
											lat := make([]time.Duration, len(ids))
											start := make(chan struct{})
											var wg sync.WaitGroup
											for c := 0; c < clients; c++ {
												wg.Add(1)
												go func(c int) {
													defer wg.Done()
													<-start
													for j := c; j < len(ids); j += clients {
														at := time.Now()
														if mode == 0 {
															out[j], errs[j] = src.record(ids[j])
														} else {
															out[j], errs[j] = q.read(context.Background(), ids[j])
														}
														lat[j] = time.Since(at)
													}
												}(c)
											}
											at := time.Now()
											close(start)
											wg.Wait()
											q.wg.Wait()
											q.mu.Lock()
											if q.active || q.pending != 0 || len(q.queue) != 0 {
												t.Fatal("queue did not drain")
											}
											q.mu.Unlock()
											wall := time.Since(at)
											runtime.ReadMemStats(&b)
											for j, h := range ids {
												if errs[j] != nil || !bytes.Equal(out[j], all[h]) || sha256.Sum256(out[j]) != h {
													t.Fatal("native queued record", j, errs[j])
												}
											}
											sorted := append([]time.Duration(nil), lat...)
											sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })
											t.Logf("queue767 family=%s compressed=%v slice=%d loss=%d profile=%s clients=%d mode=%d rep=%d read=%d alloc=%d wall=%s p95=%s batches=%d grouped=%d largest=%d direct=%d fallback=%d codecs=%v", fam, compressed, sl, loss, profile, clients, mode, rep, src.r.read-readStart, b.TotalAlloc-a.TotalAlloc, wall, sorted[(len(sorted)-1)*95/100], q.batches, q.grouped, q.largest, q.direct.Load(), q.fallback.Load(), codecs)
											if mode == 1 && rep == 0 && clients == 4 {
												ctx, cancel := context.WithCancel(context.Background())
												cancel()
												if _, e := q.read(ctx, ids[0]); !errors.Is(e, context.Canceled) {
													t.Fatal("cancel", e)
												}
												// Interleave a nonexistent local record with valid requests; failed batch
												// falls back without losing unrelated validated results.
												var miss [32]byte
												miss[0] = 1
												var x, y []byte
												var ex, ey error
												var pair sync.WaitGroup
												pair.Add(2)
												go func() { defer pair.Done(); x, ex = q.read(context.Background(), ids[0]) }()
												go func() { defer pair.Done(); y, ey = q.read(context.Background(), miss) }()
												pair.Wait()
												q.wg.Wait()
												if ex != nil || !bytes.Equal(x, all[ids[0]]) || !errors.Is(ey, fs.ErrNotExist) || y != nil {
													t.Fatal("per-record fallback", ex, ey)
												}
												if fam == "A" && compressed && loss == 2 && profile == "paired-native" {
													boundedLifecycle767(t, src, ids[0], all[ids[0]])
												}

											}
										}
									}
								}
							}
						}
					})
				}
			})
		}
	}
}

func boundedLifecycle767(t *testing.T, src *healSource, id [32]byte, want []byte) {
	t.Helper()
	q := &batcher762{src: src}
	// Deterministic controlled contention, entirely local owned fixture.
	src.mu.Lock()
	lead := make(chan result762, 1)
	go func() { b, e := q.read(context.Background(), id); lead <- result762{b, e} }()
	wait := func(pred func() bool) {
		until := time.Now().Add(10 * time.Second)
		for {
			q.mu.Lock()
			ok := pred()
			q.mu.Unlock()
			if ok {
				return
			}
			if time.Now().After(until) {
				src.mu.Unlock()
				t.Fatal("local queue synchronization timeout")
			}
			time.Sleep(time.Millisecond)
		}
	}
	wait(func() bool { return q.active })
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	canceled := make(chan result762, 1)
	go func() { b, e := q.read(ctx, id); canceled <- result762{b, e} }()
	wait(func() bool { return len(q.queue) == 1 })
	cancel()
	select {
	case <-canceled:
		src.mu.Unlock()
		t.Fatal("admitted context returned before lifetime was released")
	default:
	}
	var wg sync.WaitGroup
	out := make([]result762, 40)
	for j := range out {
		wg.Add(1)
		go func(j int) { defer wg.Done(); b, e := q.read(context.Background(), id); out[j] = result762{b, e} }(j)
	}
	wait(func() bool { return len(q.queue) == queue767Count && q.fallback.Load() > 0 })
	src.mu.Unlock()
	l := <-lead
	z := <-canceled
	wg.Wait()
	q.wg.Wait()
	if l.e != nil || !bytes.Equal(l.b, want) || !errors.Is(z.e, context.Canceled) || z.b != nil {
		t.Fatal("bounded lead/cancel", l.e, z.e)
	}
	for j, x := range out {
		if x.e != nil || !bytes.Equal(x.b, want) {
			t.Fatal("bounded fallback", j, x.e)
		}
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.active || q.pending != 0 || len(q.queue) != 0 || q.fallback.Load() == 0 {
		t.Fatal("bounded queue lifecycle")
	}
}
