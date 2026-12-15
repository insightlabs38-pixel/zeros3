package main

import (
	"bytes"
	"fmt"
	"slices"
	"testing"
	"time"
)

var ma3830Mode int

func TestMA3830RemoteTailOnly(t *testing.T) {
	oldRD, oldHedge, oldA := remoteReadahead, remoteHedge, remoteAdaptive
	oldMem := remoteCacheBytes
	remoteReadahead, remoteHedge, remoteAdaptive = false, false, false
	remoteCacheBytes = 2 << 20
	defer func() {
		remoteReadahead, remoteHedge, remoteAdaptive = oldRD, oldHedge, oldA
		remoteCacheBytes = oldMem
		ma3830Mode = 0
	}()
	page := remotePageBytes
	sz := int64(5 << 20)
	if page != 16<<10 || remoteGapBytes != 256<<10 {
		t.Fatal("fixture geometry changed")
	}
	big := [2]int64{0, 2 << 20}
	far := [2]int64{3 << 20, (3 << 20) + page}
	little := [2]int64{4 << 20, (4 << 20) + 2*page}
	cases := []struct {
		name             string
		plan, reads      [][2]int64
		expectedPrefetch [3]int64
		warm             bool
	}{
		{"wide", [][2]int64{big}, [][2]int64{big}, [3]int64{0, 0, 0}, false},
		{"late-sparse", [][2]int64{big, far, little}, [][2]int64{little, far}, [3]int64{0, 3, 1}, false},
		{"head-only", [][2]int64{big}, [][2]int64{{0, page}}, [3]int64{0, 0, 0}, false},
		{"incorrect-tail-prediction", [][2]int64{big, far, little}, [][2]int64{{0, page}}, [3]int64{0, 3, 1}, false},
		{"ordinary", [][2]int64{far, little}, [][2]int64{far, little}, [3]int64{3, 3, 3}, false},
		{"late-sparse-warm", [][2]int64{big, far, little}, [][2]int64{little, far}, [3]int64{0, 1, 1}, true},
	}
	for _, c := range cases {
		for mode := range 3 {
			t.Run(fmt.Sprintf("%s-%d", c.name, mode), func(t *testing.T) {
				ma3830Mode = mode
				r, o := df88RemoteStore(t, int(sz), "")
				demand := func(x [2]int64) {
					got := make([]byte, x[1]-x[0])
					mustOK(t, r.readAt(df88Key, sz, got, x[0], true))
					if !bytes.Equal(got, o.data[x[0]:x[1]]) {
						t.Fatal("range bytes differ")
					}
				}
				if c.warm {
					demand(little)
				}
				g0, w0 := o.gets.Load(), r.stats.GetBytes.Load()
				start := time.Now()
				r.prefetch(df88Key, sz, slices.Clone(c.plan))
				r.fills.settle()
				g1, w1 := o.gets.Load(), r.stats.GetBytes.Load()
				if pg := r.stats.PrefetchPages.Load(); pg != c.expectedPrefetch[mode] {
					t.Fatalf("prefetch owned %d want %d", pg, c.expectedPrefetch[mode])
				}
				if r.ahead.Load() != 0 {
					t.Fatal("prefetch leaked budget")
				}
				for _, x := range c.reads {
					demand(x)
				}
				total := time.Since(start)
				r.close()
				df88Quiet(t, r)
				t.Logf("MA3830 wire shape=%s arm=%d early_gets=%d early_bytes=%d demand_gets=%d demand_bytes=%d total_ns=%d", c.name, mode, g1-g0, w1-w0, o.gets.Load()-g1, r.stats.GetBytes.Load()-w1, total.Nanoseconds())
			})
		}
	}
	t.Log("MA3830 exact: cached native client wire, all eighteen demand lanes and drain")
}
