package main

import (
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestConsolidationOnlinePruneLateCheckpointDebt(t *testing.T) {
	useProductionLayout(t)
	for _, late := range []bool{false, true} {
		t.Run(fmt.Sprintf("late=%t", late), func(t *testing.T) {
			df100LowFloor(t)
			dir := df100PruneSeed(t)
			s, err := OpenStore(dir)
			mustOK(t, err)
			closed := false
			defer func() {
				if !closed {
					s.Close()
				}
			}()
			// First force the online prune caller's row-triggered build,
			// not the asynchronous byte trigger in an earlier mutation.
			df104LowDebtFloor(t, 1<<60)
			s.ns.wg.Wait()
			before, _ := df104Published(s)
			frozen, release, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
			var once, released sync.Once
			var syncStarts, builds atomic.Int32
			unblock := func() { released.Do(func() { close(release) }) }
			old := testHook
			testHook = func(point string) {
				if point == hookPruneBeforeCheckpoint {
					syncStarts.Add(1)
				}
				if point == hookNamespaceCheckpointSynced {
					builds.Add(1)
					once.Do(func() { close(frozen); <-release })
				}
			}
			defer func() { unblock(); <-done; s.ns.wg.Wait(); testHook = old }()
			go func() { defer close(done); s.maintPruneHistory(1) }()
			select {
			case <-frozen:
			case <-time.After(5 * time.Second):
				t.Fatal("online pruning never reached its synchronous checkpoint")
			}
			if syncStarts.Load() != 1 {
				t.Fatal("not the synchronous prune publisher")
			}
			if late {
				// The publisher is paused before replacing the generation;
				// these valid writes cannot start another publisher yet.
				df104LowDebtFloor(t, 8<<10)
				md := map[string]string{"label": strings.Repeat("q", 1024)}
				for i := 0; i < 32; i++ {
					key := fmt.Sprintf("late/%03d", i)
					id, err := s.CreateMultipartUpload("b", key, "", md)
					mustOK(t, err)
					mustOK(t, s.AbortMultipartUpload("b", key, id))
				}
			}
			unblock()
			<-done
			s.ns.wg.Wait()
			wantBuilds := int32(1)
			if late {
				wantBuilds = 2
			}
			off, size := df104Published(s)
			suffix := s.journal.end.Load() - off
			t.Logf("synchronous prune: late=%t builds=%d covered=%d suffix=%d", late, builds.Load(), off, suffix)
			if off <= before || suffix >= max(nsDebtFloor, size) || builds.Load() != wantBuilds {
				t.Fatalf("expected %d publications and bounded suffix; got %d publications, %d bytes", wantBuilds, builds.Load(), suffix)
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
					t.Fatalf("adopt=%t replay differs", adopt)
				}
			}
		})
	}
}
