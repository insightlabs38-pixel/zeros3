package main

import (
	"fmt"
	"reflect"
	"runtime"
	"slices"
	"testing"
	"time"
)

type ma1296Change struct {
	ck   string
	kept []*historyVersionEntry
	gone [][32]byte // manifest digests of the removed rows (DF50 precise purge)
}

func (s *Store) ma1296Stock(p journalPruneHistoryPayload) (plan []ma1296Change, removed int, err error) {
	var changes []ma1296Change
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
			changes = append(changes, ma1296Change{ck, kept, gone})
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
	return changes, removed, nil
}

func (s *Store) ma1296Candidate(p journalPruneHistoryPayload, mode int) (plan []ma1296Change, removed int, err error) {
	var changes []ma1296Change
	pending := map[string][]*historyVersionEntry{} // a frame may name a key twice
	for _, e := range p.Entries {
		var drop map[string]bool
		if len(e.VersionIDs) > 4 {
			drop = make(map[string]bool, len(e.VersionIDs))
			for _, id := range e.VersionIDs {
				drop[id] = true
			}
		}
		ck := nsKey(e.Bucket, e.Key)
		old, ok := pending[ck]
		if !ok {
			if old, err = s.histFindCK(ck); err != nil {
				return nil, 0, err
			}
		}
		var kept []*historyVersionEntry
		var gone [][32]byte
		for i, h := range old {
			remove := false
			if drop != nil {
				remove = drop[h.versionID]
			} else {
				remove = slices.Contains(e.VersionIDs, h.versionID)
			}
			if remove {
				if kept == nil {
					kept = make([]*historyVersionEntry, 0, len(old))
					kept = append(kept, old[:i]...)
				}
				removed++
				gone = append(gone, h.manifestSHA256)
			} else if kept != nil {
				kept = append(kept, h)
			}
		}
		if kept != nil {
			pending[ck] = kept
			changes = append(changes, ma1296Change{ck, kept, gone})
		}
	}
	// A digest stays referenced while a kept row or the key's current root names it (a restore re-references
	// a retained row's manifest); a key's rows are its only possible references.
	for i := range changes {
		c := &changes[i]
		if mode == 2 && len(c.kept) <= 4 {
			current, e := s.objFindCK(c.ck)
			if e != nil {
				c.gone = [][32]byte{{}}
				continue
			}
			gone := c.gone[:0]
			for _, sha := range c.gone {
				pinned := current != nil && current.manifestSHA256 == sha
				for _, h := range c.kept {
					if h.manifestSHA256 == sha {
						pinned = true
						break
					}
				}
				if !pinned || sha == ([32]byte{}) {
					gone = append(gone, sha)
				}
			}
			c.gone = gone
			continue
		}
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
	return changes, removed, nil
}

func TestMA1296RemovalPreparation(t *testing.T) {
	g1CDCSpecific(t, "layout")
	for _, d := range []struct{ keys, n int }{{256, 4}, {48, 24}} {
		t.Run(fmt.Sprint(d.n), func(t *testing.T) {
			keys := make([]string, d.keys)
			for i := range keys {
				keys[i] = fmt.Sprintf("scope/object-%05d", i)
			}
			root, s := pruneFixture(t, keys, d.n)
			before, _, e := s.ListVersions("b", keys[0])
			mustOK(t, e)
			rootEntry, _, e := s.RestoreObjectVersion("b", keys[0], before[0].versionID)
			mustOK(t, e)
			pinned := rootEntry.manifestSHA256

			for _, phase := range []string{"live", "reopen"} {
				if phase == "reopen" {
					mustOK(t, s.nsConsolidate(true))
					mustOK(t, s.Close())
					var e error
					s, e = OpenStore(root)
					mustOK(t, e)
				}
				var inputs [3]journalPruneHistoryPayload
				for i, key := range keys {
					versions, _, e := s.ListVersions("b", key)
					mustOK(t, e)
					wantCount := d.n
					if i == 0 {
						wantCount++
					}
					if len(versions) != wantCount {
						t.Fatal("unexpected histories", i, len(versions), wantCount)
					}
					e1 := journalPruneHistoryEntry{Bucket: "b", Key: key, VersionIDs: []string{versions[0].versionID}}
					e2 := journalPruneHistoryEntry{Bucket: "b", Key: key, VersionIDs: []string{"00000000-0000-4000-8000-000000000000"}}
					e3 := journalPruneHistoryEntry{Bucket: "b", Key: key}
					for _, v := range versions[1 : d.n-1] {
						e3.VersionIDs = append(e3.VersionIDs, v.versionID)
					}
					inputs[0].Entries = append(inputs[0].Entries, e1)
					inputs[1].Entries = append(inputs[1].Entries, e2)
					inputs[2].Entries = append(inputs[2].Entries, e1, e3)
					if i%7 == 0 {
						inputs[2].Entries = append(inputs[2].Entries, e1)
					}
				}
				for lane, p := range inputs {
					s.mu.Lock()
					want, n, e := s.ma1296Stock(p)
					s.mu.Unlock()
					mustOK(t, e)
					if (lane == 1) != (n == 0) {
						t.Fatal("case shape not exercised", lane, n)
					}
					if lane != 1 {
						pinKey := nsKey("b", keys[0])
						differed := false
						for _, change := range want {
							if change.ck != pinKey {
								continue
							}
							differed = true
							if slices.Contains(change.gone, pinned) {
								t.Fatal("live restored root was retired")
							}
						}
						if !differed {
							t.Fatal("restored-root check not exercised")
						}
					}

					for pair := range 5 {
						for slot := range 3 {
							mode := (pair + slot) % 3
							runtime.GC()
							var a, b runtime.MemStats
							runtime.ReadMemStats(&a)
							start := time.Now()
							var got []ma1296Change
							var removed int
							var err error
							for j := 0; j < 6; j++ {
								s.mu.Lock()
								if mode == 0 {
									got, removed, err = s.ma1296Stock(p)
								} else {
									got, removed, err = s.ma1296Candidate(p, mode)
								}
								s.mu.Unlock()
								mustOK(t, err)
							}
							elapsed := time.Since(start)
							runtime.ReadMemStats(&b)
							if removed != n || !reflect.DeepEqual(got, want) {
								t.Fatal("prepublish change list differs", phase, lane, pair, mode)
							}
							t.Logf("versions=%d phase=%s lane=%d pair=%d mode=%d prepared=%d removed=%d wall=%d alloc=%d mallocs=%d",
								d.n, phase, lane, pair, mode, len(got), removed, elapsed.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
						}
					}
				}
			}
			mustOK(t, s.Close())
		})
	}
}
