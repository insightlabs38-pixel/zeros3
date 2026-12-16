package main

import (
	"bytes"
	"testing"
)

func ma4258Replay(t *testing.T, l *repLab, file string, raw []byte, width int32, signed func(string, int, int) []byte, old, next map[string]ma4230ReadMeta, arrow ma4246Record) {
	t.Helper()
	plans := []struct {
		name string
		q    [][2]int64
	}{
		{"arrow", arrow.Source}, {"duck-old", old[file+"/default"].Source}, {"duck-new", next[file+"/default"].Source},
		{"duck-off", next[file+"/prefetch-off"].Source},
	}
	for _, p := range plans {
		if len(p.q) != 2 {
			t.Fatal("invalid observed read pair", p.name)
		}
		for _, budget := range []int64{0, repReadCacheBytes} {
			l.s.rep.rc.Store(newRepReadCache(budget))
			before := l.s.rep.rangeReads.Load()
			var bytesRead, chunks [2]int64
			func() {
				var step int
				repSourceObserver = func(st repReadStats, _ repCodecTrace) { bytesRead[step] += st.StoredBytes; chunks[step] += st.Chunks }
				defer func() { repSourceObserver = nil }()
				for i, x := range p.q {
					step = i
					o, n := x[0], x[1]
					if o < 0 || n <= 0 || n > int64(len(raw))-o {
						t.Fatal("invalid observed range", p.name, x)
					}
					_, _, got, e := l.s.GetObjectRange("b", file, byteRange{o, o + n - 1})
					mustOK(t, e)
					if !bytes.Equal(got, raw[o:o+n]) {
						t.Fatal("native joint bytes differ", p.name, x)
					}
				}
			}()
			if l.s.rep.rangeReads.Load()-before != 2 {
				t.Fatal("lost typed route")
			}
			t.Logf("MA4258 pair fixture=%s layout=%d client=%s budget=%d stored=%d chunks=%d", file, width, p.name, budget, bytesRead[0]+bytesRead[1], chunks[0]+chunks[1])
		}
	}
	for _, p := range plans {
		for _, budget := range []int64{0, repReadCacheBytes} {
			l.s.rep.rc.Store(newRepReadCache(budget))
			for _, x := range p.q {
				o, n := x[0], x[1]
				if !bytes.Equal(signed(file, int(o), int(n)), raw[o:o+n]) {
					t.Fatal("signed joint bytes differ", p.name, x)
				}
			}
		}
	}
}
