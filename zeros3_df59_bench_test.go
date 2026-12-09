package main

// DF59 CAS and digest workloads, shared by A/B binaries (they use only
// ingestStream, the segment sink's Flush and the DF57 signed-request rig, so
// the DF58 engine builds them unchanged).
//
//	go test -run '^$' -bench 'DF59' -benchmem
//
// Bodies are generated outside timing. Every lane also reports process CPU
// time per operation (cpu-ns/op, all goroutines including background flushes),
// which separates computation from fsync waiting in durable lanes.

import (
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"os"
	"runtime"
	"strconv"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
)

func df59CPU() int64 {
	var ru syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &ru)
	return ru.Utime.Nano() + ru.Stime.Nano()
}

// df59Edit returns base with 64 bytes at an iteration-dependent offset
// replaced: one or two chunks differ from base, the rest dedupe.
func df59Edit(base []byte, i int) []byte {
	b := bytes.Clone(base)
	off := (i * 7919 * 64) % max(1, len(b)-64)
	copy(b[off:], df57Body(uint64(i)<<32|0x59, min(64, len(b))))
	return b
}

// BenchmarkDF59Digest: the standard-library digests at ingest's sizes.
func BenchmarkDF59Digest(b *testing.B) {
	for _, size := range []int{4 << 10, 64 << 10, 1 << 20} {
		data := df57Body(uint64(size), size)
		for _, alg := range []string{"sha256", "md5", "sha256x2+md5"} {
			b.Run(alg+"/"+strconv.Itoa(size>>10)+"KiB", func(b *testing.B) {
				b.SetBytes(int64(size))
				for range b.N {
					switch alg {
					case "sha256":
						sha256.Sum256(data)
					case "md5":
						md5.Sum(data)
					default:
						sha256.Sum256(data)
						sha256.Sum256(data)
						md5.Sum(data)
					}
				}
			})
		}
	}
}

// BenchmarkDF59Ingest times ingestStream (no HTTP): route seg (known size
// below 1 MiB), pack (known size, direct pack) or loose (unknown size); data
// novel (distinct bodies), repeat (one body ingested before timing) or edit
// (the repeat body with 64 bytes replaced per iteration).
func BenchmarkDF59Ingest(b *testing.B) {
	for _, tc := range []struct {
		route string
		size  int
	}{
		{"seg", 4 << 10}, {"seg", 64 << 10}, {"seg", 768 << 10},
		{"pack", 4 << 20}, {"loose", 4 << 10}, {"loose", 8 << 20},
	} {
		for _, mode := range []string{"novel", "repeat", "edit"} {
			b.Run(fmt.Sprintf("%s/%dKiB/%s", tc.route, tc.size>>10, mode), func(b *testing.B) {
				store, err := OpenStore(b.TempDir())
				if err != nil {
					b.Fatal(err)
				}
				defer store.Close()
				opt := ingestOptions{}
				if tc.route != "loose" {
					opt.size = int64(tc.size)
				}
				run := func(body []byte) {
					ing, err := store.ingestStream(bytes.NewReader(body), true, opt)
					if err != nil {
						b.Fatal(err)
					}
					if ing.seg != nil {
						if err := ing.seg.Flush(); err != nil {
							b.Fatal(err)
						}
					}
				}
				base := df57Body(uint64(tc.size)^0x59, tc.size)
				ring := min(b.N, max(1, (256<<20)/tc.size))
				bodies := make([][]byte, ring)
				for i := range bodies {
					switch mode {
					case "novel":
						bodies[i] = df57Body(uint64(i)<<20+uint64(tc.size), tc.size)
					case "repeat":
						bodies[i] = base
					case "edit":
						bodies[i] = df59Edit(base, i)
					}
				}
				if mode != "novel" {
					run(base)
				}
				b.SetBytes(int64(tc.size))
				b.ReportAllocs()
				b.ResetTimer()
				c0 := df59CPU()
				for i := range b.N {
					run(bodies[i%ring])
				}
				b.ReportMetric(float64(df59CPU()-c0)/float64(b.N), "cpu-ns/op")
			})
		}
	}
}

// BenchmarkDF59Put: signed PUT served in process (server work only), novel
// bodies to distinct keys or one repeated body to distinct keys.
func BenchmarkDF59Put(b *testing.B) {
	for _, size := range []int{4 << 10, 256 << 10, 4 << 20} {
		for _, mode := range []string{"novel", "repeat"} {
			b.Run(fmt.Sprintf("%dKiB/%s", size>>10, mode), func(b *testing.B) {
				r := newDF57Rig(b)
				ring := min(b.N, max(1, (128<<20)/size))
				reqs := make([]*http.Request, ring)
				bodies := make([][]byte, ring)
				for i := range ring {
					seed := uint64(i) + uint64(size)<<20
					if mode == "repeat" {
						seed = uint64(size) << 20
					}
					bodies[i] = df57Body(seed, size)
					reqs[i] = r.req(b, http.MethodPut, fmt.Sprintf("/bkt/o%05d", i), bodies[i])
				}
				if mode == "repeat" {
					r.do(b, r.req(b, http.MethodPut, "/bkt/seed", bodies[0]), http.StatusOK)
				}
				b.SetBytes(int64(size))
				b.ReportAllocs()
				b.ResetTimer()
				c0 := df59CPU()
				for i := range b.N {
					r.do(b, df57Clone(reqs[i%ring], bodies[i%ring]), http.StatusOK)
				}
				b.ReportMetric(float64(df59CPU()-c0)/float64(b.N), "cpu-ns/op")
			})
		}
	}
}

// BenchmarkDF59IngestPar: GOMAXPROCS concurrent ingests of distinct (novel)
// or identical (repeat) known-size bodies; throughput under load.
func BenchmarkDF59IngestPar(b *testing.B) {
	for _, size := range []int{4 << 20, 8 << 20} {
		for _, mode := range []string{"novel", "repeat"} {
			b.Run(fmt.Sprintf("%dKiB/%s", size>>10, mode), func(b *testing.B) {
				store, err := OpenStore(b.TempDir())
				if err != nil {
					b.Fatal(err)
				}
				defer store.Close()
				ring := min(b.N, max(8, (512<<20)/size))
				bodies := make([][]byte, ring)
				for i := range bodies {
					seed := uint64(size)<<8 | uint64(i)
					if mode == "repeat" {
						seed = uint64(size) << 8
					}
					bodies[i] = df57Body(seed, size)
				}
				opt := ingestOptions{size: int64(size)}
				if mode == "repeat" {
					store.ingestStream(bytes.NewReader(bodies[0]), true, opt)
				}
				var next atomic.Int64
				b.SetBytes(int64(size))
				b.ReportAllocs()
				b.ResetTimer()
				c0 := df59CPU()
				b.RunParallel(func(pb *testing.PB) {
					for pb.Next() {
						i := int(next.Add(1)-1) % ring
						if _, err := store.ingestStream(bytes.NewReader(bodies[i]), true, opt); err != nil {
							b.Error(err)
							return
						}
					}
				})
				b.ReportMetric(float64(df59CPU()-c0)/float64(b.N), "cpu-ns/op")
			})
		}
	}
}

// df59Gate delivers half of its body, then blocks until the gate opens (as
// df58Gate, which the DF56 engine's tests lack).
type df59Gate struct {
	data []byte
	half bool
	gate chan struct{}
	held *sync.WaitGroup
}

func (g *df59Gate) Read(p []byte) (int, error) {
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

// TestDF59Memory (DF59_MEMORY=N) reports, per size and data mode, the heap
// held by N concurrent segment-route ingests paused mid-body, the bytes
// allocated per request, and the heap still in use after they all finish
// (one and two collections later: sync.Pool keeps a victim generation).
func TestDF59Memory(t *testing.T) {
	n, _ := strconv.Atoi(os.Getenv("DF59_MEMORY"))
	if n == 0 {
		t.Skip("DF59_MEMORY unset")
	}
	for _, size := range []int{4 << 10, 64 << 10, 768 << 10} {
		for _, mode := range []string{"repeat", "edit", "novel"} {
			store, err := OpenStore(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			base := df57Body(uint64(size)^0x59, size)
			if _, err := store.ingestStream(bytes.NewReader(base), true, ingestOptions{size: int64(size)}); err != nil {
				t.Fatal(err)
			}
			bodies := make([][]byte, n)
			for i := range bodies {
				switch mode {
				case "repeat":
					bodies[i] = base
				case "edit":
					bodies[i] = df59Edit(base, i)
				default:
					bodies[i] = df57Body(uint64(i)<<20|uint64(size), size)
				}
			}
			runtime.GC()
			runtime.GC()
			var before, during, after1, after2 runtime.MemStats
			runtime.ReadMemStats(&before)
			var held, done sync.WaitGroup
			gate := make(chan struct{})
			held.Add(n)
			done.Add(n)
			for i := range n {
				go func() {
					defer done.Done()
					ing, err := store.ingestStream(&df59Gate{data: bodies[i], gate: gate, held: &held}, true, ingestOptions{size: int64(size)})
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
			runtime.ReadMemStats(&after1)
			alloc := after1.TotalAlloc - before.TotalAlloc
			runtime.GC()
			runtime.ReadMemStats(&after1)
			runtime.GC()
			runtime.ReadMemStats(&after2)
			kib := func(a, b uint64) float64 { return float64(int64(a)-int64(b)) / float64(n) / 1024 }
			fmt.Printf("memory n=%d size=%dKiB %-6s held %8.1f KiB/req  alloc %8.1f KiB/req  inuse after 1 GC %8.1f, 2 GC %8.1f KiB/req\n",
				n, size>>10, mode, kib(during.HeapInuse, before.HeapInuse), float64(alloc)/float64(n)/1024, kib(after1.HeapInuse, before.HeapInuse), kib(after2.HeapInuse, before.HeapInuse))
			store.Close()
		}
	}
}
