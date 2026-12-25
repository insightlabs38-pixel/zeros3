package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

func streamCPU1154() int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		panic(e)
	}
	return int64(u.Utime.Sec+u.Stime.Sec)*1e9 + int64(u.Utime.Usec+u.Stime.Usec)*1000
}
func TestBacklogStreamGolombRead1154Exact(t *testing.T) {
	rng := rand.New(rand.NewPCG(1154, 1))
	for n := range 384 {
		count := rng.IntN(1024)
		if n%37 == 0 {
			count = 4096
		}
		keys := make([]uint64, count)
		for i := range keys {
			keys[i] = rng.Uint64()
		}
		if count > 1 {
			keys[0] = 0
			keys[1] = ^uint64(0)
		}
		slices.Sort(keys)
		keys = slices.Compact(keys)
		for _, cap := range []int{count / 2, count, count*2 + 1} {
			set, ok := newStreamSet(keys, cap)
			if !ok {
				continue
			}
			for i := range min(32, len(keys)) {
				k := keys[i*len(keys)/min(32, len(keys))]
				if !set.has(k) || set.has(k) != set.has1154Stock(k) {
					t.Fatal("member parity")
				}
			}
			for range 64 {
				k := rng.Uint64()
				if set.has(k) != set.has1154Stock(k) {
					t.Fatal("query parity")
				}
			}
		}
	}
	if os.Getenv("ZEROS3_BACKLOG_RACE_CORRECTNESS_ONLY") != "" {
		return
	}
	for _, n := range []int{32, 256, 1024, 4096} {
		keys := make([]uint64, n)
		for i := range keys {
			keys[i] = rng.Uint64()
		}
		slices.Sort(keys)
		keys = slices.Compact(keys)
		set, ok := newStreamSet(keys, n*2)
		if !ok {
			t.Fatal("known set")
		}
		queries := make([]uint64, 512)
		for i := range queries {
			if i%2 == 0 {
				queries[i] = keys[rng.IntN(len(keys))]
			} else {
				queries[i] = rng.Uint64()
			}
		}
		for rot := range 4 {
			for arm := range 2 {
				fast := (rot+arm)%2 == 1
				runtime.GC()
				var b, a runtime.MemStats
				runtime.ReadMemStats(&b)
				cpu := streamCPU1154()
				at := time.Now()
				cnt := 0
				for range 8 {
					for _, k := range queries {
						var yes bool
						if fast {
							yes = set.has(k)
						} else {
							yes = set.has1154Stock(k)
						}
						if yes {
							cnt++
						}
					}
				}
				elapsed := time.Since(at)
				used := streamCPU1154() - cpu
				runtime.ReadMemStats(&a)
				t.Logf("streamgolombread1154 kernel=%d candidate=%t round=%d queries=%d alloc=%d ns=%d cpu=%d yes=%d", n, fast, rot, 8*len(queries), a.TotalAlloc-b.TotalAlloc, elapsed.Nanoseconds(), used, cnt)
			}
		}
	}
}
func TestBacklogStreamGolombRead1154Native(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_1154_ROOT")
	cases := []struct {
		name, path, sum string
		rule            streamRule
	}{
		{"HDFS", "data/HDFS_2k.log", "7c967000980c086ed55fa6544ba4f05fe66d44622795e890c68caf8bbb635035", streamRule{Match: `^(?P<time>\d{6} \d{6}).*?\b(?P<series>blk_[-]?\d+)`, TimeFormat: "060102 150405"}},
		{"BGL", "hold-data/BGL_2k.log", "2a819ea540909db682005c9cf948387a40729b5c2e9f19d430e29ce704825496", streamRule{Match: `^\S+ (?P<time>\d+) \S+ (?P<series>\S+)`, TimeFormat: "unix"}},
		{"Spark", "hold-data/Spark_2k.log", "2e8b9a37fc5c238253e0b8e18a8bd5e489671def91767ae1192d28c8e1f95901", streamRule{Match: `^(?P<time>\d{2}/\d{2}/\d{2} \d{2}:\d{2}:\d{2}) \S+ (?P<series>[^:]+):`, TimeFormat: "06/01/02 15:04:05"}},
		{"Hadoop", "hold-data/Hadoop_2k.log", "9ecaeb807d50d5fb5a20982ea66f1c8d32545259a51ce7456c1ab78db0509732", streamRule{Match: `^(?P<time>\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2},\d+) \S+ \[[^\]]+\] (?P<series>[^:]+):`, TimeFormat: "2006-01-02 15:04:05,000"}},
		{"Zookeeper", "hold-data/Zookeeper_2k.log", "e40e0af5ef9eb6e4097200f260b9d1f626b3676f861a432e87977242e75543d8", streamRule{Match: `^(?P<time>\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2},\d+) - \S+ +\[(?P<series>[^@]+)@\d+\]`, TimeFormat: "2006-01-02 15:04:05,000"}}}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			body, e := os.ReadFile(filepath.Join(root, "f49-measure", c.path))
			if e != nil || fmt.Sprintf("%x", sha256.Sum256(body)) != c.sum {
				t.Fatal("source", e)
			}
			p, e := newStreamParser(c.rule)
			if e != nil {
				t.Fatal(e)
			}
			labels := map[uint64]bool{}
			for _, line := range bytes.Split(body, []byte("\n")) {
				m, ok := p.line(line)
				if ok {
					labels[streamHash(m.series)] = true
				}
			}
			var queries []uint64
			for k := range labels {
				queries = append(queries, k)
			}
			slices.Sort(queries)
			rng := rand.New(rand.NewPCG(1154, 2))
			for range 128 {
				queries = append(queries, rng.Uint64())
			}
			rng.Shuffle(len(queries), func(i, j int) { queries[i], queries[j] = queries[j], queries[i] })
			for _, bs := range []int64{1024, 16384, 65536} {
				h := streamHeader{Version: streamCatalogVersion, ID: "golombread1154", Rule: c.rule, Segment: 64 << 20, Block: bs}
				x := h.indexer(p, 0, streamMark{})
				x.add(body)
				x.finish()
				blocks, _, done, link, _, e := streamFrames(bytes.Join(x.frames, nil), h.chain(0), -1)
				if e != nil || done != int64(len(body)) || link != x.chain {
					t.Fatal("native chain", e)
				}
				var sets []streamSet
				for _, b := range blocks {
					if sha256.Sum256(body[b.off:b.off+b.size]) != b.sum {
						t.Fatal("native record proof")
					}
					if !b.any {
						sets = append(sets, b.set)
					}
				}
				for _, set := range sets {
					for _, q := range queries {
						if set.has(q) != set.has1154Stock(q) {
							t.Fatal("actual exact query candidate")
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
						var b, a runtime.MemStats
						runtime.ReadMemStats(&b)
						cpu := streamCPU1154()
						at := time.Now()
						yes := 0
						for range 4 {
							for _, set := range sets {
								for _, q := range queries {
									var k bool
									if fast {
										k = set.has(q)
									} else {
										k = set.has1154Stock(q)
									}
									if k {
										yes++
									}
								}
							}
						}
						elapsed := time.Since(at)
						used := streamCPU1154() - cpu
						runtime.ReadMemStats(&a)
						t.Logf("streamgolombread1154 native=%s block=%d sets=%d candidate=%t round=%d queries=%d ns=%d cpu=%d alloc=%d yes=%d", c.name, bs, len(sets), fast, rot, 4*len(sets)*len(queries), elapsed.Nanoseconds(), used, a.TotalAlloc-b.TotalAlloc, yes)
					}
				}
			}
		})
	}
}
