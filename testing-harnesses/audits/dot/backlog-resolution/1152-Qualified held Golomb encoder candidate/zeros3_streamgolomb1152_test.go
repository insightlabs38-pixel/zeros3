package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

func streamCPU1152() int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		panic(e)
	}
	return int64(u.Utime.Sec+u.Stime.Sec)*1e9 + int64(u.Utime.Usec+u.Stime.Usec)*1e3
}
func TestBacklogStreamGolomb1152Native(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_1152_ROOT")
	cases := []struct {
		name, path, sum string
		rule            streamRule
	}{
		{"HDFS", "data/HDFS_2k.log", "7c967000980c086ed55fa6544ba4f05fe66d44622795e890c68caf8bbb635035", streamRule{Match: `^(?P<time>\d{6} \d{6}).*?\b(?P<series>blk_[-]?\d+)`, TimeFormat: "060102 150405"}},
		{"BGL", "hold-data/BGL_2k.log", "2a819ea540909db682005c9cf948387a40729b5c2e9f19d430e29ce704825496", streamRule{Match: `^\S+ (?P<time>\d+) \S+ (?P<series>\S+)`, TimeFormat: "unix"}},
		{"Spark", "hold-data/Spark_2k.log", "2e8b9a37fc5c238253e0b8e18a8bd5e489671def91767ae1192d28c8e1f95901", streamRule{Match: `^(?P<time>\d{2}/\d{2}/\d{2} \d{2}:\d{2}:\d{2}) \S+ (?P<series>[^:]+):`, TimeFormat: "06/01/02 15:04:05"}},
		{"Hadoop", "hold-data/Hadoop_2k.log", "9ecaeb807d50d5fb5a20982ea66f1c8d32545259a51ce7456c1ab78db0509732", streamRule{Match: `^(?P<time>\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2},\d+) \S+ \[[^\]]+\] (?P<series>[^:]+):`, TimeFormat: "2006-01-02 15:04:05,000"}},
		{"Zookeeper", "hold-data/Zookeeper_2k.log", "e40e0af5ef9eb6e4097200f260b9d1f626b3676f861a432e87977242e75543d8", streamRule{Match: `^(?P<time>\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2},\d+) - \S+ +\[(?P<series>[^@]+)@\d+\]`, TimeFormat: "2006-01-02 15:04:05,000"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			data, e := os.ReadFile(filepath.Join(root, "f49-measure", c.path))
			if e != nil || fmt.Sprintf("%x", sha256.Sum256(data)) != c.sum {
				t.Fatal("source", e)
			}
			p, e := newStreamParser(c.rule)
			if e != nil {
				t.Fatal(e)
			}
			for _, bsize := range []int64{1024, 16384, 65536} {
				h := streamHeader{Version: streamCatalogVersion, ID: "index1152", Rule: c.rule, Segment: 64 << 20, Block: bsize}
				if e = h.check(); e != nil {
					t.Fatal(e)
				}
				run := func(fast bool, body []byte) *streamIndexer {
					x := h.indexer(p, 0, streamMark{})
					if fast {
						x.add(body)
						x.finish()
					} else {
						y := (*streamIndex1152)(x)
						y.add(body)
						y.finish()
					}
					return x
				}
				lines := bytes.SplitAfter(data, []byte("\n"))
				slices.Reverse(lines)
				for _, input := range [][]byte{data, bytes.Join(lines, nil)} {
					// Reversed lines may contain an empty terminal piece; same exact native parser in both arms.
					x, y := run(true, input), run(false, input)
					if !bytes.Equal(bytes.Join(x.frames, nil), bytes.Join(y.frames, nil)) || x.chain != y.chain || !reflect.DeepEqual(x.spans, y.spans) || x.records != y.records || !reflect.DeepEqual(x.mark, y.mark) || x.done != y.done {
						t.Fatal("native exact index frame and aggregate", bsize)
					}
					blocks, _, done, link, _, e := streamFrames(bytes.Join(x.frames, nil), h.chain(0), -1)
					if e != nil || done != int64(len(input)) || link != x.chain {
						t.Fatal("native chain", e)
					}
					for _, b := range blocks {
						if sha256.Sum256(input[b.off:b.off+b.size]) != b.sum {
							t.Fatal("native read digest")
						}
					}
				}
				if os.Getenv("ZEROS3_BACKLOG_RACE_CORRECTNESS_ONLY") != "" {
					continue
				}
				for rot := range 4 {
					for arm := range 2 {
						fast := (rot+arm)%2 == 1
						runtime.GC()
						var b, e runtime.MemStats
						runtime.ReadMemStats(&b)
						cpu := streamCPU1152()
						st := time.Now()
						var n int64
						for range 6 {
							n += run(fast, data).records
						}
						elapsed := time.Since(st)
						usedCPU := streamCPU1152() - cpu
						runtime.ReadMemStats(&e)
						t.Logf("streamgolomb1152 native=%s block=%d candidate=%t round=%d reps=6 alloc=%d ns=%d cpu=%d records=%d", c.name, bsize, fast, rot, e.TotalAlloc-b.TotalAlloc, elapsed.Nanoseconds(), usedCPU, n)
					}
				}
			}
		})
	}
}

func TestBacklogStreamGolomb1152Exact(t *testing.T) {
	rng := rand.New(rand.NewPCG(1152, 1))
	for i := range 600 {
		n := rng.IntN(600)
		if i%73 == 0 {
			n = 4096
		}
		h := make([]uint64, n)
		for j := range h {
			h[j] = rng.Uint64()
		}
		if n > 1 {
			h[0] = 0
			h[1] = ^uint64(0)
		}
		slices.Sort(h)
		h = slices.Compact(h)
		for _, cap := range []int{0, 1, n / 4, n / 2, n, n + n/2, n * 2} {
			a, ok := newStreamSet(h, cap)
			b, yes := newStreamSet1152Stock(h, cap)
			if ok != yes || !reflect.DeepEqual(a, b) {
				t.Fatalf("exact bytes n=%d cap=%d got=%v want=%v", n, cap, ok, yes)
			}
			if ok && len(h) > 0 {
				for j := range min(16, len(h)) {
					if !a.has(h[j*len(h)/min(16, len(h))]) {
						t.Fatal("actual membership")
					}
				}
			}
		}
	}
	if os.Getenv("ZEROS3_BACKLOG_RACE_CORRECTNESS_ONLY") != "" {
		return
	}
	for _, n := range []int{32, 256, 4096} {
		h := make([]uint64, n)
		for i := range h {
			h[i] = rng.Uint64()
		}
		slices.Sort(h)
		h = slices.Compact(h)
		for _, cap := range []int{n / 2, n, n * 2} {
			for rot := range 4 {
				for arm := range 2 {
					fast := (rot+arm)%2 == 1
					fn := newStreamSet1152Stock
					if fast {
						fn = newStreamSet
					}
					runtime.GC()
					var b, a runtime.MemStats
					runtime.ReadMemStats(&b)
					cpu := streamCPU1152()
					at := time.Now()
					count := 0
					for range 128 {
						x, ok := fn(h, cap)
						if ok {
							count += len(x.bits)
						}
					}
					wall := time.Since(at)
					used := streamCPU1152() - cpu
					runtime.ReadMemStats(&a)
					t.Logf("streamgolomb1152 kernel=%d budget=%d candidate=%t round=%d reps=128 alloc=%d ns=%d cpu=%d bytes=%d", n, cap, fast, rot, a.TotalAlloc-b.TotalAlloc, wall.Nanoseconds(), used, count)
				}
			}
		}
	}
}

func TestBacklogStreamGolomb1152Holdout(t *testing.T) {
	p, e := newStreamParser(streamRule{Match: `^(?P<time>\d+) (?P<series>\w+)`, TimeFormat: "unix"})
	if e != nil {
		t.Fatal(e)
	}
	for _, mode := range []string{"unique-short", "unique-long", "reused-medium"} {
		t.Run(mode, func(t *testing.T) {
			var body []byte
			for i := range 32000 {
				k := i
				payload := "q"
				if mode == "unique-long" {
					payload = "longer controlled payload repeated for the native set budget width"
				}
				if mode == "reused-medium" {
					k = i % 1024
					payload = "moderate repeated payload for controlled native frame"
				}
				body = fmt.Appendf(body, "%d label%08d %s\n", 1700000000+i, k, payload)
			}
			for _, bs := range []int64{65536, 1 << 20} {
				h := streamHeader{Version: streamCatalogVersion, ID: "golomb1152-holdout", Rule: p.rule, Segment: 64 << 20, Block: bs}
				run := func(fast bool) *streamIndexer {
					x := h.indexer(p, 0, streamMark{})
					if fast {
						x.add(body)
						x.finish()
					} else {
						y := (*streamIndex1152)(x)
						y.add(body)
						y.finish()
					}
					return x
				}
				a, b := run(true), run(false)
				if !bytes.Equal(bytes.Join(a.frames, nil), bytes.Join(b.frames, nil)) || a.chain != b.chain || !reflect.DeepEqual(a.spans, b.spans) {
					t.Fatal("exact high-cardinality index")
				}
				if os.Getenv("ZEROS3_BACKLOG_RACE_CORRECTNESS_ONLY") != "" {
					continue
				}
				for rot := range 4 {
					for arm := range 2 {
						fast := (rot+arm)%2 == 1
						runtime.GC()
						var b, a runtime.MemStats
						runtime.ReadMemStats(&b)
						cpu := streamCPU1152()
						at := time.Now()
						for range 3 {
							_ = run(fast)
						}
						elapsed := time.Since(at)
						used := streamCPU1152() - cpu
						runtime.ReadMemStats(&a)
						t.Logf("streamgolomb1152 holdout=%s block=%d candidate=%t round=%d reps=3 alloc=%d ns=%d cpu=%d", mode, bs, fast, rot, a.TotalAlloc-b.TotalAlloc, elapsed.Nanoseconds(), used)
					}
				}
			}
		})
	}
}
