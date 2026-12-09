package main

// DF58 classical CDC workloads, shared by A/B binaries: they use only
// newCDCChunker, nextView, release, findCDCBoundary and ingestStream, so the
// incumbent engine builds them unchanged.
//
//	go test -run '^$' -bench 'DF58' -benchmem
//
// Inputs are generated outside timing. DF58_CORPUS_EXE names an executable
// used as the independent authentic input (default: the running test binary).

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"os"
	"runtime"
	"strconv"
	"sync"
	"testing"
)

// df58Corpus builds the inputs afresh; nothing is retained between tests.
func df58Corpus() map[string][]byte {
	const n = 8 << 20
	m := map[string][]byte{"random": df57Body(58, n), "zeros": bytes.Repeat([]byte{0}, n)}
	src, err := os.ReadFile("zeros3.go")
	if err != nil {
		panic(err)
	}
	m["source"] = bytes.Repeat(src, n/len(src)+1)[:n]
	exe := os.Getenv("DF58_CORPUS_EXE")
	if exe == "" {
		exe, _ = os.Executable()
	}
	if bin, err := os.ReadFile(exe); err == nil && len(bin) > 0 {
		m["exe"] = bytes.Repeat(bin, n/len(bin)+1)[:n]
	}
	// Structured periodic records: a counter in a fixed 96-byte layout.
	per := make([]byte, 0, n+96)
	for i := 0; len(per) < n; i++ {
		per = fmt.Appendf(per, "%08d,sensor-%03d,%016x,ok,%-40s\n", i, i%97, uint64(i)*0x9e3779b97f4a7c15, "z")
	}
	m["periodic"] = per[:n]
	return m
}

// df58Reader yields fixed-size reads and counts calls.
type df58Reader struct {
	r     io.Reader
	n     int
	calls int
}

func (f *df58Reader) Read(p []byte) (int, error) {
	f.calls++
	if f.n > 0 && len(p) > f.n {
		p = p[:f.n]
	}
	return f.r.Read(p)
}

func BenchmarkDF58Scan(b *testing.B) {
	corp := df58Corpus()
	for _, name := range []string{"random", "source", "exe", "periodic", "zeros"} {
		data := corp[name]
		b.Run(name, func(b *testing.B) {
			b.SetBytes(int64(len(data)))
			for range b.N {
				for off := 0; off < len(data); {
					off += df58Cut(data[off:])
				}
			}
		})
	}
}

func BenchmarkDF58Stream(b *testing.B) {
	corp := df58Corpus()
	for _, name := range []string{"random", "source"} {
		data := corp[name]
		for _, frag := range []int{0, 1 << 10, 16 << 10, 64 << 10} {
			b.Run(fmt.Sprintf("%s/read%d", name, frag), func(b *testing.B) {
				b.SetBytes(int64(len(data)))
				b.ReportAllocs()
				calls := 0
				for range b.N {
					r := &df58Reader{r: bytes.NewReader(data), n: frag}
					c := newCDCChunker(r)
					for {
						if _, err := c.nextView(); err != nil {
							break
						}
					}
					c.release()
					calls += r.calls
				}
				b.ReportMetric(float64(calls)/float64(b.N), "reads/op")
			})
		}
	}
}

// BenchmarkDF58Ingest times ingestStream alone (no HTTP, no signing): novel
// content (a distinct body per iteration, up to the ring) or an exact repeat.
func BenchmarkDF58Ingest(b *testing.B) {
	for _, tc := range []struct {
		name   string
		size   int
		known  bool
		repeat bool
	}{
		{"seg/4KiB", 4 << 10, true, false},
		{"seg/64KiB", 64 << 10, true, false},
		{"seg/768KiB", 768 << 10, true, false},
		{"loose/4KiB", 4 << 10, false, false},
		{"loose/8MiB", 8 << 20, false, false},
		{"loose/8MiB-repeat", 8 << 20, false, true},
		{"pipe/48MiB", 48 << 20, true, false},
	} {
		b.Run(tc.name, func(b *testing.B) {
			store, err := OpenStore(b.TempDir())
			if err != nil {
				b.Fatal(err)
			}
			defer store.Close()
			ring := min(b.N, max(1, (256<<20)/tc.size))
			if tc.repeat {
				ring = 1
			}
			bodies := make([][]byte, ring)
			for i := range bodies {
				bodies[i] = df57Body(uint64(i)+uint64(tc.size), tc.size)
			}
			opt := ingestOptions{}
			if tc.known {
				opt.size = int64(tc.size)
			}
			if tc.repeat {
				if _, err := store.ingestStream(bytes.NewReader(bodies[0]), true, opt); err != nil {
					b.Fatal(err)
				}
			}
			b.SetBytes(int64(tc.size))
			b.ReportAllocs()
			b.ResetTimer()
			for i := range b.N {
				ing, err := store.ingestStream(bytes.NewReader(bodies[i%ring]), true, opt)
				if err != nil {
					b.Fatal(err)
				}
				if ing.seg != nil {
					if err := ing.seg.Flush(); err != nil {
						b.Fatal(err)
					}
				}
			}
		})
	}
}

// BenchmarkDF58Put: signed PUT served in process; bodies and signatures are
// prepared before timing, so only server work is timed.
func BenchmarkDF58Put(b *testing.B) {
	for _, size := range []int{4 << 10, 256 << 10, 4 << 20} {
		b.Run(strconv.Itoa(size>>10)+"KiB", func(b *testing.B) {
			r := newDF57Rig(b)
			ring := min(b.N, max(1, (128<<20)/size))
			reqs := make([]*http.Request, ring)
			bodies := make([][]byte, ring)
			for i := range ring {
				bodies[i] = df57Body(uint64(i)+uint64(size)<<20, size)
				reqs[i] = r.req(b, http.MethodPut, fmt.Sprintf("/bkt/o%05d", i), bodies[i])
			}
			b.SetBytes(int64(size))
			b.ReportAllocs()
			b.ResetTimer()
			for i := range b.N {
				r.do(b, df57Clone(reqs[i%ring], bodies[i%ring]), http.StatusOK)
			}
		})
	}
}

// df58Gate is a reader that delivers half of its body, then blocks until the
// gate opens: it holds an ingest mid-stream.
type df58Gate struct {
	data []byte
	half bool
	gate chan struct{}
	held *sync.WaitGroup
}

func (g *df58Gate) Read(p []byte) (int, error) {
	if len(g.data) == 0 {
		return 0, io.EOF
	}
	if !g.half {
		g.half = true
		n := copy(p, g.data[:len(g.data)/2])
		g.data = g.data[n:]
		return n, nil
	}
	if g.held != nil {
		g.held.Done()
		g.held = nil
		<-g.gate
	}
	n := copy(p, g.data)
	g.data = g.data[n:]
	return n, nil
}

// TestDF58InflightMemory reports heap held by N concurrent small ingests all
// paused mid-body (DF58_INFLIGHT=N; skipped otherwise).
func TestDF58InflightMemory(t *testing.T) {
	n, _ := strconv.Atoi(os.Getenv("DF58_INFLIGHT"))
	if n == 0 {
		t.Skip("DF58_INFLIGHT unset")
	}
	store, _ := newBucketStore(t)
	for _, size := range []int{4 << 10, 64 << 10} {
		bodies := make([][]byte, n)
		for i := range bodies {
			bodies[i] = df57Body(uint64(i)+uint64(size)<<20, size)
		}
		runtime.GC()
		var before, during runtime.MemStats
		runtime.ReadMemStats(&before)
		var held, done sync.WaitGroup
		gate := make(chan struct{})
		held.Add(n)
		done.Add(n)
		for i := range n {
			go func() {
				defer done.Done()
				ing, err := store.ingestStream(&df58Gate{data: bodies[i], gate: gate, held: &held}, true, ingestOptions{size: int64(size)})
				if err == nil && ing.seg != nil {
					err = ing.seg.Flush()
				}
				if err != nil {
					t.Error(err)
				}
			}()
		}
		held.Wait()
		runtime.ReadMemStats(&during)
		close(gate)
		done.Wait()
		fmt.Printf("inflight n=%d size=%d heapinuse_delta=%d B (%.1f KiB/request) total_alloc_delta=%d B\n", n, size,
			int64(during.HeapInuse)-int64(before.HeapInuse), float64(int64(during.HeapInuse)-int64(before.HeapInuse))/float64(n)/1024,
			during.TotalAlloc-before.TotalAlloc)
	}
}

// TestDF58BoundaryDigest prints one digest of every corpus's boundary
// sequence through the scanner and through the streaming chunker under three
// read patterns; identical output from the incumbent and candidate binaries is
// the A/B boundary differential (DF58_DIGEST=1).
func TestDF58BoundaryDigest(t *testing.T) {
	if os.Getenv("DF58_DIGEST") == "" {
		t.Skip("DF58_DIGEST unset")
	}
	corp := df58Corpus()
	for _, name := range []string{"exe", "periodic", "random", "source", "zeros"} {
		data := corp[name]
		h := sha256.New()
		for off := 0; off < len(data); {
			off += df58Cut(data[off:])
			fmt.Fprintln(h, off)
		}
		for _, frag := range []int{0, 1, 4093, 100003} {
			d := data
			if frag == 1 {
				d = d[:1<<20]
			}
			c := newCDCChunker(&df58Reader{r: bytes.NewReader(d), n: frag})
			off := 0
			for {
				v, err := c.nextView()
				if err != nil {
					break
				}
				off += len(v)
				fmt.Fprintln(h, frag, off)
			}
			c.release()
		}
		fmt.Printf("boundaries %-8s %x\n", name, h.Sum(nil))
	}
}
