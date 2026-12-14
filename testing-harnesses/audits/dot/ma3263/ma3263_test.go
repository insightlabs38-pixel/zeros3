package main

import (
	"bytes"
	"fmt"
	"testing"
	"time"
)

func ma3263WaitFor(t *testing.T, check func() bool) {
	t.Helper()
	for until := time.Now().Add(5 * time.Second); !check(); time.Sleep(time.Millisecond) {
		if time.Now().After(until) {
			t.Fatal("timed out waiting for hedge state")
		}
	}
}
func TestMA3263OneFlightPerExactPage(t *testing.T) {
	ma3263Share.Store(true)
	defer ma3263Share.Store(false)
	for _, fail := range []bool{false, true} {
		t.Run(fmt.Sprint(fail), func(t *testing.T) {
			ma3263Joined.Store(0)
			r, o := df98Store(t, 4<<20)
			size := int64(len(o.data))
			page := int64(16) * remotePageBytes
			off := page + 1024
			o.holdAt(0)
			o.holdAt(page)
			defer o.release(0)
			defer o.release(page)
			r.prefetch(df98Key, size, [][2]int64{{0, 2 << 20}})
			select {
			case p := <-o.seen:
				if p != 0 {
					t.Fatal("unexpected prefetch", p)
				}
			case <-time.After(5 * time.Second):
				t.Fatal("origin not reached")
			}
			o.mu.Lock()
			o.fail = fail
			o.mu.Unlock()
			const readers = 16
			done := make(chan error, readers)
			for range readers {
				go func() {
					out := make([]byte, 4096)
					e := r.readAt(df98Key, size, out, off, true)
					if e != nil || !bytes.Equal(out, o.data[off:off+int64(len(out))]) {
						done <- fmt.Errorf("demand result differs: %v", e)
						return
					}
					done <- nil
				}()
			}
			df98WaitWaits(t, r, readers)
			ma3263WaitFor(t, func() bool { return ma3263Joined.Load() == readers-1 && r.stats.Hedges.Load() == 1 })
			select {
			case p := <-o.seen:
				if p != page {
					t.Fatal("wrong hedge range", p)
				}
			case <-time.After(5 * time.Second):
				t.Fatal("hedge not reached")
			}
			o.release(page)
			if fail {
				// No successful result is expected until the original fill publishes.
				ma3263WaitFor(t, func() bool { return r.hedging.Load() == 0 })
				select {
				case e := <-done:
					t.Fatalf("failed hedge escaped instead of waiting for the owner: %v", e)
				case <-time.After(20 * time.Millisecond):
				}
				o.release(0)
			}
			for range readers {
				select {
				case e := <-done:
					mustOK(t, e)
				case <-time.After(5 * time.Second):
					t.Fatal("joined reader stuck")
				}
			}
			if !fail && r.stats.HedgeWins.Load() != 1 {
				t.Fatal("shared hedge did not win")
			}
			if fail && r.stats.HedgeWins.Load() != 0 {
				t.Fatal("failed flight counted as a win")
			}
			if n := r.stats.HedgeBytes.Load(); n != remotePageBytes || r.stats.Hedges.Load() != 1 {
				t.Fatalf("extra requests after join: bytes=%d hedges=%d", n, r.stats.Hedges.Load())
			}
			o.release(0)
			r.fills.settle()
			df88Quiet(t, r)
			r.hedgeShareMu.Lock()
			remain := len(r.hedgeShare)
			r.hedgeShareMu.Unlock()
			if remain != 0 {
				t.Fatal("a completed flight remained reachable", remain)
			}
			t.Logf("MA3263 exact grouped readers=%d joined=%d upstream=%d bytes=%d failure=%v", readers, ma3263Joined.Load(), o.gets.Load(), r.stats.HedgeBytes.Load(), fail)
		})
	}
}
func TestMA3263DisjointAndCloseControls(t *testing.T) {
	ma3263Share.Store(true)
	defer ma3263Share.Store(false)
	t.Run("disjoint-and-byte-budget", TestDF98HedgeBounded)
	t.Run("closing-during-hedge", TestDF98CloseDuringHedge)
	t.Run("owner-wins", TestDF98HedgeLosesToFill)
}
