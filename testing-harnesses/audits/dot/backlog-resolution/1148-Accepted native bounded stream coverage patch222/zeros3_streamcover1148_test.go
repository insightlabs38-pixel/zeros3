package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math"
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

func streamCPU1148() int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		panic(e)
	}
	return int64(u.Utime.Sec+u.Stime.Sec)*1e9 + int64(u.Utime.Usec+u.Stime.Usec)*1e3
}
func TestBacklogStreamCover1148Exact(t *testing.T) {
	rng := rand.New(rand.NewPCG(1148, 1))
	fixed := [][]streamSpan{nil, {{1, 1}}, {{0, 0}, {1, 1}, {2, 2}, {3, 3}, {4, 4}}, {{0, 12}, {5, 13}, {13, 22}, {22, 22}}, {{math.MinInt64, math.MinInt64}, {-1, 0}, {math.MaxInt64, math.MaxInt64}}}
	for n := range 4000 {
		var a []streamSpan
		at := int64(-50000)
		for range 1 + rng.IntN(800) {
			at += int64(rng.IntN(20))
			a = append(a, streamSpan{at, at + int64(rng.IntN(200))})
		}
		fixed = append(fixed, a)
		if n%11 == 0 {
			var b []streamSpan
			at := int64(0)
			for range 16 {
				at += int64(1000 + rng.IntN(1000))
				b = append(b, streamSpan{at, at})
			}
			fixed = append(fixed, b)
		}
	}
	for i, a := range fixed {
		got, want := streamCover(a), streamCover1148Stock(a)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("span parity %d got=%v want=%v", i, got, want)
		}
	}
	for _, n := range []int{4, 64, 4096} {
		var a []streamSpan
		at := int64(0)
		for range n {
			at += int64(1 + rng.IntN(4096))
			a = append(a, streamSpan{at, at})
		}
		for rot := range 4 {
			for arm := range 2 {
				fast := (rot+arm)%2 == 1
				fn := streamCover1148Stock
				if fast {
					fn = streamCover
				}
				runtime.GC()
				var b, e runtime.MemStats
				runtime.ReadMemStats(&b)
				cpu := streamCPU1148()
				st := time.Now()
				var c int
				for range 256 {
					c += len(fn(a))
				}
				elapsed := time.Since(st)
				usedCPU := streamCPU1148() - cpu
				runtime.ReadMemStats(&e)
				t.Logf("streamcover1148 kernel=%d candidate=%t round=%d reps=256 alloc=%d ns=%d cpu=%d check=%d", n, fast, rot, e.TotalAlloc-b.TotalAlloc, elapsed.Nanoseconds(), usedCPU, c)
			}
		}
	}
}
func TestBacklogStreamCover1148Native(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_1148_ROOT")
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
				h := streamHeader{Version: streamCatalogVersion, ID: "index1148", Rule: c.rule, Segment: 64 << 20, Block: bsize}
				if e = h.check(); e != nil {
					t.Fatal(e)
				}
				run := func(fast bool, body []byte) *streamIndexer {
					x := h.indexer(p, 0, streamMark{})
					if fast {
						x.add(body)
						x.finish()
					} else {
						y := (*streamIndex1148)(x)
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
				for rot := range 4 {
					for arm := range 2 {
						fast := (rot+arm)%2 == 1
						runtime.GC()
						var b, e runtime.MemStats
						runtime.ReadMemStats(&b)
						cpu := streamCPU1148()
						st := time.Now()
						var n int64
						for range 6 {
							n += run(fast, data).records
						}
						elapsed := time.Since(st)
						usedCPU := streamCPU1148() - cpu
						runtime.ReadMemStats(&e)
						t.Logf("streamcover1148 native=%s block=%d candidate=%t round=%d reps=6 alloc=%d ns=%d cpu=%d records=%d", c.name, bsize, fast, rot, e.TotalAlloc-b.TotalAlloc, elapsed.Nanoseconds(), usedCPU, n)
					}
				}
			}
		})
	}
}

func TestBacklogStreamCover1148Holdout(t *testing.T) {
	p, e := newStreamParser(streamRule{Match: `^(?P<time>\d+) (?P<series>\w+)`, TimeFormat: "unix"})
	if e != nil {
		t.Fatal(e)
	}
	rng := rand.New(rand.NewPCG(1148, 8))
	var lines [][]byte
	at := int64(1700000000)
	for i := range 32000 {
		at += int64(1 + rng.IntN(64))
		if i%177 == 0 {
			at += 12000
		}
		lines = append(lines, fmt.Appendf(nil, "%d series%d variable payload line %d\n", at, i%113, i))
	}
	rng.Shuffle(len(lines), func(i, j int) { lines[i], lines[j] = lines[j], lines[i] })
	data := bytes.Join(lines, nil)
	for _, size := range []int64{16 << 10, 64 << 10, 256 << 10} {
		h := streamHeader{Version: streamCatalogVersion, ID: "holdout1148", Rule: p.rule, Segment: 64 << 20, Block: size}
		run := func(fast bool) *streamIndexer {
			x := h.indexer(p, 0, streamMark{})
			if fast {
				x.add(data)
				x.finish()
			} else {
				y := (*streamIndex1148)(x)
				y.add(data)
				y.finish()
			}
			return x
		}
		a, b := run(true), run(false)
		if !bytes.Equal(bytes.Join(a.frames, nil), bytes.Join(b.frames, nil)) || !reflect.DeepEqual(a.spans, b.spans) || a.chain != b.chain {
			t.Fatal("exact native holdout")
		}
		for rot := range 5 {
			for arm := range 2 {
				fast := (rot+arm)%2 == 1
				runtime.GC()
				var b, a runtime.MemStats
				runtime.ReadMemStats(&b)
				cpu := streamCPU1148()
				at := time.Now()
				for range 4 {
					_ = run(fast)
				}
				elapsed := time.Since(at)
				used := streamCPU1148() - cpu
				runtime.ReadMemStats(&a)
				t.Logf("streamcover1148 holdout=%d candidate=%t round=%d reps=4 alloc=%d ns=%d cpu=%d", size, fast, rot, a.TotalAlloc-b.TotalAlloc, elapsed.Nanoseconds(), used)
			}
		}
	}
}
