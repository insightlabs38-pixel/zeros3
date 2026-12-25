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

func streamCPU1155() int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		panic(e)
	}
	return int64(u.Utime.Sec+u.Stime.Sec)*1e9 + int64(u.Utime.Usec+u.Stime.Usec)*1000
}
func TestBacklogStreamMulti1155Exact(t *testing.T) {
	rng := rand.New(rand.NewPCG(1155, 1))
	for i := range 240 {
		n := rng.IntN(1024)
		if i%29 == 0 {
			n = 4096
		}
		keys := make([]uint64, n)
		for j := range keys {
			keys[j] = rng.Uint64()
		}
		slices.Sort(keys)
		keys = slices.Compact(keys)
		s, ok := newStreamSet(keys, n*2+1)
		if !ok {
			t.Fatal("valid set")
		}
		for _, w := range []int{0, 1, 2, 8, 64, 256} {
			q := make([]uint64, w)
			for j := range q {
				q[j] = rng.Uint64()
			}
			for j := range 4 {
				if j > 0 && len(keys) > 0 && len(q) > 0 {
					q[len(q)-1] = keys[rng.IntN(len(keys))]
					if len(q) > 1 {
						q[0] = q[len(q)-1]
					}
				}
				want := slices.ContainsFunc(q, s.has)
				slices.Sort(q)
				if s.hasAny(q) != want {
					t.Fatal("exact set union")
				}
			}
		}
	}
	if os.Getenv("ZEROS3_BACKLOG_RACE_CORRECTNESS_ONLY") != "" {
		return
	}
	for _, n := range []int{32, 256, 4096} {
		k := make([]uint64, n)
		for i := range k {
			k[i] = rng.Uint64()
		}
		slices.Sort(k)
		k = slices.Compact(k)
		s, ok := newStreamSet(k, n*2)
		if !ok {
			t.Fatal("known set")
		}
		for _, w := range []int{1, 8, 64} {
			var qs [][]uint64
			for range 128 {
				q := make([]uint64, w)
				for i := range q {
					q[i] = rng.Uint64()
				}
				slices.Sort(q)
				qs = append(qs, q)
			}
			for rot := range 4 {
				for arm := range 2 {
					fast := (rot+arm)%2 == 1
					runtime.GC()
					var b, a runtime.MemStats
					runtime.ReadMemStats(&b)
					cpu := streamCPU1155()
					at := time.Now()
					yes := 0
					for range 2 {
						for _, q := range qs {
							var ok bool
							if fast {
								ok = s.hasAny(q)
							} else {
								ok = slices.ContainsFunc(q, s.has)
							}
							if ok {
								yes++
							}
						}
					}
					elapsed := time.Since(at)
					used := streamCPU1155() - cpu
					runtime.ReadMemStats(&a)
					t.Logf("streammulti1155 kernel=%d labels=%d candidate=%t round=%d reps=256 ns=%d cpu=%d alloc=%d yes=%d", n, w, fast, rot, elapsed.Nanoseconds(), used, a.TotalAlloc-b.TotalAlloc, yes)
				}
			}
		}
	}
}
func TestBacklogStreamMulti1155Native(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_1155_ROOT")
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
			labels := map[string]bool{}
			var times []int64
			for _, l := range bytes.Split(body, []byte("\n")) {
				if m, ok := p.line(l); ok {
					labels[string(m.series)] = true
					times = append(times, m.time)
				}
			}
			if len(labels) == 0 || len(times) == 0 {
				t.Fatal("native records")
			}
			var series []string
			for k := range labels {
				series = append(series, k)
			}
			slices.Sort(series)
			slices.Sort(times)
			for _, bs := range []int64{1024, 16384, 65536} {
				h := streamHeader{Version: streamCatalogVersion, ID: "multi1155", Rule: c.rule, Segment: 64 << 20, Block: bs}
				x := h.indexer(p, 0, streamMark{})
				x.add(body)
				x.finish()
				blocks, _, done, link, _, e := streamFrames(bytes.Join(x.frames, nil), h.chain(0), -1)
				if e != nil || done != int64(len(body)) || link != x.chain {
					t.Fatal("native chain", e)
				}
				for _, b := range blocks {
					if sha256.Sum256(body[b.off:b.off+b.size]) != b.sum {
						t.Fatal("native block proof")
					}
				}
				for _, ranges := range []bool{false, true} {
					cli := &streamClient{ranges: ranges}
					for _, w := range []int{0, 1, 8, 32, 128} {
						absent := make([]string, w)
						for i := range absent {
							absent[i] = fmt.Sprintf("reference-absent-%d", i)
							if labels[absent[i]] {
								t.Fatal("unexpected identity")
							}
						}
						present := slices.Clone(absent)
						for i := range present {
							if i%2 == 0 {
								present[i] = series[i%len(series)]
							}
						}
						from, to := times[len(times)/4], times[len(times)*3/4]
						qs := []StreamQuery{{Series: absent}, {Series: present}, {Series: present, From: &from, To: &to}}
						for _, q := range qs {
							a, b := cli.pieces(nil, 0, blocks, &q), cli.pieces1155Stock(nil, 0, blocks, &q)
							if !reflect.DeepEqual(a, b) {
								t.Fatal("native exact piece selection", bs, ranges, w)
							}
						}
						if !ranges || w == 0 || os.Getenv("ZEROS3_BACKLOG_RACE_CORRECTNESS_ONLY") != "" {
							continue
						}
						for rot := range 4 {
							for arm := range 2 {
								fast := (rot+arm)%2 == 1
								runtime.GC()
								var b, a runtime.MemStats
								runtime.ReadMemStats(&b)
								cpu := streamCPU1155()
								at := time.Now()
								var pieces int
								for range 64 {
									for _, q := range qs {
										if fast {
											pieces += len(cli.pieces(nil, 0, blocks, &q))
										} else {
											pieces += len(cli.pieces1155Stock(nil, 0, blocks, &q))
										}
									}
								}
								elapsed := time.Since(at)
								used := streamCPU1155() - cpu
								runtime.ReadMemStats(&a)
								t.Logf("streammulti1155 native=%s block=%d labels=%d candidate=%t round=%d reps=192 alloc=%d ns=%d cpu=%d pieces=%d", c.name, bs, w, fast, rot, a.TotalAlloc-b.TotalAlloc, elapsed.Nanoseconds(), used, pieces)
							}
						}
					}
				}
			}
		})
	}
}
