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

func TestBacklogSnapshotSummaryTraversal2615(t *testing.T) {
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
	must(s.Close())
	for rep := 0; rep < 4; rep++ {
		for _, mode := range []string{"stock", "visitor"} {
			s, e = OpenStore(dir)
			must(e)
			debug.FreeOSMemory()
			var pre, post runtime.MemStats
			runtime.ReadMemStats(&pre)
			start := time.Now()
			var got []snapshotSummary
			for _, id := range ids {
				c, e := s.snapCatalogAt(id)
				must(e)
				if mode == "stock" {
					d, e := s.snapDescriptor(c)
					must(e)
					if int64(len(d.Entries)) != c.objects {
						t.Fatal("rows")
					}
				} else {
					must(s.snapRows(c, func(string, *snapRow) error { return nil }))
				}
				got = append(got, c.summary())
			}
			runtime.ReadMemStats(&post)
			wall := time.Since(start)
			if !reflect.DeepEqual(got, want) {
				t.Fatal("summary mismatch")
			}
			t.Logf("rep=%d mode=%s actual snapshots=%d rows=%d allocated=%d mallocs=%d wall=%s", rep, mode, len(ids), len(ids)*count, post.TotalAlloc-pre.TotalAlloc, post.Mallocs-pre.Mallocs, wall)
			must(s.Close())
		}
	}
	s, e = OpenStore(dir)
	must(e)
	defer s.Close()
	actual, e := s.listSnapshotSummaries()
	must(e)
	if !reflect.DeepEqual(actual, want) {
		t.Fatal("whole native list differs")
	}
	c, e := s.snapCatalogAt(ids[0])
	must(e)
	for _, kind := range []string{"missing-node", "count-mismatch", "bytes-mismatch"} {
		bad := *c
		if kind == "missing-node" {
			bad.tree.sum = sha256.Sum256([]byte("absent isolated catalog fixture"))
		} else if kind == "count-mismatch" {
			bad.objects++
		} else {
			bad.bytes++
		}
		_, stock := s.snapDescriptor(&bad)
		v := s.snapRows(&bad, func(string, *snapRow) error { return nil })
		if v != nil && !errors.Is(v, errSnapshotCorrupt) {
			v = fmt.Errorf("%w: %w", errSnapshotCorrupt, v)
		}
		if stock == nil || v == nil || stock.Error() != v.Error() {
			t.Fatal("validation parity", kind, stock, v)
		}
	}
}
