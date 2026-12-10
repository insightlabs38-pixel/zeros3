package main

import (
	"bytes"
	"crypto/sha256"
	"os"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func ma897CPU() int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		panic(e)
	}
	return (u.Utime.Sec+u.Stime.Sec)*1000000 + u.Utime.Usec + u.Stime.Usec
}
func TestMA897SQLiteNativeRangeProjection(t *testing.T) {
	for _, name := range []string{"plain4k", "mixed4k", "mixed16k", "mixed64k"} {
		t.Run(name, func(t *testing.T) {
			data, e := os.ReadFile("../data/" + name + ".db")
			mustOK(t, e)
			l := newAuthLab(t)
			l.put("source.db", data)
			root, _, e := l.s.repConstructAt(l.man("source.db"), nil, nil, 0, true)
			mustOK(t, e)
			source := l.s.newRepSource(root.Descs, nil)
			c, e := (&repEnv{Src: source, Limits: repProdLimits}).open(root.Rep)
			mustOK(t, e)
			if c.Rep.Kind != repKindSQLite {
				t.Fatal("not native SQLite")
			}
			p, e := sqliteOf(c)
			mustOK(t, e)
			var split, plain []int
			for k := range p.nodes {
				l0, e := p.loadNode(c, int64(k))
				mustOK(t, e)
				for j, r := range l0 {
					idx := k*p.fanout + j
					if r.split {
						split = append(split, idx)
					} else {
						plain = append(plain, idx)
					}
				}
			}
			source.close()
			if len(plain) == 0 || (name != "plain4k" && len(split) == 0) {
				t.Fatalf("expected physical shapes: plain=%d split=%d", len(plain), len(split))
			}
			d := sha256.Sum256(data)
			mustOK(t, l.s.authPublish(&authRecord{SHA: d, Size: int64(len(data)), Gen: 1, Form: authFormRep, Root: root, Sketch: make([]uint64, 16)}))
			for _, lane := range []string{"short-body", "mixed64"} {
				w := 4096
				if lane == "mixed64" {
					w = 65536
				}
				seeks := make([]int, 16)
				for i := range seeks {
					chosen := plain[(i*7)%len(plain)]
					var offset int
					if len(split) > 0 && lane == "short-body" {
						chosen = split[(i*11)%len(split)]
						offset = 128
					} else if len(split) > 0 && i%2 == 0 {
						chosen = split[(i*11)%len(split)]
						offset = 2
					} else if i%3 == 0 && len(p.nodes) > 1 {
						chosen = p.fanout - 1
						offset = p.pageSize - 16
					}
					seeks[i] = min(len(data)-w, chosen*p.pageSize+offset)
				}
				for r := range 7 {
					for j := range 4 {
						arm := (r + j) % 4
						ma897Mode.Store(int32(arm))
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						before, node0, body0 := l.s.rep.rangeReads.Load(), ma897Nodes.Load(), ma897Bodies.Load()
						cpu, w0 := ma897CPU(), time.Now()
						for _, pos := range seeks {
							data0 := l.read("source.db", byteRange{int64(pos), int64(pos + w - 1)})
							if !bytes.Equal(data0, data[pos:pos+w]) {
								t.Fatal("native SQLite range differs")
							}
						}
						ct, et := ma897CPU()-cpu, time.Since(w0).Microseconds()
						runtime.ReadMemStats(&b)
						n, body := ma897Nodes.Load()-node0, ma897Bodies.Load()-body0
						if l.s.rep.rangeReads.Load()-before != 16 || (n > 0) != (arm&1 != 0) || (arm&2 == 0 && body != 0) || (lane == "short-body" && name != "plain4k" && arm&2 != 0 && body == 0) {
							t.Fatalf("range route counters %d/%d", n, body)
						}
						t.Logf("MA897 name=%s lane=%s r=%d arm=%d pages=%d split=%d ps=%d nodes=%d bodies=%d reads=16 cpu=%d wall=%d B=%d N=%d", name, lane, r, arm, p.pages, len(split), p.pageSize, n, body, ct, et, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
					}
				}
			}
		})
	}
	ma897Mode.Store(0)
}
