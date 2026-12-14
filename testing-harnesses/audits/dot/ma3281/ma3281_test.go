package main

import (
	"fmt"
	"testing"
	"time"
)

func TestMA3281ReadyRelayExact(t *testing.T) {
	ma3281OneReady.Store(true)
	defer ma3281OneReady.Store(false)
	t.Run("same range and failed alternate", TestMA3266OneFlightPerExactPage)
	t.Run("closing disjoint and owner wins", TestMA3266DisjointAndCloseControls)
	t.Run("prefetch owner", TestDF98HedgeServesBuriedPage)
	t.Run("disabled on store close", TestDF98NoHedgeWhileClosing)
}
func BenchmarkMA3281DeniedHedge(b *testing.B) {
	defer ma3281OneReady.Store(false)
	for _, n := range []int{0, 1, 2, 4} {
		for arm := range 3 {
			b.Run(fmt.Sprintf("%d/arm%d", n, arm), func(b *testing.B) {
				r := newRemoteStore(remoteConfig{})
				defer r.close()
				r.link.rtt = .005
				r.hedging.Store(int64(max(1, remoteDemandSlots)))
				var pages []*remotePage
				run := &remoteRun{first: 0, sent: time.Now().Add(-time.Second)}
				for i := range n {
					p := &remotePage{k: remotePageKey{key: "none", idx: int64(i)}, ready: make(chan struct{})}
					p.run.Store(run)
					pages = append(pages, p)
				}
				ma3281OneReady.Store(arm == 1)
				b.ReportAllocs()
				b.ResetTimer()
				for range b.N {
					if v, _ := r.hedge("none", 1<<20, pages); v != nil {
						b.Fatal("unexpected alternate bytes")
					}
				}
				b.StopTimer()
				if r.stats.Hedges.Load() != 0 {
					b.Fatal("fixture reached the network")
				}
			})
		}
	}
}
