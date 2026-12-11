package main

import (
	"fmt"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestMA1327ProjectedPreparation(t *testing.T) {
	for _, lane := range []struct {
		name                   string
		keys, versions, retain int
		repeat                 bool
	}{
		{"wide-narrow-history", 1024, 4, 1, false},
		{"deep-retain-one", 64, 70, 1, false},
		{"deep-retain-majority", 64, 70, 56, false},
		{"ordinary-redundant-rows", 24, 17, 3, true},
	} {
		t.Run(lane.name, func(t *testing.T) {
			keys := make([]string, lane.keys)
			for i := range keys {
				keys[i] = fmt.Sprintf("tenant-%02d/archive/object-%05d", i%11, i)
			}
			root, s := pruneFixture(t, keys, lane.versions)
			mustOK(t, s.nsConsolidate(true))
			mustOK(t, s.Close())
			s, e := OpenStore(root)
			mustOK(t, e)
			plan, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: pruneKeep(lane.retain)})
			mustOK(t, e)
			wire, e := buildPruneFrames(plan.Versions, pruneFrameTargetBytes)
			mustOK(t, e)
			frames := make([]journalPruneHistoryPayload, len(wire))
			for i, b := range wire {
				frames[i], e = parsePruneHistoryPayload(b)
				mustOK(t, e)
			}
			if lane.repeat {
				for i := range frames {
					f := &frames[i]
					f.Entries = append(f.Entries, f.Entries[0], f.Entries[len(f.Entries)-1])
				}
			}
			// Prepare the same persisted rows repeatedly without installing changes.
			for pair := range 7 {
				for slot := range 2 {
					mode := (pair + slot) % 2
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					drawn := 0
					s.mu.Lock()
					for range 4 {
						for _, f := range frames {
							var n int
							if mode == 0 {
								_, n, e = s.ma1327LegacyPlanHistoryRemoval(f)
							} else {
								_, n, e = s.planHistoryRemoval(f)
							}
							mustOK(t, e)
							drawn += n
						}
					}
					s.mu.Unlock()
					elapsed := time.Since(start)
					runtime.ReadMemStats(&b)
					if drawn != 4*len(plan.Versions) {
						t.Fatal("wrong selected count", drawn, len(plan.Versions))
					}
					t.Logf("MA1323 lane=%s pair=%d mode=%d frames=%d removed=%d ns=%d alloc=%d mallocs=%d", lane.name, pair, mode, len(frames), drawn, elapsed.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
				}
			}
			mustOK(t, s.Close())
			var count [2]int
			var rows [2][]*historyVersionEntry
			var retired [2][][32]byte
			var pending [2]int
			var wholesale [2]bool
			for mode := range 2 {
				s, e := OpenStore(root)
				mustOK(t, e)
				s.mu.Lock()
				for _, f := range frames {
					var apply func()
					var n int
					if mode == 0 {
						apply, n, e = s.ma1327LegacyPlanHistoryRemoval(f)
					} else {
						apply, n, e = s.planHistoryRemoval(f)
					}
					mustOK(t, e)
					apply()
					count[mode] += n
				}
				for _, key := range keys {
					got, e := s.histFindCK(nsKey("b", key))
					mustOK(t, e)
					if len(got) != lane.retain {
						t.Fatalf("wrong survivor count: %d", len(got))
					}
					rows[mode] = append(rows[mode], got...)
				}
				s.mu.Unlock()
				s.retired.mu.Lock()
				retired[mode] = append(retired[mode], s.retired.ring...)
				pending[mode] = s.retired.pending
				wholesale[mode] = s.retired.over
				s.retired.mu.Unlock()
				mustOK(t, s.Close())
			}
			if count[0] != count[1] || !reflect.DeepEqual(rows[0], rows[1]) || !reflect.DeepEqual(retired[0], retired[1]) || pending[0] != pending[1] || wholesale[0] != wholesale[1] {
				t.Fatal("ordinary live outcomes differ", count)
			}
		})
	}
}

func (s *Store) ma1327LegacyPlanHistoryRemoval(p journalPruneHistoryPayload) (apply func(), removed int, err error) {
	type change struct {
		ck   string
		kept []*historyVersionEntry
		gone [][32]byte // manifest digests of the removed rows (DF50 precise purge)
	}
	var changes []change
	pending := map[string][]*historyVersionEntry{} // a frame may name a key twice
	for _, e := range p.Entries {
		drop := make(map[string]bool, len(e.VersionIDs))
		for _, id := range e.VersionIDs {
			drop[id] = true
		}
		ck := nsKey(e.Bucket, e.Key)
		old, ok := pending[ck]
		if !ok {
			if old, err = s.histFindCK(ck); err != nil {
				return nil, 0, err
			}
		}
		kept := make([]*historyVersionEntry, 0, len(old))
		var gone [][32]byte
		for _, h := range old {
			if drop[h.versionID] {
				removed++
				gone = append(gone, h.manifestSHA256)
				continue
			}
			kept = append(kept, h)
		}
		if len(kept) != len(old) {
			pending[ck] = kept
			changes = append(changes, change{ck, kept, gone})
		}
	}
	// A digest stays referenced while a kept row or the key's current root names it (a restore re-references
	// a retained row's manifest); a key's rows are its only possible references.
	for i := range changes {
		c := &changes[i]
		live := map[[32]byte]bool{}
		for _, h := range c.kept {
			live[h.manifestSHA256] = true
		}
		if cur, ferr := s.objFindCK(c.ck); ferr != nil {
			live[[32]byte{}] = true // unknown current root: retire nothing by name, purge wholesale
			c.gone = [][32]byte{{}}
		} else if cur != nil {
			live[cur.manifestSHA256] = true
		}
		gone := c.gone[:0]
		for _, sha := range c.gone {
			if !live[sha] || sha == ([32]byte{}) {
				gone = append(gone, sha)
			}
		}
		c.gone = gone
	}
	return func() {
		for _, c := range changes {
			s.histSetCK(c.ck, c.kept)
			for _, sha := range c.gone {
				s.retired.note(sha)
			}
		}
	}, removed, nil
}
