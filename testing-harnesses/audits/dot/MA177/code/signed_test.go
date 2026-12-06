package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestMA177RegressSignedCatalogIntegrity(t *testing.T) {
	for _, paged := range []bool{false, true} {
		t.Run(fmt.Sprint("paged-", paged), func(t *testing.T) { testMA176SignedCatalog(t, paged) })
	}
}
func testMA176SignedCatalog(t *testing.T, paged bool) {
	srv, _, cfg, closeFn := newSnapshotTestServer(t, "catalog")
	defer closeFn()
	s := srv.store
	for i := range 256 {
		putObj(t, srv, "catalog", fmt.Sprintf("item-%04d", i), []byte("one root repeated"))
	}
	if paged {
		if e := s.enableSnapshotPages(); e != nil {
			t.Fatal(e)
		}
	}
	entries, e := s.captureSnapshotEntries("catalog", "")
	if e != nil {
		t.Fatal(e)
	}
	for i := range 12 {
		s.writeSnapshotPages = paged && i%2 == 0
		d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(),
			SourceBucket: "catalog", CreatedAt: time.Unix(176800+int64(i), 0).UTC(), Entries: entries}
		if e = s.publishSnapshot(d); e != nil {
			t.Fatal(e)
		}
	}
	old, e := s.listSnapshots()
	if e != nil || len(old) != 12 {
		t.Fatal(e, len(old))
	}
	want := make([]snapshotSummary, 0, len(old))
	for _, d := range old {
		want = append(want, summarizeSnapshot(d))
	}
	var g sync.WaitGroup
	for range 6 {
		g.Go(func() {
			got, e := listSnapshotsRemote(cfg)
			if e != nil || !reflect.DeepEqual(got, want) {
				t.Errorf("signed list changed: %v rows=%d", e, len(got))
			}
		})
	}
	g.Wait()
	if t.Failed() {
		t.FailNow()
	}
	for _, name := range []string{"fixture-unexpected-1", "fixture-unexpected-2"} {
		if e = os.WriteFile(filepath.Join(s.root, "snapshots", name), []byte(name), 0600); e != nil {
			t.Fatal(e)
		}
	}
	_, baseErr := s.listSnapshots()
	if out, newErr := s.listSnapshotSummaries176(); out != nil || baseErr == nil || newErr == nil || baseErr.Error() != newErr.Error() {
		t.Fatal("first issue or issue count changed", out, baseErr, newErr)
	}
	if got, e := listSnapshotsRemote(cfg); len(got) != 0 || e == nil || !strings.Contains(e.Error(), "fixture-unexpected-1") {
		t.Fatal("signed list failed closed incorrectly", got, e)
	}
	if healthy, e := showSnapshotRemote(cfg, want[0].SnapshotID, true); e != nil || len(healthy.Entries) != len(entries) {
		t.Fatal(e)
	}
}

func TestMA177RegressOwnedSnapshotReadSentinel(t *testing.T) {
	path := filepath.Join(t.TempDir(), "read")
	var work bytes.Buffer
	for i, n := range []int{700, 16, 129, 0, 100000, 4} {
		b := bytes.Repeat([]byte{byte(i + 1)}, n)
		if e := os.WriteFile(path, b, 0600); e != nil {
			t.Fatal(e)
		}
		a, e := readBoundedFile(path, 128)
		if e != nil {
			t.Fatal(e)
		}
		got, e := readSnapshotOwned113(path, 128, &work)
		if e != nil || !bytes.Equal(a, got) {
			t.Fatal(n, len(a), len(got), e)
		}
	}
}
