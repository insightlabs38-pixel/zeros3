package main

import (
	"fmt"
	"reflect"
	"sync"
	"testing"
	"time"
)

func TestMA2676ChurnedCatalogProofSurvivesConcurrentFreshReads(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer s.Close()
	mustOK(t, s.CreateBucket("b"))
	mustOK(t, s.enableSnapshotPages())
	const keys, snapshots = 620, 21
	name := func(i int) string { return fmt.Sprintf("release/section/%05d", i) }
	for i := range keys {
		k := name(i)
		_, e := s.PutObject("b", k, []byte(k), "application/octet-stream", nil)
		mustOK(t, e)
	}
	for epoch := range snapshots {
		if epoch != 0 {
			for j := range 9 {
				idx := (epoch*137 + j*61) % keys
				_, e := s.PutObject("b", name(idx), []byte(fmt.Sprintf("revision %04d key %04d", epoch, idx)), "application/octet-stream", nil)
				mustOK(t, e)
			}
		}
		entries, e := s.captureSnapshotEntries("b", "release")
		mustOK(t, e)
		d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), SourceBucket: "b", SourcePrefix: "release",
			CreatedAt: time.Unix(1760000000+int64(epoch), 0).UTC(), Entries: entries}
		mustOK(t, s.publishSnapshot(d))
	}
	warm, issues := s.scanSnapshotCatalog(nil, nil)
	if len(warm) != snapshots || len(issues) != 0 {
		t.Fatalf("could not warm complete scope: %d %v", len(warm), issues)
	}
	var want, fresh [][32]byte
	keep := func(string) bool { return false }
	stock, fail := s.ma2672StockscanSnapshotCatalog(keep, func(h [32]byte) { want = append(want, h) })
	got, err := s.scanSnapshotCatalog(keep, func(h [32]byte) { fresh = append(fresh, h) })
	if !reflect.DeepEqual(got, stock) || !reflect.DeepEqual(fail, err) || !reflect.DeepEqual(want, fresh) {
		t.Fatal("reference catalog proof differed")
	}
	unique := map[[32]byte]bool{}
	for _, h := range fresh {
		unique[h] = true
	}
	if len(unique) < snapshots*3 || len(unique) >= len(fresh) {
		t.Fatal("holdout did not mix mutated and shared pages")
	}
	var wg sync.WaitGroup
	for i := range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var checked [][32]byte
			body, issues := s.scanSnapshotCatalog(keep, func(h [32]byte) { checked = append(checked, h) })
			if len(issues) != 0 || !reflect.DeepEqual(body, stock) || !reflect.DeepEqual(checked, want) {
				t.Errorf("reader %d changed the proof", i)
			}
		}()
	}
	wg.Wait()
	t.Logf("MA2676 catalog snapshots=%d page_references=%d distinct_pages=%d concurrent_fresh_proofs=4", snapshots, len(fresh), len(unique))
}
