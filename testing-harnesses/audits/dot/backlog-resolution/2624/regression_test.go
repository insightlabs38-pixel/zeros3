package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"runtime/debug"
	"strings"
	"testing"
	"time"
)

func TestBacklogNativeSnapshotSummary2624(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	must(e)
	must(s.CreateBucket("fixture"))
	root := filepath.Join(runtime.GOROOT(), "src")
	var staged []TransactionChange
	var total int
	var files []string
	flush := func() {
		if len(staged) == 0 {
			return
		}
		_, e := s.Transact(t.Context(), TransactionRequest{Version: 1, Do: staged})
		must(e)
		staged = nil
		total = 0
	}
	count := 0
	e = filepath.WalkDir(root, func(path string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if count >= 4096 {
			return fs.SkipAll
		}
		if d.IsDir() || !d.Type().IsRegular() {
			return nil
		}
		data, e := os.ReadFile(path)
		if e != nil {
			return e
		}
		if len(data) > 512<<10 {
			return nil
		}
		if total+len(data) > 4<<20 || len(staged) >= 128 {
			flush()
		}
		rel, e := filepath.Rel(root, path)
		if e != nil {
			return e
		}
		// Transaction URI accepts real path segments; encode only segments, preserving actual hierarchy.
		parts := strings.Split(filepath.ToSlash(rel), "/")
		for i := range parts {
			parts[i] = url.PathEscape(parts[i])
		}
		key := strings.Join(parts, "/")
		staged = append(staged, TransactionChange{Put: "s3://fixture/" + key, Base64: data})
		files = append(files, path)
		total += len(data)
		count++
		return nil
	})
	must(e)
	flush()
	if count != 4096 {
		t.Fatal("actual source corpus", count)
	}
	var ids []string
	var want []snapshotSummary
	for j := 0; j < 6; j++ {
		if j > 0 {
			for i := 0; i < 8; i++ {
				idx := (j*127 + i*439) % len(files)
				data, e := os.ReadFile(files[idx])
				must(e)
				rel, e := filepath.Rel(root, files[idx])
				must(e)
				// Add a deterministic copy of real bytes to distinguish content generation.
				rel = filepath.ToSlash(rel)
				_, e = s.PutObject("fixture", rel, append(data, []byte(fmt.Sprintf("\n// local snapshot fixture generation %d\n", j))...), "", nil)
				must(e)
			}
		}
		snap, e := s.createSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "fixture"}, s.publishSnapshotData)
		must(e)
		c, e := s.snapCatalogAt(snap.SnapshotID)
		must(e)
		if c == nil || c.objects != int64(count) {
			t.Fatal("not native catalog", snap)
		}
		ids = append(ids, c.id)
		want = append(want, c.summary())
		t.Logf("native catalog %s rows=%d bytes=%d root=%x descriptor=%d SHA=%x", c.id, c.objects, c.bytes, c.tree.sum, len(c.raw), sha256.Sum256(c.raw))
	}
	// Mixed actual storage layouts in the same ordinary summary list.
	must(s.CreateBucket("legacy"))
	_, e = s.PutObject("legacy", "one", []byte("legacy actual object"), "", nil)
	must(e)
	legacy, e := s.createSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "legacy"}, s.publishSnapshotData)
	must(e)
	lraw, e := os.ReadFile(s.snapshotPath(legacy.SnapshotID))
	must(e)
	if isSnapCatalog(lraw) {
		t.Fatal("expected small legacy snapshot")
	}
	lsum, e := s.readSnapshotSummary(legacy.SnapshotID)
	must(e)
	want = append(want, lsum)
	must(s.enableSnapshotPages())
	paged, e := s.createSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "fixture"}, s.publishSnapshotData)
	must(e)
	s.writeSnapshotPages = false
	praw, e := os.ReadFile(s.snapshotPath(paged.SnapshotID))
	must(e)
	if !strings.HasPrefix(string(praw), snapshotPagesMagic) {
		t.Fatal("expected actual paged snapshot")
	}
	psum, e := s.readSnapshotSummary(paged.SnapshotID)
	must(e)
	want = append(want, psum)
	must(s.Close())
	for rep := 0; rep < 3; rep++ {
		for _, mode := range []string{"stock", "previous-visitor", "native"} {
			s, e = OpenStore(dir)
			must(e)
			debug.FreeOSMemory()
			var pre, post runtime.MemStats
			runtime.ReadMemStats(&pre)
			start := time.Now()
			var got []snapshotSummary
			if mode == "stock" {
				entries, issues := s.scanSnapshotCatalogWithPageReuse(func(string) bool { return false }, nil, true)
				if len(issues) != 0 {
					t.Fatal(issues)
				}
				for _, e := range entries {
					got = append(got, e.memo.summary)
				}
			} else if mode == "previous-visitor" {
				for _, x := range want {
					entry, detail, re, derr := s.readSnapshotCatalogEntryAs(x.SnapshotID, s.snapshotPath(x.SnapshotID), false, false, nil, nil, nil, nil, true)
					if re != nil || derr != nil {
						t.Fatal("previous summary-only visitor", detail, re, derr)
					}
					got = append(got, entry.memo.summary)
				}
			} else {
				got, e = s.listSnapshotSummaries()
				must(e)
			}
			wall := time.Since(start)
			runtime.ReadMemStats(&post)
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("mixed native summary mismatch mode=%s got=%+v want=%+v", mode, got, want)
			}
			t.Logf("rep=%d mode=%s actual mixed snapshots=%d catalog rows=%d + legacy/paged actual allocated=%d mallocs=%d wall=%s", rep, mode, len(want), len(ids)*count, post.TotalAlloc-pre.TotalAlloc, post.Mallocs-pre.Mallocs, wall)
			must(s.Close())
		}
	}
	s, e = OpenStore(dir)
	must(e)
	defer s.Close()
	c, e := s.snapCatalogAt(ids[0])
	must(e)
	memo := &snapSummaryMemo{}
	must(memo.check(s, c))
	if len(memo.nodes) == 0 {
		t.Fatal("actual subtree proof empty")
	}
	for _, kind := range []string{"missing-node", "count-mismatch", "bytes-mismatch", "filename-mismatch"} {
		bad := *c
		bad.id = newUUIDv7()
		wantID := bad.id
		if kind == "missing-node" {
			bad.tree.sum = sha256.Sum256([]byte("absent isolated catalog fixture"))
		} else if kind == "count-mismatch" {
			bad.objects++
		} else if kind == "bytes-mismatch" {
			bad.bytes++
		} else {
			wantID = newUUIDv7()
		}
		bad.seal()
		path := filepath.Join(t.TempDir(), wantID+".snap")
		must(os.WriteFile(path, bad.raw, 0600))
		_, stockDetail, stockRead, stockErr := s.readSnapshotCatalogEntryAs(wantID, path, false, false, nil, nil, nil, nil)
		_, newDetail, newRead, newErr := s.readSnapshotCatalogEntryAsMemo(wantID, path, false, false, nil, nil, nil, nil, memo, true)
		if stockRead != nil || newRead != nil || stockErr == nil || newErr == nil || stockErr.Error() != newErr.Error() || stockDetail != newDetail || !errors.Is(newErr, errSnapshotCorrupt) {
			t.Fatal("validation parity", kind, stockDetail, newDetail, stockRead, newRead, stockErr, newErr)
		}
	}
	t.Log("mixed layouts and four isolated structural validation controls exact")
}
