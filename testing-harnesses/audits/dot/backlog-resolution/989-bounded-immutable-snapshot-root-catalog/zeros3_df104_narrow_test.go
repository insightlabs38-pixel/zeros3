package main

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"
)

func df104Trace(t *testing.T, s *Store, o reachOpts) (reachabilityResult, []string) {
	t.Helper()
	var trace []string
	o.obs = func(scope rootScope, bucket, key string, refs []chunkRef) {
		trace = append(trace, fmt.Sprint(scope, bucket, key, refs))
	}
	rr, err := s.reachabilityScanOpts(o)
	mustOK(t, err)
	cmp32 := func(x, y [32]byte) int { return slices.Compare(x[:], y[:]) }
	if rr.manTbl != nil {
		rr.manTbl.keys = slices.Clone(rr.manTbl.keys)
		slices.SortFunc(rr.manTbl.keys, cmp32)
		rr.manTbl = &digestTable{keys: rr.manTbl.keys}
	}
	rr.authListed = slices.Clone(rr.authListed)
	slices.SortFunc(rr.authListed, cmp32)
	return rr, trace
}

// df104Graph builds the live graph a scan collects (graph rebuild) and returns it.
func df104Graph(t *testing.T, s *Store, full bool) *liveGraph {
	t.Helper()
	b := &graphBuilder{g: newLiveGraph(0)}
	_, err := s.reachabilityScanOpts(reachOpts{graph: b, fullSnapshots: full})
	mustOK(t, err)
	return b.g
}

// TestDF104ScanSnapshotTables: every reachability scan (verify, deep verify, gc, observed marks and graph
// builds) takes snapshot roots from validated root tables, and equals the full-decode scan exactly (result
// fields, issue order, observation order, graph snapshot counts) through the snapshot lifecycle and damage:
// cold and warm tables, a flipped and a truncated descriptor, a missing page, an unreadable stray file, a
// deleted snapshot, a replaced snapshot under the same ID, and a zero table budget.
func TestDF104ScanSnapshotTables(t *testing.T) {
	for _, paged := range []bool{false, true} {
		t.Run(fmt.Sprintf("paged=%v", paged), func(t *testing.T) {
			s, err := OpenStore(t.TempDir())
			mustOK(t, err)
			t.Cleanup(func() { s.Close() })
			if paged {
				mustOK(t, s.enableSnapshotPages())
			}
			df93Populate(t, s)
			// multipart: an empty session, one with parts uploaded out of order and one part replaced
			_, err = s.CreateMultipartUpload("b", "mp-empty", "", nil)
			mustOK(t, err)
			id, err := s.CreateMultipartUpload("b", "mp-order", "", nil)
			mustOK(t, err)
			for _, pn := range []int{3, 1, 2, 1} {
				_, err = s.UploadPart("b", "mp-order", id, pn, genRandomBytes(int64(104000+pn), 20_000+pn))
				mustOK(t, err)
			}
			modes := map[string]reachOpts{"gc": {}, "deep": {deep: true, keepManifests: true}, "deps": {dependencies: true}}
			same := func(label string) {
				t.Helper()
				for name, o := range modes {
					fo := o
					fo.fullSnapshots = true
					wantRR, wantTrace := df104Trace(t, s, fo)
					for rep := range 2 { // cold, then warm tables
						gotRR, gotTrace := df104Trace(t, s, o)
						if !slices.Equal(gotTrace, wantTrace) {
							t.Fatalf("%s/%s/%d: observation order differs", label, name, rep)
						}
						if !reflect.DeepEqual(gotRR, wantRR) {
							t.Fatalf("%s/%s/%d: scan differs from the full scan:\n got %+v\nwant %+v", label, name, rep, gotRR.Issues, wantRR.Issues)
						}
					}
				}
				want := df104Graph(t, s, true)
				for range 2 {
					if got := df104Graph(t, s, false); !reflect.DeepEqual(got, want) {
						t.Fatalf("%s: graph built from root tables differs", label)
					}
				}
			}
			same("clean")
			sets, _ := s.scanSnapshotRoots()
			if len(sets) != 3 {
				t.Fatalf("%d snapshots", len(sets))
			}
			path := s.snapshotPath(sets[0].id)
			orig, err := os.ReadFile(path)
			mustOK(t, err)
			bad := slices.Clone(orig)
			bad[len(bad)/2] ^= 1
			mustOK(t, os.WriteFile(path, bad, 0o600))
			same("flipped")
			mustOK(t, os.WriteFile(path, orig[:len(orig)-7], 0o600))
			same("truncated")
			mustOK(t, os.WriteFile(path, orig, 0o600))
			same("restored")
			if paged {
				var page string
				s.scanSnapshotsWithPages(func(sum [32]byte) {
					if page == "" {
						page = filepath.Join(s.root, snapshotPagesDir, fmt.Sprintf("%x", sum))
					}
				})
				body, err := os.ReadFile(page)
				mustOK(t, err)
				mustOK(t, os.Remove(page))
				same("missing page")
				mustOK(t, os.WriteFile(page, body, 0o600))
				same("page restored")
			}
			stray := filepath.Join(s.root, "snapshots", "stray.snap")
			mustOK(t, os.WriteFile(stray, []byte("not a snapshot"), 0o600))
			same("stray")
			mustOK(t, os.Remove(stray))
			// replace snapshot 1 under its own ID with one entry fewer
			d, err := s.readSnapshot(sets[1].id)
			mustOK(t, err)
			d.Entries = d.Entries[1:]
			d.CreatedAt = time.Now().UTC()
			mustOK(t, os.Remove(s.snapshotPath(d.SnapshotID)))
			mustOK(t, s.publishSnapshot(d))
			same("replaced")
			mustOK(t, os.Remove(s.snapshotPath(sets[2].id)))
			same("deleted")
			old := snapshotMemoMaxRootBytes
			snapshotMemoMaxRootBytes = 0
			t.Cleanup(func() { snapshotMemoMaxRootBytes = old })
			s.snapMemoMu.Lock()
			s.snapMemo, s.snapMemoPages, s.snapRootBytes = nil, 0, 0
			s.snapMemoMu.Unlock()
			same("no table budget")
		})
	}
}
