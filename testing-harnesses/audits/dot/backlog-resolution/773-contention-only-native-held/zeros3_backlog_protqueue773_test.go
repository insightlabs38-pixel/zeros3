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
	"syscall"
	"testing"
	"time"
)

func TestBacklogNativeProtQueue773(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_773_ROOT")
	for _, fam := range []string{"A", "B"} {
		if os.Getenv("ZEROS3_773_RACE_SMALL") != "" && fam != "A" {
			continue
		}
		for _, compressed := range []bool{false, true} {
			if os.Getenv("ZEROS3_773_RACE_SMALL") != "" && !compressed {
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
									if os.Getenv("ZEROS3_773_PAIR") != "" && clients != 1 && clients != 32 {
										continue
									}
									if os.Getenv("ZEROS3_773_RACE_SMALL") != "" && clients != 4 && clients != 16 {
										continue
									}
									reps := 3
									if os.Getenv("ZEROS3_773_PAIR") != "" {
										reps = 7
									}
									for rep := 0; rep < reps; rep++ {
										for arm := 0; arm < 2; arm++ {
											mode := (rep + arm) % 2
											src := fresh()
											readStart := src.r.read
											runtime.GC()
											var a, b runtime.MemStats
											runtime.ReadMemStats(&a)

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
															out[j], errs[j] = src.recordScalar(ids[j])
														} else {
															out[j], errs[j] = src.record(ids[j])
														}
														lat[j] = time.Since(at)
													}
												}(c)
											}
											cpuStart := cpu773()
											at := time.Now()
											close(start)
											wg.Wait()
											if mode == 1 {
												waitNativeQueue773(t, src)
											}
											wall := time.Since(at)
											cpu := cpu773() - cpuStart
											runtime.ReadMemStats(&b)
											for j, h := range ids {
												if errs[j] != nil || !bytes.Equal(out[j], all[h]) || sha256.Sum256(out[j]) != h {
													t.Fatal("native queued record", j, errs[j])
												}
											}
											sorted := append([]time.Duration(nil), lat...)
											sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })
											t.Logf("native773 family=%s compressed=%v slice=%d loss=%d profile=%s clients=%d mode=%d rep=%d read=%d alloc=%d wall=%s cpu=%s p95=%s codecs=%v", fam, compressed, sl, loss, profile, clients, mode, rep, src.r.read-readStart, b.TotalAlloc-a.TotalAlloc, wall, cpu, sorted[(len(sorted)-1)*95/100], codecs)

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

func waitNativeQueue773(t *testing.T, src *healSource) {
	t.Helper()
	until := time.Now().Add(10 * time.Second)
	for {
		src.queueMu.Lock()
		idle := !src.recording && !src.queueActive.Load() && src.queuedBytes == 0 && len(src.queued) == 0
		src.queueMu.Unlock()
		if idle {
			return
		}
		if time.Now().After(until) {
			t.Fatal("native queue did not drain")
		}
		time.Sleep(time.Millisecond)
	}
}

func TestBacklogNativeProtLifecycle773(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_773_ROOT")
	dir := t.TempDir()
	store := filepath.Join(dir, "store")
	s, e := OpenStore(store)
	if e != nil {
		t.Fatal(e)
	}
	s.Close()
	var domains []string
	for j := 0; j < 10; j++ {
		p := filepath.Join(dir, fmt.Sprintf("domain%d", j))
		if e = os.MkdirAll(p, 0755); e != nil {
			t.Fatal(e)
		}
		domains = append(domains, p)
	}
	lock, e := acquireStoreLock(store, true)
	if e != nil {
		t.Fatal(e)
	}
	e = protectInit(store, protInitOptions{K: 8, M: 2, Domains: domains, SharedDevice: true})
	lock.release()
	if e != nil {
		t.Fatal(e)
	}
	cfg, e := readProtectConfig(store)
	if e != nil {
		t.Fatal(e)
	}
	places, e := openProtPlaces(store, cfg, true)
	if e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(store)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	raw, e := os.ReadFile(filepath.Join(root, "ext94", "treeA", "bin", "zeros3"))
	if e != nil {
		t.Fatal(e)
	}
	raw = raw[:min(len(raw), 4<<20)]
	b, e := s.newPackBuilder(tierHot, nil, 256)
	if e != nil {
		t.Fatal(e)
	}
	originals := map[[32]byte][]byte{}
	var ids [][32]byte
	for off := 0; off < len(raw); {
		n := min(16384, len(raw)-off)
		data := raw[off : off+n]
		off += n
		sum := sha256.Sum256(data)
		if originals[sum] == nil {
			originals[sum] = data
			ids = append(ids, sum)
			b.Add(sum, data)
		}
	}
	file, ent, e := b.Finish()
	if e != nil {
		t.Fatal(e)
	}
	info, e := s.publishPack(tierHot, file, ent)
	if e != nil {
		t.Fatal(e)
	}
	original, e := os.ReadFile(info.path)
	if e != nil {
		t.Fatal(e)
	}
	g := cfg.geom(int64(len(original)))
	if !g.valid() {
		t.Fatal(g)
	}
	var stats protEncodeStats
	touched := map[int]bool{}
	if e = protEncodePack(info.path, info.id, g, false, places, &protSet{id: info.id, k: g.k, m: g.m, slice: g.slice}, nil, &stats, touched); e != nil {
		t.Fatal(e)
	}
	for j := range touched {
		if e = syncDir(places.all[j].dir); e != nil {
			t.Fatal(e)
		}
	}
	sets, e := scanProtSets(places)
	if e != nil || len(sets[info.id]) != 1 {
		t.Fatal(e, sets)
	}
	removed := 0
	// Omit two actual local test column files; all original bytes remain in
	// the scratch fixture. These logical places share a physical device.
	for _, pf := range sets[info.id][0].files {
		if pf.first < 2 {
			from := filepath.Join(places.all[pf.place].dir, pf.name)
			if e = os.Rename(from, filepath.Join(dir, fmt.Sprintf("owned-omitted-%d", removed))); e != nil {
				t.Fatal(e)
			}
			removed++
		}
	}
	if removed != 2 {
		t.Fatal("local omitted columns", removed, g)
	}
	places.close()
	info.path = filepath.Join(dir, "unavailable-local-pack")
	h := &healer{s: s, cfg: cfg, ctx: context.Background()}
	key := healKey{info.tier, info.id}
	const clients = 48
	var old *healSource
	for j := 0; j < clients; j++ {
		src := h.source(info)
		if src == nil {
			t.Fatal("native source open", j)
		}
		if old == nil {
			old = src
		} else if old != src {
			t.Fatal("source identity")
		}
	}
	old.mu.Lock()
	var wg sync.WaitGroup
	errs := make(chan error, clients)
	start := make(chan struct{})
	for j := 0; j < clients; j++ {
		wg.Add(1)
		go func(j int) {
			defer wg.Done()
			defer h.putSource(old)
			<-start
			id := ids[j%len(ids)]
			data, e := old.record(id)
			if e != nil || !bytes.Equal(data, originals[id]) {
				errs <- fmt.Errorf("old source read %v", e)
			}
		}(j)
	}
	close(start)
	until := time.Now().Add(10 * time.Second)
	for {
		old.queueMu.Lock()
		active := old.recording && len(old.queued) >= 4
		old.queueMu.Unlock()
		if active {
			break
		}
		if time.Now().After(until) {
			old.mu.Unlock()
			wg.Wait()
			t.Fatal("controlled concurrent source queue")
		}
		time.Sleep(time.Millisecond)
	}
	h.dropSource(key)
	h.srcMu.Lock()
	dead, refs := old.dead, old.refs
	h.srcMu.Unlock()
	if !dead || refs <= 0 {
		old.mu.Unlock()
		wg.Wait()
		t.Fatal("source retired despite refs", dead, refs)
	}
	if _, e = old.r.files[0].Stat(); e != nil {
		old.mu.Unlock()
		wg.Wait()
		t.Fatal("old held descriptor", e)
	}
	fresh := h.source(info)
	if fresh == nil || fresh == old {
		old.mu.Unlock()
		wg.Wait()
		t.Fatal("fresh source after retire")
	}
	data, e := fresh.record(ids[0])
	if e != nil || !bytes.Equal(data, originals[ids[0]]) {
		h.putSource(fresh)
		old.mu.Unlock()
		wg.Wait()
		t.Fatal("fresh source read", e)
	}
	var missing [32]byte
	missing[0] = 1
	if _, e = fresh.record(missing); !errors.Is(e, fs.ErrNotExist) {
		h.putSource(fresh)
		old.mu.Unlock()
		wg.Wait()
		t.Fatal("native missing record", e)
	}
	h.putSource(fresh)
	old.mu.Unlock()
	wg.Wait()
	close(errs)
	for e := range errs {
		t.Fatal(e)
	}
	waitNativeQueue773(t, old)
	h.srcMu.Lock()
	dead, refs = old.dead, old.refs
	h.srcMu.Unlock()
	if !dead || refs != 0 {
		t.Fatal("retired source ownership", dead, refs)
	}
	if _, e = old.r.files[0].Stat(); !errors.Is(e, os.ErrClosed) {
		t.Fatal("last old ref did not close", e)
	}
	h.dropSource(key)
	waitNativeQueue773(t, fresh)
	if _, e = fresh.r.files[0].Stat(); !errors.Is(e, os.ErrClosed) {
		t.Fatal("fresh ref close", e)
	}
	// The existing repair path still stages the complete exact native original.
	published := false
	_, _, e = h.fromSet(info, nil, func(staged string) error {
		data, e := os.ReadFile(staged)
		if e != nil || !bytes.Equal(data, original) {
			return fmt.Errorf("original repair proof %v", e)
		}
		published = true
		return nil
	})
	if e != nil || !published {
		t.Fatal("native recovery after read dispatch", e, published)
	}
}

func cpu773() time.Duration {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		return 0
	}
	return time.Duration(u.Utime.Sec+u.Stime.Sec)*time.Second + time.Duration(u.Utime.Usec+u.Stime.Usec)*time.Microsecond
}
