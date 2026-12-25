package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
)

func streamCPU1150() int64 {
	var x syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &x); e != nil {
		panic(e)
	}
	return int64(x.Utime.Sec+x.Stime.Sec)*1e9 + int64(x.Utime.Usec+x.Stime.Usec)*1000
}
func TestBacklogStreamJSON1150Pair(t *testing.T) {
	data := []string{
		`{"t":1700000000,"s":"a","m":{"t":"1700000001","s":"b"}}`,
		`{"t":0,"s":"","m":{"t":null,"s":true}}`,
		`{"t":"1700000000","s":"a\u263a","m":{"t":1,"s":{"key":"value"}}}`,
		`{"t":1,"t":2,"s":"last","m":{"t":3,"s":[1,2]}}`,
		`{"t":null,"s":"present"}`, `{"s":"missing time"}`, `{"t":2}`, `{"m":null,"t":1,"s":null}`,
		`{"m":{"t":1,"s":null},"t":[1,2],"s":{"k":2}}`,
	}
	paths := []string{"t", "s", "m", "m.t", "m.s", "missing", "m.missing"}
	for _, b := range data {
		for _, tp := range paths {
			for _, sp := range paths {
				x, y := streamJSONPair([]byte(b), strings.Split(tp, "."), strings.Split(sp, "."))
				a := streamJSON([]byte(b), strings.Split(tp, "."))
				var z []byte
				if a != nil {
					z = streamJSON([]byte(b), strings.Split(sp, "."))
				}
				if !reflect.DeepEqual(x, a) || !reflect.DeepEqual(y, z) {
					t.Fatal("exact leaf semantics", tp, sp)
				}
				p, e := newStreamParser(streamRule{Time: tp, Series: sp, TimeFormat: "unix"})
				if e != nil {
					t.Fatal(e)
				}
				m, ok := p.line([]byte(b))
				n, yes := p.line1150Stock([]byte(b))
				if ok != yes || !reflect.DeepEqual(m, n) {
					t.Fatal("parser exact mark", tp, sp)
				}
			}
		}
	}
}
func TestBacklogStreamJSON1150Native(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_1150_ROOT")
	cases := []struct {
		name, path, sha, tp, sp string
		zip                     bool
	}{
		{"actual-tenant-chunk-metadata", "weightedplace1036-study/chunks-ho-tenants.jsonl.gz", "7022e204078aa0db9140b262fff68b70005169c0a5408d7b2fe90ce64c9f38dd", "v", "b", true},
		{"actual-branch-chunk-metadata", "weightedplace1036-study/chunks-ho-branches.jsonl.gz", "c0032a3b39ffd706820c8d19a0c6bc08a5687fe6e24f3220e59aef385af6bfeb", "v", "b", true},
		{"actual-lifetime-trace", "lifetime1035-study/derived/trace.jsonl", "4c1f796e425b46ab75f1df19c58676a2f0a1a98d3ca7b0f2be3cfd03db63a09b", "t", "step", false},
	}
	for _, c := range cases {
		for _, nested := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/nested=%t", c.name, nested), func(t *testing.T) {
				data, e := os.ReadFile(filepath.Join(root, c.path))
				if e != nil || fmt.Sprintf("%x", sha256.Sum256(data)) != c.sha {
					t.Fatal("source", e)
				}
				if c.zip {
					r, e := gzip.NewReader(bytes.NewReader(data))
					if e != nil {
						t.Fatal(e)
					}
					data, e = io.ReadAll(r)
					ce := r.Close()
					if e != nil || ce != nil {
						t.Fatal(e, ce)
					}
				}
				tp, sp := c.tp, c.sp
				if nested {
					var wrap []byte
					for _, l := range bytes.Split(data, []byte("\n")) {
						if len(l) > 0 {
							wrap = append(wrap, []byte(`{"event":`)...)
							wrap = append(wrap, l...)
							wrap = append(wrap, '}', '\n')
						}
					}
					data = wrap
					tp, sp = "event."+tp, "event."+sp
				}
				p, e := newStreamParser(streamRule{Time: tp, Series: sp, TimeFormat: "unix"})
				if e != nil {
					t.Fatal(e)
				}
				lines := bytes.Split(data, []byte("\n"))
				valid := 0
				for _, l := range lines {
					if len(l) == 0 {
						continue
					}
					x, ok := p.line(l)
					y, yes := p.line1150Stock(l)
					if ok != yes || !reflect.DeepEqual(x, y) {
						t.Fatal("actual exact mark")
					}
					if ok {
						valid++
					}
				}
				if valid == 0 {
					t.Fatal("no valid actual records")
				}
				h := streamHeader{Version: streamCatalogVersion, ID: "json1150", Rule: p.rule, Segment: 64 << 20, Block: 64 << 10}
				if e = h.check(); e != nil {
					t.Fatal(e)
				}
				run := func(fast bool) *streamIndexer {
					x := h.indexer(p, 0, streamMark{})
					if fast {
						x.add(data)
						x.finish()
					} else {
						y := (*streamIndex1150)(x)
						y.add(data)
						y.finish()
					}
					return x
				}
				a, b := run(true), run(false)
				if !bytes.Equal(bytes.Join(a.frames, nil), bytes.Join(b.frames, nil)) || a.chain != b.chain || !reflect.DeepEqual(a.mark, b.mark) || !reflect.DeepEqual(a.spans, b.spans) || a.records != b.records {
					t.Fatal("exact native index")
				}
				blocks, _, done, link, _, e := streamFrames(bytes.Join(a.frames, nil), h.chain(0), -1)
				if e != nil || done != int64(len(data)) || link != a.chain {
					t.Fatal("native index chain", e)
				}
				for _, b := range blocks {
					if sha256.Sum256(data[b.off:b.off+b.size]) != b.sum {
						t.Fatal("native block digest")
					}
				}
				if os.Getenv("ZEROS3_BACKLOG_RACE_CORRECTNESS_ONLY") != "" {
					return
				}
				for rot := range 4 {
					for arm := range 2 {
						fast := (rot+arm)%2 == 1
						runtime.GC()
						var b, a runtime.MemStats
						runtime.ReadMemStats(&b)
						cpu := streamCPU1150()
						at := time.Now()
						for range 3 {
							_ = run(fast)
						}
						wall := time.Since(at)
						used := streamCPU1150() - cpu
						runtime.ReadMemStats(&a)
						t.Logf("streamjson1150 native=%s nested=%t candidate=%t round=%d records=%d reps=3 alloc=%d ns=%d cpu=%d", c.name, nested, fast, rot, valid, a.TotalAlloc-b.TotalAlloc, wall.Nanoseconds(), used)
					}
				}
			})
		}
	}
}
