package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"os"
	"reflect"
	"runtime"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

type ma850Local struct {
	key  string
	b    []byte
	root *repRoot
	tail int64
}
type ma850Ret struct {
	g     *ma846Plan
	bytes int64
}
type ma850Ask struct {
	item int
	at   int64
}

func ma850Weight(p *ma846Plan) int64 {
	return int64(cap(p.raw) + 4*(cap(p.starts)+cap(p.metas)+cap(p.rows)) + int(reflect.TypeOf(*p).Size()))
}
func TestMA850GitSizedStreamTimed(t *testing.T) {
	l := newAuthLab(t)
	items := []ma850Local{}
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
				items = append(items, ma850Local{name, b, root, int64(len(b) - tail)})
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
	for _, shape := range []string{"uniform", "hot", "one"} {
		trace := make([]ma850Ask, 192)
		r := rand.New(rand.NewSource(445866))
		for i := range trace {
			who := r.Intn(len(items))
			if r.Intn(100) < 82 {
				if shape == "hot" {
					who = 0
				}
				if shape == "one" {
					who = 0
				}
			}
			if shape == "one" {
				who = 0
			}
			start := r.Int63n(items[who].tail - 4096 + 1)
			trace[i] = ma850Ask{who, start}
		}
		for _, capB := range []int64{512 << 10, 2 << 20} {
			for round := 0; round < 5; round++ {
				modes := []string{"whole", "compact", "sized"}
				arms := append(append([]string{}, modes[round%3:]...), modes[:round%3]...)
				for _, arm := range arms {
					t.Run(fmt.Sprintf("%s/%d/r%d/%s", shape, capB, round, arm), func(t *testing.T) {
						budget := capB
						if arm != "whole" {
							budget = 0
						}
						l.s.SetAuthorityCache(budget)
						stash := map[int]ma850Ret{}
						var order []int
						var retained, peak int64
						var hits, misses int64
						hits0, misses0 := l.s.auth.cacheHits.Load(), l.s.auth.cacheMisses.Load()
						logical.Store(0)
						stored.Store(0)
						reads.Store(0)
						runtime.GC()
						var before, after runtime.MemStats
						runtime.ReadMemStats(&before)
						start, cpu0 := time.Now(), ma850CPU()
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
								man := l.man(v.key)
								obj, e := decodeHexSHA256(man.ObjectSHA256)
								mustOK(t, e)
								rec, e := l.s.authLoad(obj)
								mustOK(t, e)
								if rec == nil || rec.Root == nil || rec.Root.Rep != v.root.Rep || rec.Size != int64(len(v.b)) {
									t.Fatal("proven root drift")
								}
								src := l.s.newRepSource(rec.Root.Descs, nil)
								c, e := (&repEnv{Src: src, Limits: repProdLimits, Cache: l.s.repCache()}).open(rec.Root.Rep)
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
									entry = ma850Ret{g, ma850Weight(g)}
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
								start := startRepStream
								if arm == "sized" {
									start = func(src *storeRepSource, produce func(io.Writer) error) *repStreamReader {
										return ma850StartExact(src, 4096, produce)
									}
								}
								rd := start(src, func(w io.Writer) error {
									b, e := entry.g.sample(c, q.at, 4096)
									if e != nil {
										return e
									}
									_, e = w.Write(b)
									return e
								})
								got = repCollectReader(t, rd)
							}
							if !bytes.Equal(got, v.b[q.at:q.at+4096]) {
								t.Fatalf("bytes changed for %s", v.key)
							}
						}
						mode.Store(false)
						runtime.ReadMemStats(&after)
						wall, cpu := time.Since(start).Microseconds(), ma850CPU()-cpu0
						if arm == "whole" {
							hits = l.s.auth.cacheHits.Load() - hits0
							misses = l.s.auth.cacheMisses.Load() - misses0
						}
						if hits+misses != int64(len(trace)) || peak > capB {
							t.Fatal("the configured cache/model was not exercised")
						}
						t.Logf("MA850 %s budget=%d r=%d arm=%s count=%d hits=%d misses=%d retained_peak=%d logical=%d stored=%d chunks=%d cpu=%d wall=%d B=%d N=%d", shape, capB, round, arm, len(trace), hits, misses, peak, logical.Load(), stored.Load(), reads.Load(), cpu, wall, after.TotalAlloc-before.TotalAlloc, after.Mallocs-before.Mallocs)
					})
				}
			}
		}
	}
}

func ma850CPU() int64 {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return (r.Utime.Sec+r.Stime.Sec)*1000000 + r.Utime.Usec + r.Stime.Usec
}

// Test-only sized stream. The proof oracle already verifies each exact
// requested byte before writing. Keep even an exactly filled response
// private until produce succeeds; reject an unexpectedly longer write.
type ma850ExactWriter struct{ b []byte }

func (w *ma850ExactWriter) Write(p []byte) (int, error) {
	if len(p) > cap(w.b)-len(w.b) {
		return 0, errors.New("exact range writer exceeded its verified extent")
	}
	w.b = append(w.b, p...)
	return len(p), nil
}
func ma850StartExact(src *storeRepSource, n int, produce func(io.Writer) error) *repStreamReader {
	r := &repStreamReader{ch: make(chan []byte, 4), done: make(chan struct{}), src: src}
	go func() {
		defer close(r.ch)
		w := &ma850ExactWriter{b: make([]byte, 0, n)}
		r.err = produce(w)
		if r.err == nil && len(w.b) != n {
			r.err = io.ErrUnexpectedEOF
		}
		if r.err == nil {
			select {
			case r.ch <- w.b:
			case <-r.done:
				r.err = errRepCanceled
			}
		}
	}()
	return r
}
func TestMA850ExactErrorDoesNotEmit(t *testing.T) {
	signal := errors.New("producer stopped")
	for _, name := range []string{"success", "failed after full write", "underflow", "overflow"} {
		t.Run(name, func(t *testing.T) {
			r := ma850StartExact(&storeRepSource{}, 4, func(w io.Writer) error {
				data := []byte{1, 2, 3, 4}
				if name == "underflow" {
					data = data[:3]
				}
				if name == "overflow" {
					data = append(data, 5)
				}
				if _, e := w.Write(data); e != nil {
					return e
				}
				if name == "failed after full write" {
					return signal
				}
				return nil
			})
			defer r.close()
			b, e := r.next()
			if name == "success" {
				if e != nil || !bytes.Equal(b, []byte{1, 2, 3, 4}) {
					t.Fatal("exact response changed")
				}
				return
			}
			if len(b) != 0 || e == nil {
				t.Fatal("unsealed response was emitted")
			}
			if name == "failed after full write" && !errors.Is(e, signal) {
				t.Fatal("producer error changed")
			}
		})
	}
}
