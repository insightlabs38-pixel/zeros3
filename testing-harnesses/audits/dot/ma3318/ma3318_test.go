package main

import (
	"encoding/binary"
	"fmt"
	"runtime"
	"slices"
	"testing"
	"time"
)

func ma3318Arm(v int) { ma3318Lazy.Store(v == 1 || v == 2); ma3318Lower.Store(v == 2) }
func TestMA3318PruneKeptSlices(t *testing.T) {
	defer ma3318Arm(0)
	for _, n := range []int{8000, 180000} {
		s, e := OpenStore(t.TempDir())
		mustOK(t, e)
		mustOK(t, s.CreateBucket("b"))
		ck := nsKey("b", "key")
		old := make([]*historyVersionEntry, n)
		for i := range old {
			var sum [32]byte
			binary.LittleEndian.PutUint64(sum[:8], uint64(i)+1)
			old[i] = &historyVersionEntry{versionID: fmt.Sprintf("12345678-1234-4321-ba98-%012x", i), manifestSHA256: sum}
		}
		original := slices.Clone(old)
		for _, mode := range []string{"absent", "sparse", "dense", "repeated"} {
			ids := []string{fmt.Sprintf("12345678-1234-4321-ba98-%012x", n+13)}
			switch mode {
			case "sparse":
				for i := 0; i < n; i += 1000 {
					ids = append(ids, old[i].versionID)
				}
			case "dense", "repeated":
				for i := range 4 * n / 5 {
					ids = append(ids, old[i].versionID)
				}
			}
			frame := journalPruneHistoryPayload{Entries: []journalPruneHistoryEntry{{Bucket: "b", Key: "key", VersionIDs: ids}}}
			if mode == "repeated" {
				frame.Entries = append(frame.Entries, journalPruneHistoryEntry{Bucket: "b", Key: "key", VersionIDs: []string{old[0].versionID, old[n-1].versionID}})
			}
			var want []*historyVersionEntry
			var nWant int
			for round := range 3 {
				for arm := range 4 {
					ma3318Arm(arm)
					s.mu.Lock()
					s.histSetCK(ck, old)
					s.mu.Unlock()
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					s.mu.Lock()
					now := time.Now()
					apply, nRemoved, e := s.planHistoryRemoval(frame)
					elapsed := time.Since(now)
					runtime.ReadMemStats(&b)
					if e != nil {
						s.mu.Unlock()
						t.Fatal(e)
					}
					apply()
					current, e := s.histFindCK(ck)
					s.mu.Unlock()
					mustOK(t, e)
					if arm == 0 {
						want = slices.Clone(current)
						nWant = nRemoved
					} else if nRemoved != nWant || !slices.Equal(current, want) {
						t.Fatal("wrong removal or kept order", n, mode, arm)
					}
					if !slices.Equal(old, original) {
						t.Fatal("prune mutated prior reader view")
					}
					t.Logf("MA3318 sample n=%d mode=%s round=%d arm=%d kept=%d capacity=%d ns=%d bytes=%d", n, mode, round, arm, len(current), cap(current), elapsed.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
				}
			}
			t.Logf("MA3318 exact mode=%s rows=%d removed=%d", mode, n, nWant)
		}
		mustOK(t, s.Close())
	}
}
func TestMA3318NativeCheckpoint(t *testing.T) {
	ma3318Arm(2)
	defer ma3318Arm(0)
	TestDF100PruneCheckpoint(t)
	t.Log("MA3318 exact native prune checkpoint")
}
