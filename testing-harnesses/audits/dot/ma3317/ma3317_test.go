package main

import (
	"bytes"
	"os"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestMA3317SignedTransferScratch(t *testing.T) {
	defer ma3317Borrow.Store(false)
	defer ma3317RightSize.Store(false)
	src, want, destination := df99Chains(t, 36)
	rounds := 3
	if os.Getenv("MA3317_SHORT_LANE") == "1" {
		rounds = 1
	}
	var stock syncStats
	for round := range rounds {
		for arm := range 5 {
			ma3317Borrow.Store(arm == 1 || arm == 3)
			ma3317RightSize.Store(arm == 2 || arm == 3)
			dst := destination(true)
			versions := map[string]int{}
			for k := range want {
				versions[k] = df88Versions(dst.s, k)
			}
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			ma3317Spool.Store(0)
			ma3317FrameCalls.Store(0)
			ma3317FrameBytes.Store(0)
			now := time.Now()
			res, batches, attempts := df99Replicate(t, src, dst, 32, nil, nil)
			dur := time.Since(now)
			runtime.ReadMemStats(&b)
			calls, buffer := ma3317FrameCalls.Load(), ma3317FrameBytes.Load()
			if !res.OK() || res.Replicated != len(want) || len(attempts) == 0 ||
				!slices.IsSorted(attempts) || calls == 0 || ma3317Spool.Load() == 0 || int(calls) != batches {
				t.Fatal("expected real authority exports and batched imports", res, calls, batches)
			}
			if ma3317RightSize.Load() && buffer >= calls*authImportBatchFrame ||
				!ma3317RightSize.Load() && buffer != calls*authImportBatchFrame {
				t.Fatal("signing allocation unchanged in wrong arm", arm, buffer, calls)
			}
			if round == 0 && arm == 0 {
				stock = res.Stats
			} else if res.Stats != stock {
				t.Fatal("transfer or outcomes changed", arm, res.Stats, stock)
			}
			for k, w := range want {
				_, got, e := dst.s.GetObject("b", k)
				mustOK(t, e)
				if !bytes.Equal(got, w) || df88Versions(dst.s, k) != versions[k]+1 {
					t.Fatal("changed bytes or versions", k)
				}
			}
			t.Logf("MA3317 exact round=%d arm=%d versions=%d spools=%d blocks=%d block_bytes=%d elapsed_ns=%d alloc=%d mallocs=%d",
				round, arm, len(want), ma3317Spool.Load(), calls, buffer, dur.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
			mustOK(t, dst.s.Close())
		}
	}
}
