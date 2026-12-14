package main

import (
	"fmt"
	"slices"
	"testing"
	"time"
)

func ma3290Pages(pattern string) []*remotePage {
	p := make([]*remotePage, 4)
	run := &remoteRun{sent: time.Now().Add(-time.Hour)}
	for i := range p {
		v := &remotePage{k: remotePageKey{key: "none", idx: int64(i)}, ready: make(chan struct{})}
		v.run.Store(run)
		p[i] = v
		if pattern == "single" && i != 0 || pattern == "tucked" && i != 2 || pattern == "holes" && (i == 1 || i == 3) {
			close(v.ready)
		}
	}
	return p
}
func TestMA3290PageSliceNeverMutated(t *testing.T) {
	ma3281OneReady.Store(true)
	ma3290Borrow.Store(true)
	defer ma3281OneReady.Store(false)
	defer ma3290Borrow.Store(false)
	for _, shape := range []string{"single", "tucked", "holes", "all"} {
		r := newRemoteStore(remoteConfig{})
		r.link.rtt = .004
		r.hedging.Store(int64(max(1, remoteDemandSlots)))
		p := ma3290Pages(shape)
		expect := slices.Clone(p)
		for range 10 {
			data, _ := r.hedge("none", 1<<20, p)
			if data != nil || !slices.Equal(p, expect) || r.stats.Hedges.Load() != 0 {
				t.Fatal("denial mutated request", shape)
			}
		}
		r.close()
	}
	t.Run("exact and shutdown", TestMA3281ReadyRelayExact)
	t.Log("MA3290 exact source slice and original ready contracts")
}
func BenchmarkMA3290PendingBorrow(b *testing.B) {
	ma3281OneReady.Store(true)
	defer ma3281OneReady.Store(false)
	defer ma3290Borrow.Store(false)
	for _, shape := range []string{"single", "tucked", "holes", "all"} {
		for arm := range 3 {
			b.Run(fmt.Sprintf("%s/arm%d", shape, arm), func(b *testing.B) {
				r := newRemoteStore(remoteConfig{})
				defer r.close()
				r.link.rtt = .004
				r.hedging.Store(int64(max(1, remoteDemandSlots)))
				p := ma3290Pages(shape)
				ma3290Borrow.Store(arm == 1)
				b.ReportAllocs()
				b.ResetTimer()
				for range b.N {
					data, _ := r.hedge("none", 1<<20, p)
					if data != nil {
						b.Fatal("unexpected hedge")
					}
				}
				b.StopTimer()
				if r.stats.Hedges.Load() != 0 {
					b.Fatal("hit origin")
				}
			})
		}
	}
}
