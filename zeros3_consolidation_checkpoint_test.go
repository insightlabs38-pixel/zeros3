package main

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestConsolidationCheckpointDrainsBusyDebt(t *testing.T) {
	df104LowDebtFloor(t, 8<<10)
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	closed := false
	defer func() {
		if !closed {
			s.Close()
		}
	}()
	mustOK(t, s.CreateBucket("b"))
	_, err = s.PutObject("b", "seed", []byte("seed"), "text/plain", nil)
	mustOK(t, err)
	mustOK(t, s.nsConsolidate(true))

	frozen := make(chan struct{})
	release := make(chan struct{})
	var first, released sync.Once
	unblock := func() { released.Do(func() { close(release) }) }
	old := testHook
	testHook = func(point string) {
		if point == hookNamespaceCheckpointSynced {
			first.Do(func() { close(frozen); <-release })
		}
	}
	defer func() {
		unblock()
		s.ns.wg.Wait()
		testHook = old
	}()

	for i := 0; i < 256; i++ {
		select {
		case <-frozen:
			goto busy
		default:
		}
		_, err = s.PutObject("b", "hot", []byte(fmt.Sprintf("a%d", i)), "text/plain", nil)
		mustOK(t, err)
	}
	select {
	case <-frozen:
	case <-time.After(5 * time.Second):
		t.Fatal("first checkpoint did not reach its captured generation")
	}
busy:
	for i := 0; i < 480; i++ {
		_, err = s.PutObject("b", "hot", []byte(fmt.Sprintf("b%d", i)), "text/plain", nil)
		mustOK(t, err)
		if i%16 == 15 {
			p := mustPrunePlan(t, s, historyPruneOptions{Bucket: "b", KeepLast: pruneKeep(1)})
			mustOK(t, s.ApplyHistoryPrune(&p))
		}
	}
	// Finishing the busy generation is the only later event. Do not force
	// a new checkpoint in the test or issue a write to wake it.
	unblock()
	s.ns.wg.Wait()
	end, size := df104Published(s)
	suffix := s.journal.end.Load() - end
	t.Logf("busy generation drained: covered=%d file=%d suffix=%d", end, size, suffix)
	if suffix >= max(nsDebtFloor, size) {
		t.Fatalf("quiet suffix still owes a checkpoint: %d bytes", suffix)
	}
	want := nsDump(t, s)
	mustOK(t, s.Close())
	closed = true
	for _, adopt := range []bool{false, true} {
		reopened, err := openStore(dir, false, adopt)
		mustOK(t, err)
		got := nsDump(t, reopened)
		mustOK(t, reopened.Close())
		if got != want {
			t.Fatalf("adopt checkpoint=%v: reopened namespace differs from live", adopt)
		}
	}
}
