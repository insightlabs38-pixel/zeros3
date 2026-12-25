package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

func cpu651() time.Duration {
	var u syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &u)
	return time.Duration(u.Utime.Nano() + u.Stime.Nano())
}

func TestBacklogParquetSamePageFlight651(t *testing.T) {
	for _, name := range []string{"large-brotli", "mixed", "large-lz4"} {
		t.Run(name, func(t *testing.T) {
			original, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_651_PQ"), name+".parquet"))
			if e != nil {
				t.Fatal(e)
			}
			lim := repStructuredParquetLimits()
			lim.Hard = true
			comps := map[repPQID][]byte{}
			recipe, _, st, e := repPQEncode(bytes.NewReader(original), int64(len(original)), repPQOptions{Limits: lim, Target: 64 << 10}, func(_ string, id repPQID, b []byte) error {
				if old, ok := comps[id]; ok && !bytes.Equal(old, b) {
					return fmt.Errorf("component conflict")
				}
				comps[id] = bytes.Clone(b)
				return nil
			})
			if e != nil {
				t.Fatal(e)
			}
			get0 := func(id repPQID) ([]byte, error) {
				b, ok := comps[id]
				if !ok || sha256.Sum256(b) != [32]byte(id) {
					return nil, fmt.Errorf("exact component identity")
				}
				return b, nil
			}
			var full bytes.Buffer
			if e = repPQDecode(&full, recipe, get0, lim); e != nil || !bytes.Equal(full.Bytes(), original) {
				t.Fatal("native complete original Parquet", e)
			}
			rec, e := repPQParseRecipe(recipe, lim)
			if e != nil {
				t.Fatal(e)
			}
			var pages, bro, other []int
			for si, s := range rec.Segs {
				if (s.Kind == repPQSegData || s.Kind == repPQSegDict) && s.Comp >= repPQcompHard && s.Total >= 1024 {
					if s.Comp >= repPQCompBrotli5 && s.Comp <= repPQCompBrotli9 {
						bro = append(bro, si)
					} else {
						other = append(other, si)
					}
				}
			}
			if name == "large-brotli" {
				pages = bro
			} else if name == "mixed" {
				for i := 0; i < max(len(bro), len(other)); i++ {
					if i < len(bro) {
						pages = append(pages, bro[i])
					}
					if i < len(other) {
						pages = append(pages, other[i])
					}
				}
			} else {
				pages = other
			}
			if len(pages) < 8 {
				t.Fatalf("actual hard pages %d", len(pages))
			}
			t.Logf("native_source file=%s sha=%x native_logical_pages=%d eligible_hard_pages=%d", name, sha256.Sum256(original), st.LogicalPages, len(pages))
			for _, workers := range []string{"1", "4"} {
				t.Run("workers="+workers, func(t *testing.T) {
					t.Setenv("ZEROS3_PQ_WORKERS", workers)
					for _, p := range []struct {
						name           string
						clients, pages int
						full           bool
					}{{"same8", 8, 1, false}, {"same16", 16, 1, false}, {"two16", 16, 2, false}, {"distinct8", 8, 8, false}, {"full8", 8, 1, true}} {
						t.Run(p.name, func(t *testing.T) {
							for round := 0; round < 3; round++ {
								for j := 0; j < 2; j++ {
									arm := (round + j) % 2
									cache := newRepReadCache(96 << 20)
									memo := &repPQpageMemo{cache: cache, id: sha256.Sum256(recipe)}

									var gets, fetchBytes atomic.Int64
									getter := func(id repPQID) ([]byte, error) {
										b, e := get0(id)
										gets.Add(1)
										fetchBytes.Add(int64(len(b)))
										return b, e
									}
									var wg, ready sync.WaitGroup
									errs := make([]error, p.clients)
									start := make(chan struct{})
									for i := range errs {
										wg.Add(1)
										ready.Add(1)
										go func(i int) {
											defer wg.Done()
											si := pages[i%p.pages]
											seg := rec.Segs[si]
											n := min(int64(512), seg.Total/2)
											off := seg.Off + int64(i*173)%(seg.Total-n)
											if p.full {
												off = seg.Off
												n = seg.Total
											}
											work := func() error {
												var out bytes.Buffer
												var e error
												if arm == 0 {
													_, e = repPQdecodeRangeMemoStock651(&out, rec, getter, off, n, lim, memo)
												} else {
													_, e = repPQdecodeRangeMemo(&out, rec, getter, off, n, lim, memo)
												}
												if e != nil {
													return e
												}
												if !bytes.Equal(out.Bytes(), original[off:off+n]) {
													return fmt.Errorf("exact original range %d/%d", off, n)
												}
												return nil
											}
											ready.Done()
											<-start
											errs[i] = work()
										}(i)
									}
									ready.Wait()
									runtime.GC()
									var a, b runtime.MemStats
									runtime.ReadMemStats(&a)
									cpu, begin := cpu651(), time.Now()
									close(start)
									wg.Wait()
									used, wall := cpu651()-cpu, time.Since(begin)
									runtime.ReadMemStats(&b)
									for _, e := range errs {
										if e != nil {
											t.Fatal(e)
										}
									}
									cache.mu.Lock()
									cost := cache.cost
									if len(cache.pqFlights) != 0 {
										cache.mu.Unlock()
										t.Fatal("active native page flights after all readers returned")
									}
									cache.mu.Unlock()
									t.Logf("same_page_reference file=%s workers=%s profile=%s arm=%d round=%d queries=%d getter_calls=%d fetched_bytes=%d cache_cost=%d cpu=%s wall=%s allocation=%d", name, workers, p.name, arm, round, p.clients, gets.Load(), fetchBytes.Load(), cost, used, wall, b.TotalAlloc-a.TotalAlloc)
								}
							}
						})
					}
				})
			}
		})
	}
}
func TestBacklogPQFlightLifecycle651(t *testing.T) {
	c := newRepReadCache(1 << 20)
	m := &repPQpageMemo{cache: c, id: sha256.Sum256([]byte("owned healthy local page"))}
	total := int64(4096)
	data := bytes.Repeat([]byte{37}, int(total))
	b, f := m.pageFlight(1, total)
	if b != nil || f == nil {
		t.Fatal("first optional leader")
	}
	got := make(chan []byte, 1)
	go func() {
		b, other := m.pageFlight(1, total)
		if other != nil {
			m.finishFlight(other)
			got <- nil
			return
		}
		got <- b
	}()
	time.Sleep(5 * time.Millisecond)
	m.put(1, data)
	m.finishFlight(f)
	if b = <-got; !bytes.Equal(b, data) {
		t.Fatal("successful ordinary cache hit after leader")
	}
	_, f = m.pageFlight(2, total)
	if f == nil {
		t.Fatal("independent second leader")
	}
	begin := time.Now()
	b, other := m.pageFlight(2, total)
	if b != nil || other != nil || time.Since(begin) < repPQFlightWait {
		t.Fatal("bounded optional wait fallback")
	}
	m.finishFlight(f)
	// A leader with no cached result ends cleanly; the next normal caller may lead.
	_, f = m.pageFlight(2, total)
	if f == nil {
		t.Fatal("new independent request after no admission")
	}
	m.finishFlight(f)
	_, old := m.pageFlight(3, total)
	if old == nil {
		t.Fatal("old leader")
	}
	c.purge()
	_, fresh := m.pageFlight(3, total)
	if fresh == nil || old == fresh {
		t.Fatal("cache purge detaches optional flight")
	}
	m.finishFlight(old)
	c.mu.Lock()
	same := c.pqFlights[fresh.id] == fresh
	c.mu.Unlock()
	if !same {
		t.Fatal("old flight altered new epoch")
	}
	m.finishFlight(fresh)
	var fs []*repPQFlight
	for i := 0; i < repPQFlightLimit; i++ {
		_, f := m.pageFlight(100+i, total)
		if f == nil {
			t.Fatal("bounded reference admission", i)
		}
		fs = append(fs, f)
	}
	b, f = m.pageFlight(1000, total)
	if b != nil || f != nil {
		t.Fatal("overflow must use independent replay")
	}
	for _, f := range fs {
		m.finishFlight(f)
	}
	b, f = m.pageFlight(1001, 1<<20)
	if b != nil || f != nil {
		t.Fatal("non-admissible cache page must not coordinate")
	}
	c.mu.Lock()
	n := len(c.pqFlights)
	c.mu.Unlock()
	if n != 0 {
		t.Fatal("optional registration leaked", n)
	}
}

// Actual native Store component-backed representation and production range entry point.
func TestBacklogNativePQFlight651(t *testing.T) {
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_651_PQ"), "large-brotli.parquet"))
	if e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	done := s.beginOp()
	ing, e := s.ingestStream(bytes.NewReader(raw), true, ingestOptions{size: int64(len(raw)), overlapFlush: true})
	if e == nil {
		_, e = s.commitIngested("b", "actual-brotli.parquet", ing, "application/octet-stream", nil, putCondition{})
	}
	done()
	if e != nil {
		t.Fatal(e)
	}
	s.rep.hardCodecs.Store(true)
	b := s.newRepBuilder(int64(len(raw)), nil, nil)
	defer b.close()
	rep, e := b.encodeStructured(bytes.NewReader(raw), int64(len(raw)), repKindParquet)
	if e != nil {
		t.Fatal("actual native hard-codec representation", e)
	}
	id, e := b.finishRep(rep)
	if e != nil {
		t.Fatal(e)
	}
	if e = b.flush(); e != nil {
		t.Fatal(e)
	}
	if e = b.proof(id, int64(len(raw)), sha256.Sum256(raw)); e != nil {
		t.Fatal("independent native full representation proof", e)
	}
	for _, workers := range []string{"1", "4"} {
		t.Run(workers, func(t *testing.T) {
			t.Setenv("ZEROS3_PQ_WORKERS", workers)
			cache := newRepReadCache(64 << 20)
			env := *b.env
			env.Cache = cache
			call := env.call(id, rep, 1, nil, io.Discard)
			rec, e := repSCparquetParsed(call)
			if e != nil {
				t.Fatal(e)
			}
			page := -1
			for i, v := range rec.Segs {
				if (v.Kind == repPQSegData || v.Kind == repPQSegDict) && v.Comp >= repPQCompBrotli5 && v.Comp <= repPQCompBrotli9 && v.Total >= 1024 {
					page = i
					break
				}
			}
			if page < 0 {
				t.Fatal("no actual ordinary Brotli page in native representation")
			}
			seg := rec.Segs[page]
			var wg, ready sync.WaitGroup
			start := make(chan struct{})
			errs := make([]error, 16)
			for i := range errs {
				wg.Add(1)
				ready.Add(1)
				go func(i int) {
					defer wg.Done()
					src := s.newRepSource(b.descs, nil)
					defer src.close()
					env2 := env
					env2.Src = src
					call := env2.call(id, rep, 1, nil, io.Discard)
					off := seg.Off + int64(i*173)%(seg.Total-512)
					ready.Done()
					<-start
					var out bytes.Buffer
					_, err := repSCParquetRangeTo(call, &out, off, 512)
					if err != nil {
						errs[i] = err
					} else if !bytes.Equal(out.Bytes(), raw[off:off+512]) {
						errs[i] = fmt.Errorf("exact native store range %d", off)
					}
				}(i)
			}
			ready.Wait()
			close(start)
			wg.Wait()
			for _, e := range errs {
				if e != nil {
					t.Fatal(e)
				}
			}
			m := repPQmemoOf(call)
			pageBytes := m.get(page, seg.Total)
			if !bytes.Equal(pageBytes, raw[seg.Off:seg.Off+seg.Total]) {
				t.Fatal("exact existing derived cache page")
			}
			cache.mu.Lock()
			n := len(cache.pqFlights)
			cache.mu.Unlock()
			if n != 0 {
				t.Fatal("native store flight registration leaked", n)
			}
			if e = b.proof(id, int64(len(raw)), sha256.Sum256(raw)); e != nil {
				t.Fatal("independent native proof after concurrent reads", e)
			}
			t.Logf("native_store_page workers=%s requests=16 page=%d bytes=%d representation=%x", workers, page, seg.Total, id)
		})
	}
	vr, e := s.Verify(true)
	if e != nil || !vr.OK() {
		t.Fatal("actual original source deep", e, vr.Issues)
	}
}
