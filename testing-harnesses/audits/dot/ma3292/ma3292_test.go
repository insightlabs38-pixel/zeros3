package main

import (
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
func TestMA3292OriginalSlice(t *testing.T) {
	for _, shape := range []string{"singleton", "single", "tucked", "holes", "all"} {
		r := newRemoteStore(remoteConfig{})
		r.link.rtt = .004
		r.hedging.Store(int64(max(1, remoteDemandSlots)))
		p := ma3290Pages(shape)
		if shape == "singleton" {
			p = p[:1]
		}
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
	t.Log("MA3292 exact old page slice")
}
