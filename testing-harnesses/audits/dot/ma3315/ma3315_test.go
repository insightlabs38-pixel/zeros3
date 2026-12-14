package main

import (
	"encoding/binary"
	"fmt"
	"reflect"
	"runtime"
	"sync"
	"testing"
	"time"
)

func ma3315ID(i int) (r [32]byte) { binary.LittleEndian.PutUint64(r[:8], uint64(i)); return }
func ma3315Native(s *Store, rows []historyPruneVersion, arm int) {
	if arm == 1 || arm == 2 {
		s.ma3315ForgetVersions(rows, arm == 2)
		return
	}
	shas := make([][32]byte, 0, len(rows))
	for _, r := range rows {
		shas = append(shas, r.manSHA)
	}
	s.markMemoForget(shas)
}
func TestMA3315WideMemoDiscard(t *testing.T) {
	for _, n := range []int{18000, 360000} {
		rows := make([]historyPruneVersion, n)
		for i := range rows {
			rows[i].manSHA = ma3315ID(i)
		}
		for _, shape := range []string{"nil", "miss", "overlap"} {
			s := &Store{}
			var old *markMemo
			if shape != "nil" {
				old = &markMemo{m: map[[32]byte]*reachManifest{}}
				root := &reachManifest{ends: []int64{4096}}
				for i := range 65000 {
					k := i + n
					if shape == "overlap" && i%7 == 0 {
						k = i % n
					}
					id := ma3315ID(k)
					if old.m[id] == nil {
						old.m[id] = root
						old.bytes += markMemoCost(root)
					}
				}
			}
			var want *markMemo
			for round := range 3 {
				for arm := range 4 {
					s.markMemo.Store(old)
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					now := time.Now()
					ma3315Native(s, rows, arm)
					dt := time.Since(now)
					runtime.ReadMemStats(&b)
					fresh := s.markMemo.Load()
					if arm == 0 {
						want = fresh
					} else if !reflect.DeepEqual(want, fresh) {
						t.Fatal("different memo membership or accounting", shape, n, arm)
					}
					if shape == "miss" && arm == 2 && fresh != old {
						t.Fatal("no-hit target copied map")
					}
					t.Logf("MA3315 sample n=%d shape=%s round=%d arm=%d ns=%d bytes=%d mallocs=%d", n, shape, round, arm, dt.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
				}
			}
		}
	}
}
func TestMA3315NoHitConcurrentMemo(t *testing.T) {
	s := &Store{}
	x, y := ma3315ID(1), ma3315ID(2)
	row := &reachManifest{}
	absent := &markMemo{m: map[[32]byte]*reachManifest{y: row}, bytes: markMemoCost(row)}
	newMemo := &markMemo{m: map[[32]byte]*reachManifest{x: row, y: row}, bytes: 2 * markMemoCost(row)}
	s.markMemo.Store(absent)
	at, release, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
	var once sync.Once
	hook := func() { once.Do(func() { close(at); <-release }) }
	ma3315NoHitHook.Store(&hook)
	defer ma3315NoHitHook.Store(nil)
	go func() {
		s.ma3315ForgetVersions([]historyPruneVersion{{manSHA: x}}, true)
		close(done)
	}()
	<-at
	s.markMemo.Store(newMemo)
	close(release)
	<-done
	got := s.markMemo.Load()
	if got.m[x] != nil || got.m[y] != row || got.bytes != markMemoCost(row) || len(newMemo.m) != 2 {
		t.Fatal(fmt.Sprintf("did not retry against replacement: %+v", got))
	}
	t.Log("MA3315 exact captured no-hit retry removes only the newly intersecting row")
}
func TestMA3315NativeCheckpointPrune(t *testing.T) {
	ma3315Direct.Store(true)
	defer ma3315Direct.Store(false)
	ma3315Miss.Store(true)
	defer ma3315Miss.Store(false)
	TestDF100PruneCheckpoint(t)
	t.Log("MA3315 exact DF100 durable checkpoint prune unchanged")
}
