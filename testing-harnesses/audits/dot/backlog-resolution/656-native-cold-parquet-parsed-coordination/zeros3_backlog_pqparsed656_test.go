package main

import (
	"bytes"
	"crypto/sha256"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

func cpu656() time.Duration {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func TestBacklogParquetParsedFlight656(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	type source struct {
		name string
		raw  []byte
		b    *repBuilder
		rep  *repObject
		id   [32]byte
		gold *repPQRecipe
		cost int64
	}
	var sources []source
	defer func() {
		for _, x := range sources {
			x.b.close()
		}
	}()
	for _, name := range []string{"wide-64-stats", "wide-256-stats", "wide-1024-stats", "wide-1024-nostats"} {
		raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_656_WIDE"), name+".parquet"))
		if e != nil {
			t.Fatal(e)
		}
		done := s.beginOp()
		ing, e := s.ingestStream(bytes.NewReader(raw), true, ingestOptions{size: int64(len(raw)), overlapFlush: true})
		if e == nil {
			_, e = s.commitIngested("b", name, ing, "application/octet-stream", nil, putCondition{})
		}
		done()
		if e != nil {
			t.Fatal(e)
		}
		b := s.newRepBuilder(int64(len(raw)), nil, nil)
		rep, e := b.encodeStructured(bytes.NewReader(raw), int64(len(raw)), repKindParquet)
		if e != nil {
			b.close()
			t.Fatal("actual native structured representation", name, e)
		}
		id, e := b.finishRep(rep)
		if e != nil {
			b.close()
			t.Fatal(e)
		}
		if e = b.flush(); e != nil {
			b.close()
			t.Fatal(e)
		}
		if e = b.proof(id, int64(len(raw)), sha256.Sum256(raw)); e != nil {
			b.close()
			t.Fatal("exact original independent native root proof", e)
		}
		c := b.env.call(id, rep, 1, nil, io.Discard)
		gold, e := repSCparquetParse(c, false, 0, 0)
		if e != nil {
			b.close()
			t.Fatal(e)
		}
		cost := gold.retained(len(rep.Recipe))
		t.Logf("actual_rep name=%s logical=%d recipe=%d parsed_cost=%d segments=%d src_sha=%x rep=%x", name, len(raw), len(rep.Recipe), cost, len(gold.Segs), sha256.Sum256(raw), id)
		sources = append(sources, source{name, raw, b, rep, id, gold, cost})
	}
	profiles := []struct {
		name    string
		items   []int
		clients int
		warm    bool
	}{{"small-same8", []int{0}, 8, false}, {"medium-same16", []int{1}, 16, false}, {"wide-same8", []int{2}, 8, false}, {"wide-same16", []int{2}, 16, false}, {"wide-two16", []int{2, 3}, 16, false}, {"mixed-four16", []int{0, 1, 2, 3}, 16, false}, {"warm-four16", []int{0, 1, 2, 3}, 16, true}}
	for _, pr := range profiles {
		t.Run(pr.name, func(t *testing.T) {
			for round := 0; round < 6; round++ {
				for j := 0; j < 2; j++ {
					arm := (round + j) % 2
					cache := newRepReadCache(96 << 20)
					if pr.warm {
						for _, idx := range pr.items {
							x := sources[idx]
							cache.putDerived(x.id, x.gold, x.cost)
						}
					}

					var builds atomic.Int64
					var wg, ready sync.WaitGroup
					start := make(chan struct{})
					errlist := make([]error, pr.clients)
					parsed := make([]*repPQRecipe, pr.clients)
					for i := range errlist {
						wg.Add(1)
						ready.Add(1)
						go func(i int) {
							defer wg.Done()
							x := sources[pr.items[i%len(pr.items)]]
							src := s.newRepSource(x.b.descs, nil)
							defer src.close()
							env := *x.b.env
							env.Src = src
							env.Cache = cache
							c := env.call(x.id, x.rep, 1, nil, io.Discard)
							work := func() (*repPQRecipe, error) {
								return repDerivedOf(c, func() (*repPQRecipe, int64, error) {
									builds.Add(1)
									v, e := repSCparquetParse(c, false, 0, 0)
									if e != nil {
										return nil, 0, e
									}
									return v, v.retained(len(c.Rep.Recipe)), nil
								})
							}
							ready.Done()
							<-start
							if arm == 0 {
								parsed[i], errlist[i] = work()
							} else {
								parsed[i], errlist[i] = repSCparquetParsed(c)
							}
						}(i)
					}
					ready.Wait()
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					cpu, begin := cpu656(), time.Now()
					close(start)
					wg.Wait()
					used, wall := cpu656()-cpu, time.Since(begin)
					runtime.ReadMemStats(&b)
					for i, e := range errlist {
						if e != nil || !reflect.DeepEqual(parsed[i], sources[pr.items[i%len(pr.items)]].gold) {
							t.Fatal("exact native parsed immutable structure", e)
						}
					}
					// Native selected ranges must remain exact after sharing the parsed structure.
					for _, idx := range pr.items {
						x := sources[idx]
						src := s.newRepSource(x.b.descs, nil)
						env := *x.b.env
						env.Src = src
						env.Cache = cache
						c := env.call(x.id, x.rep, 1, nil, io.Discard)
						for _, off := range []int64{0, int64(len(x.raw)) / 2, int64(len(x.raw)) - 4096} {
							n := min(int64(4096), int64(len(x.raw))-off)
							var out bytes.Buffer
							if _, e := repSCParquetRangeTo(c, &out, off, n); e != nil || !bytes.Equal(out.Bytes(), x.raw[off:off+n]) {
								src.close()
								t.Fatal("native exact range after cached parse", e)
							}
						}
						src.close()
					}
					unique := map[*repPQRecipe]bool{}
					for _, p := range parsed {
						unique[p] = true
					}
					t.Logf("parsed_native_coordination profile=%s arm=%d round=%d clients=%d unique=%d cpu=%s wall=%s allocation=%d", pr.name, arm, round, pr.clients, len(unique), used, wall, b.TotalAlloc-a.TotalAlloc)
					cache.mu.Lock()
					pending := len(cache.pqParsedFlights)
					cache.mu.Unlock()
					if pending != 0 {
						t.Fatal("flight lifecycle", pending)
					}
				}
			}
		})
	}
	vr, e := s.Verify(true)
	if e != nil || !vr.OK() {
		t.Fatal("native source deep", e, vr.Issues)
	}
}

func TestBacklogPQParsedLifecycle656(t *testing.T) {
	c := newRepReadCache(96 << 20)
	var id [32]byte
	id[0] = 1
	if p, d := c.pqParsedFlight(id, 1, 1); p != nil || d != nil {
		t.Fatal("tiny fallback")
	}
	if p, d := c.pqParsedFlight(id, 64<<20, 1); p != nil || d != nil {
		t.Fatal("over budget fallback")
	}
	p, old := c.pqParsedFlight(id, 16<<10, 10)
	if p != nil || old == nil {
		t.Fatal("leader")
	}
	c.purge()
	_, next := c.pqParsedFlight(id, 16<<10, 10)
	if next == nil || next == old {
		t.Fatal("purge detachment")
	}
	c.endPQParsedFlight(id, old)
	select {
	case <-old:
	default:
		t.Fatal("old wait not released")
	}
	c.mu.Lock()
	still := c.pqParsedFlights[id]
	c.mu.Unlock()
	if still != next {
		t.Fatal("replacement lease not retained")
	}
	value := &repPQRecipe{}
	c.putDerived(id, value, 128)
	c.endPQParsedFlight(id, next)
	if p, d := c.pqParsedFlight(id, 16<<10, 10); p != value || d != nil {
		t.Fatal("ordinary typed hit")
	}
	c.purge()
	var leaders []chan struct{}
	for i := 0; i < repPQParsedFlightLimit; i++ {
		var key [32]byte
		key[0] = byte(i)
		_, d := c.pqParsedFlight(key, 16<<10, 10)
		if d == nil {
			t.Fatal("bounded lease", i)
		}
		leaders = append(leaders, d)
	}
	var other [32]byte
	other[0] = 200
	if p, d := c.pqParsedFlight(other, 16<<10, 10); p != nil || d != nil {
		t.Fatal("full registry fallback")
	}
	for i, d := range leaders {
		var key [32]byte
		key[0] = byte(i)
		c.endPQParsedFlight(key, d)
	}
}

func TestBacklogPQParsedFollower656(t *testing.T) {
	c := newRepReadCache(96 << 20)
	var id [32]byte
	_, leader := c.pqParsedFlight(id, 16<<10, 10)
	if leader == nil {
		t.Fatal("leader")
	}
	start := time.Now()
	if p, d := c.pqParsedFlight(id, 16<<10, 10); p != nil || d != nil {
		t.Fatal("bounded independent fallback")
	}
	if e := time.Since(start); e < repPQParsedFlightWait || e > 3*time.Second {
		t.Fatal("bounded wait", e)
	}
	c.endPQParsedFlight(id, leader)
	_, leader = c.pqParsedFlight(id, 16<<10, 10)
	if leader == nil {
		t.Fatal("second leader")
	}
	done := make(chan *repPQRecipe, 1)
	go func() {
		p, d := c.pqParsedFlight(id, 16<<10, 10)
		if d != nil {
			c.endPQParsedFlight(id, d)
		}
		done <- p
	}()
	want := &repPQRecipe{}
	c.putDerived(id, want, 128)
	c.endPQParsedFlight(id, leader)
	if p := <-done; p != want {
		t.Fatal("shared only ordinary typed cache", p)
	}
}
