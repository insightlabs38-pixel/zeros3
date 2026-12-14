package main

import (
	"bytes"
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestMA3260SamePageHedgeFanOut(t *testing.T) {
	rs, o := df98Store(t, 4<<20)
	size := int64(len(o.data))
	o.holdAt(0)
	defer o.release(0) // finish the original even on an early assertion
	rs.prefetch(df98Key, size, [][2]int64{{0, 2 << 20}})
	select {
	case at := <-o.seen:
		if at != 0 {
			t.Fatal("wrong held request", at)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("prefetch did not reach loopback origin")
	}
	o.mu.Lock()
	o.delay = 75 * time.Millisecond
	o.mu.Unlock()
	// Same demanded 4 KiB within the same remote page in every request.
	off := int64(16)*remotePageBytes + 1024
	const readers = 16
	start := make(chan struct{})
	errs := make(chan error, readers)
	var group sync.WaitGroup
	for range readers {
		group.Add(1)
		go func() {
			defer group.Done()
			<-start
			data := make([]byte, 4096)
			if e := rs.readAt(df98Key, size, data, off, true); e != nil || !bytes.Equal(data, o.data[off:off+int64(len(data))]) {
				errs <- fmt.Errorf("same-page bytes differed at %d: %v", off, e)
			}
		}()
	}
	close(start)
	df98WaitWaits(t, rs, readers)
	for deadline := time.Now().Add(5 * time.Second); rs.stats.HedgeWins.Load() < 2 && time.Now().Before(deadline); {
		time.Sleep(time.Millisecond)
	}
	hedges, wins, n := rs.stats.Hedges.Load(), rs.stats.HedgeWins.Load(), rs.stats.HedgeBytes.Load()
	o.release(0)
	group.Wait()
	close(errs)
	for e := range errs {
		t.Fatal(e)
	}
	if wins < 2 || hedges < wins || n != hedges*remotePageBytes {
		t.Fatalf("same-page sharing witness absent: hedges=%d wins=%d requested_bytes=%d page=%d", hedges, wins, n, remotePageBytes)
	}
	rs.fills.settle()
	df88Quiet(t, rs)
	t.Logf("MA3260 exact same-page readers=%d hedges_before_release=%d wins_before_release=%d hedge_bytes=%d ranged_origin_requests=%d", readers, hedges, wins, n, o.gets.Load())
}
