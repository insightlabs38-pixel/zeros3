package main

import (
	"fmt"
	"testing"
	"time"
)

func TestLR87OrdinaryMaintenance(t *testing.T) {
	for _, cap := range []int64{1, 2, 4} {
		lr87Force.Store(cap)
		for _, tc := range []struct {
			name string
			fn   func(*testing.T)
		}{
			{"multisource-repack", TestRepack_LiveDataSpanningPacksAndMultipleOutputs},
			{"parallel-repack", TestP3_RepackPipelineWritesIdenticalPacks},
			{"warm-and-hot-rebalance", TestTierRebalance_MixedPacksAreRewritten},
			{"remote-stage", TestMA143RemoteStageSource},
		} {
			t.Run(fmt.Sprintf("%d-%s", cap, tc.name), func(t *testing.T) {
				tier142Opens.Store(0)
				lr87HandleRequests.Store(0)
				lr87HandleOpens.Store(0)
				tier142Tracing.Store(true)
				defer tier142Tracing.Store(false)
				t0 := time.Now()
				tc.fn(t)
				fmt.Printf("ORD87\t%d\t%s\t%d\t%d\t%d\t%d\n", cap, tc.name, lr87HandleRequests.Load(), lr87HandleOpens.Load(), tier142Opens.Load(), time.Since(t0).Microseconds())
			})
		}
	}
	lr87Force.Store(0)
}
