package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

func streamCPU1149() int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		panic(e)
	}
	return int64(u.Utime.Sec+u.Stime.Sec)*1e9 + int64(u.Utime.Usec+u.Stime.Usec)*1e3
}
func TestBacklogStreamMark1149Native(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_1149_ROOT")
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
				h := streamHeader{Version: streamCatalogVersion, ID: "index1149", Rule: c.rule, Segment: 64 << 20, Block: bsize}
				if e = h.check(); e != nil {
					t.Fatal(e)
				}
				run := func(fast bool, body []byte) *streamIndexer {
					x := h.indexer(p, 0, streamMark{})
					if fast {
						x.add(body)
						x.finish()
					} else {
						y := (*streamIndex1149)(x)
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
						cpu := streamCPU1149()
						st := time.Now()
						var n int64
						for range 6 {
							n += run(fast, data).records
						}
						elapsed := time.Since(st)
						usedCPU := streamCPU1149() - cpu
						runtime.ReadMemStats(&e)
						t.Logf("streammark1149 native=%s block=%d candidate=%t round=%d reps=6 alloc=%d ns=%d cpu=%d records=%d", c.name, bsize, fast, rot, e.TotalAlloc-b.TotalAlloc, elapsed.Nanoseconds(), usedCPU, n)
					}
				}
			}
		})
	}
}

func TestBacklogStreamMark1149Controlled(t *testing.T) {
	p, e := newStreamParser(streamRule{Match: `^(?P<time>\d+) (?P<series>\w+)`, TimeFormat: "unix"})
	if e != nil {
		t.Fatal(e)
	}
	for _, kind := range []string{"grouped", "alternate", "unique"} {
		t.Run(kind, func(t *testing.T) {
			var body []byte
			for i := 0; i < 30000; i++ {
				k := i
				if kind == "grouped" {
					k = i / 512
				}
				if kind == "alternate" {
					k = i % 2
				}
				body = fmt.Appendf(body, "%d series%08d record payload\n", 1700000000+i, k)
			}
			h := streamHeader{Version: streamCatalogVersion, ID: "mark1149", Rule: p.rule, Segment: 64 << 20, Block: 64 << 10}
			// Initial mark intentionally backed by a caller-owned slice; the first equal new mark still clones.
			makeIndex := func(fast bool) *streamIndexer {
				seed := []byte("series00000000")
				x := h.indexer(p, 0, streamMark{set: true, time: 1699999999999999, series: seed})
				if fast {
					x.add(body)
					x.finish()
				} else {
					y := (*streamIndex1149)(x)
					y.add(body)
					y.finish()
				}
				clear(seed)
				return x
			}
			a, b := makeIndex(true), makeIndex(false)
			if !bytes.Equal(bytes.Join(a.frames, nil), bytes.Join(b.frames, nil)) || !reflect.DeepEqual(a.mark, b.mark) || !reflect.DeepEqual(a.spans, b.spans) {
				t.Fatal("exact repeated-series state")
			}
			for rot := range 4 {
				for arm := range 2 {
					fast := (rot+arm)%2 == 1
					runtime.GC()
					var b, a runtime.MemStats
					runtime.ReadMemStats(&b)
					cpu := streamCPU1149()
					at := time.Now()
					for range 3 {
						_ = makeIndex(fast)
					}
					elapsed := time.Since(at)
					usedCPU := streamCPU1149() - cpu
					runtime.ReadMemStats(&a)
					t.Logf("streammark1149 control=%s candidate=%t round=%d reps=3 alloc=%d ns=%d cpu=%d", kind, fast, rot, a.TotalAlloc-b.TotalAlloc, elapsed.Nanoseconds(), usedCPU)
				}
			}
		})
	}
}
