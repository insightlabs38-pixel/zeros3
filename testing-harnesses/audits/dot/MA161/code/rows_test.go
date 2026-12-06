package main

import (
	"fmt"
	"maps"
	"runtime"
	"testing"
	"time"
)

type pageCase161 struct {
	payload, first, next []byte
	hist                 bool
}

func TestMA161CountRuns(t *testing.T) {
	type algo struct {
		name string
		run  func([]byte, []byte, []byte, bool, []string, *pageScratch159, map[string]int) (int, error)
	}
	modes := []algo{{"base", rowsbase161}, {"last", rowslast161}, {"batch", rowsbatch161}}
	for _, panel := range []struct {
		name    string
		n, b, h int
	}{
		{"one-bucket", 60000, 1, 0}, {"mixed", 60000, 96, 5}, {"many-small", 9000, 9000, 0}, {"history-heavy", 12000, 12, 18},
	} {
		g, verify, _, _ := genFixture159(t, panel.n, panel.b, panel.h)
		if e := verify(); e != nil {
			t.Fatal(e)
		}
		a, b := g.tables()
		var pages []pageCase161
		for _, tb := range []*nsTable{a, b} {
			for i := range tb.pages() {
				p, e := tb.readPage(i, nil)
				if e != nil {
					t.Fatal(e)
				}
				f := tb.firstKey(i)
				var n []byte
				if i+1 < tb.pages() {
					n = tb.firstKey(i + 1)
				}
				pages = append(pages, pageCase161{p, f, n, tb.hist})
			}
		}
		for rep := range 7 {
			data := make([]map[string]int, len(modes))
			var counts [3][2]int
			for j := range modes {
				ix := (j + rep) % len(modes)
				m := modes[ix]
				var a, b runtime.MemStats
				runtime.GC()
				runtime.ReadMemStats(&a)
				now := time.Now()
				counts161 := map[string]int{}
				var sc pageScratch159
				for _, q := range pages {
					n, e := m.run(q.payload, q.first, q.next, q.hist, g.strs, &sc, counts161)
					if e != nil {
						t.Fatal(e)
					}
					counts[ix][btoi(q.hist)] += n
				}
				ns := time.Since(now).Nanoseconds()
				runtime.ReadMemStats(&b)
				data[ix] = counts161
				fmt.Printf("MA161ROWS %s %d %s %d %d %d %d\n", panel.name, rep, m.name, ns, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, len(counts161))
			}
			for i := range modes {
				if !maps.Equal(data[0], data[i]) || counts[0] != counts[i] {
					t.Fatal("bucket counts or row totals changed")
				}
			}
		}
	}
}
