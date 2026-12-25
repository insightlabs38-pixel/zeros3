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

type parseFlight653 struct {
	mu        sync.Mutex
	m         map[[32]byte]chan struct{}
	followers atomic.Int64
}

func (p *parseFlight653) run(id [32]byte, enabled bool, f func() (*repPQRecipe, error)) (*repPQRecipe, error) {
	if !enabled {
		return f()
	}
	p.mu.Lock()
	if w, ok := p.m[id]; ok {
		p.followers.Add(1)
		p.mu.Unlock()
		<-w
		return f()
	}
	done := make(chan struct{})
	p.m[id] = done
	p.mu.Unlock()
	defer func() { p.mu.Lock(); delete(p.m, id); close(done); p.mu.Unlock() }()
	return f()
}
func cpu653() time.Duration {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func TestBacklogParquetParsedFlight653(t *testing.T) {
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
		raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_653_WIDE"), name+".parquet"))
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
	}{{"small-same8", []int{0}, 8}, {"medium-same16", []int{1}, 16}, {"wide-same8", []int{2}, 8}, {"wide-same16", []int{2}, 16}, {"wide-two16", []int{2, 3}, 16}, {"mixed-four16", []int{0, 1, 2, 3}, 16}}
	for _, pr := range profiles {
		t.Run(pr.name, func(t *testing.T) {
			for round := 0; round < 3; round++ {
				for j := 0; j < 2; j++ {
					arm := (round + j) % 2
					cache := newRepReadCache(96 << 20)
					f := &parseFlight653{m: map[[32]byte]chan struct{}{}}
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
								parsed[i], errlist[i] = f.run(x.id, x.cost <= cache.max/4, work)
							}
						}(i)
					}
					ready.Wait()
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					cpu, begin := cpu653(), time.Now()
					close(start)
					wg.Wait()
					used, wall := cpu653()-cpu, time.Since(begin)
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
					t.Logf("parsed_coordination profile=%s arm=%d round=%d clients=%d builds=%d followers=%d cpu=%s wall=%s allocation=%d", pr.name, arm, round, pr.clients, builds.Load(), f.followers.Load(), used, wall, b.TotalAlloc-a.TotalAlloc)
				}
			}
		})
	}
	vr, e := s.Verify(true)
	if e != nil || !vr.OK() {
		t.Fatal("native source deep", e, vr.Issues)
	}
}
