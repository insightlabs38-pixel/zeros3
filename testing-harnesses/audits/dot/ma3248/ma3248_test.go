package main

import (
	"fmt"
	"reflect"
	"testing"
	"time"
)

func ma3248Expand(t testing.TB, n int, allEmpty bool) *Store {
	t.Helper()
	s := ma3247Shape(t, 8, 1, 0, false)
	s.mu.Lock()
	defer s.mu.Unlock()
	var live *multipartUpload
	for _, up := range s.uploads {
		if len(up.parts) > 1 {
			live = up
			break
		}
	}
	if live == nil {
		t.Fatal("physical seed missing")
	}
	for i := range n {
		k := fmt.Sprintf("synthetic-roster/%07d", i)
		up := *live
		up.key = k
		up.uploadID = k
		if allEmpty || i%7 != 0 {
			up.parts = nil
		}
		s.uploads[k] = &up
	}
	return s
}
func TestMA3248MultipartRunExact(t *testing.T) {
	oldblock := reachBlock
	reachBlock = 1
	defer func() { reachBlock = oldblock; ma3248Run.Store(false); ma3240Fast.Store(false) }()
	ma3240Fast.Store(true)
	for _, cnt := range []int{0, 1, 128, 2048} {
		t.Run(fmt.Sprint(cnt), func(t *testing.T) {
			s := ma3248Expand(t, cnt, false)
			entries, err := s.captureSnapshotEntries("b", "")
			mustOK(t, err)
			mustOK(t, s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: entries}))
			_, e := s.PutObject("b", "keeper", b4Body(3010, 80<<10), "application/octet-stream", nil)
			mustOK(t, e)
			_, e = s.PutObject("b", "keeper2", b4Body(3020, 85<<10), "application/octet-stream", nil)
			mustOK(t, e)
			type observation struct {
				sc   rootScope
				b, k string
				refs []chunkRef
			}
			scan := func(changed, observed bool) (reachabilityResult, []observation) {
				ma3248Run.Store(changed)
				var events []observation
				o := reachOpts{deep: true, dependencies: true, snapRoots: true, keepManifests: true}
				if observed {
					o.obs = func(sc rootScope, b, k string, r []chunkRef) {
						events = append(events, observation{sc, b, k, append([]chunkRef{}, r...)})
					}
				}
				got, e := s.reachabilityScanOpts(o)
				mustOK(t, e)
				return got, events
			}
			for _, observe := range []bool{true, false} {
				a, x := scan(false, observe)
				b, y := scan(true, observe)
				if !reflect.DeepEqual(a, b) || !reflect.DeepEqual(x, y) {
					t.Fatalf("changed result or proof sequence observed=%v", observe)
				}
				if a.CurrentRootCount != 2 || a.MultipartRootCount < 9 || a.SnapshotRootCount != 1 || a.HistoricalRootCount == 0 || !a.OK() {
					t.Fatal("required roots/proofs missing", a.CurrentRootCount, a.MultipartRootCount, a.Issues)
				}
			}
			t.Logf("MA3248 exact mixed manifest/multipart run slots=%d", cnt)
		})
	}
}

func TestMA3248ActualMaintenance(t *testing.T) {
	ma3240Fast.Store(true)
	ma3248Run.Store(true)
	defer ma3240Fast.Store(false)
	defer ma3248Run.Store(false)
	TestMA3238ActualLooseExpiryReclaim(t)
}

func BenchmarkMA3248MultipartRun(b *testing.B) {
	ma3240Fast.Store(true)
	defer ma3240Fast.Store(false)
	for _, count := range []int{0, 1024, 16384, 65536} {
		for _, allEmpty := range []bool{false, true} {
			s := ma3248Expand(b, count, allEmpty)
			for arm := range 3 {
				b.Run(fmt.Sprintf("%d/%v/arm%d", count, allEmpty, arm), func(b *testing.B) {
					ma3248Run.Store(arm == 1)
					defer ma3248Run.Store(false)
					b.ReportAllocs()
					for range b.N {
						var e error
						ma3240Sink, e = s.reachabilityScanOpts(reachOpts{dependencies: true, snapRoots: true})
						if e != nil {
							b.Fatal(e)
						}
					}
				})
			}
		}
	}
}
