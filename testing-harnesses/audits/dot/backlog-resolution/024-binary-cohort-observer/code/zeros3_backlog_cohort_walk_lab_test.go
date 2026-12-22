//go:build backloglab

package main

import (
	"encoding/binary"
	"fmt"
	"reflect"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestBacklogCohortObserverWalk(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	const n = 20000
	for i := range n {
		key := fmt.Sprintf("k/%08d", i)
		var b [192]byte
		binary.LittleEndian.PutUint64(b[:], uint64(i))
		for j := 8; j < len(b); j++ {
			b[j] = byte(i*37 + j*19)
		}
		if _, e = backlogLabPut(s, "b", key, b[:], "application/octet-stream"); e != nil {
			t.Fatal(e)
		}
		if i%4 == 0 {
			b[8] ^= 31
			if _, e = backlogLabPut(s, "b", key, b[:], "application/octet-stream"); e != nil {
				t.Fatal(e)
			}
		}
	}
	s.sealSegments()
	st := s.packSnap()
	if len(st.packs) == 0 {
		t.Fatal("expected actual packs")
	}
	for _, noop := range []bool{true, false} {
		t.Run(fmt.Sprintf("skip-cohort-%v", noop), func(t *testing.T) {
			type result struct {
				r      reachabilityResult
				owners map[int32]map[string]struct{}
			}
			walk := func(typed bool) result {
				owners := map[int32]map[string]struct{}{}
				visit := func(root string, sum [32]byte) {
					loc, ok := st.lookup(sum)
					if !ok {
						return
					}
					// Local owned fixture: fold all physical pack owners for exact
					// comparison, rather than contacting a remote tier. Its native
					// offload route folds only cold pack owners by the same logic.
					set := owners[loc.pack]
					if set == nil {
						set = map[string]struct{}{}
						owners[loc.pack] = set
					}
					if len(set) <= remoteCohortKeys {
						set[root] = struct{}{}
					}
				}
				runtime.GC()
				var pre, post runtime.MemStats
				runtime.ReadMemStats(&pre)
				start := time.Now()
				var rr reachabilityResult
				var e error
				if typed {
					rr, e = s.reachabilityScanOpts(reachOpts{digestObs: func(scope rootScope, bucket, key string, view rootDigestView) {
						if noop {
							return
						}
						root := fmt.Sprint(scope) + "\x00" + bucket + "\x00" + key
						for sum := range view.each {
							visit(root, sum)
						}
					}})
				} else {
					rr, e = s.reachabilityScan(false, func(scope rootScope, bucket, key string, refs []chunkRef) {
						if noop {
							return
						}
						root := fmt.Sprint(scope) + "\x00" + bucket + "\x00" + key
						for _, ref := range refs {
							if sum, e := decodeHexSHA256(ref.SHA256); e == nil {
								visit(root, sum)
							}
						}
					})
				}
				elapsed := time.Since(start)
				runtime.ReadMemStats(&post)
				if e != nil || !rr.OK() {
					t.Fatalf("scan: %v", e)
				}
				t.Logf("typed=%v skip=%v elapsed=%s allocated=%d mallocs=%d digests=%d owners=%d", typed, noop, elapsed, post.TotalAlloc-pre.TotalAlloc, post.Mallocs-pre.Mallocs, rr.tbl.len(), len(owners))
				return result{rr, owners}
			}
			for round := range 3 {
				var old, new result
				if round%2 == 0 {
					old, new = walk(false), walk(true)
				} else {
					new, old = walk(true), walk(false)
				}
				if !slices.Equal(old.r.tbl.keys, new.r.tbl.keys) || !slices.Equal(old.r.tbl.lens, new.r.tbl.lens) || !reflect.DeepEqual(old.owners, new.owners) {
					t.Fatal("cohort comparison differs")
				}
			}
		})
	}
}
