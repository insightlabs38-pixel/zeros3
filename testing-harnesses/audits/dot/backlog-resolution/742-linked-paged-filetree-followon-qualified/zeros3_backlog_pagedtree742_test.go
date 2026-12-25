package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type tree742Repeat struct {
	b  []byte
	at int
}

func (r *tree742Repeat) Read(p []byte) (int, error) {
	n := 0
	for n < len(p) {
		k := copy(p[n:], r.b[r.at:])
		n += k
		r.at = (r.at + k) % len(r.b)
	}
	return n, nil
}
func tree742Ingest(t *testing.T, s *Store, key string, source io.Reader, n int64) string {
	t.Helper()
	h := sha256.New()
	release := s.beginOp()
	defer release()
	ing, e := s.ingestStream(io.TeeReader(source, h), true, ingestOptions{size: n, overlapFlush: true})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.commitIngested("src", key, ing, "application/octet-stream", nil, putCondition{}); e != nil {
		t.Fatal(e)
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}
func TestBacklogPagedTreeFollowon742(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_742_ROOT")
	for _, fam := range []string{"A", "B"} {
		t.Run(fam, func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer func() { s.Close() }()
			if e = s.CreateBucket("src"); e != nil {
				t.Fatal(e)
			}
			b, e := os.ReadFile(filepath.Join(root, "ext94", "tree"+fam, "bin", "zeros3"))
			if e != nil {
				t.Fatal(e)
			}
			const size int64 = 132 << 20
			want := tree742Ingest(t, s, "paged", io.LimitReader(&tree742Repeat{b: b}, size), size)
			_, sm, e := s.headServed("src", "paged")
			if e != nil || sm.list == nil {
				t.Fatal("actual paged list", e)
			}
			at := time.Now()
			got, e := s.FileTreeImportObjects(context.Background(), FileTreeObjectImportRequest{Version: 1, Entries: []FileTreeObjectImportEntry{{Path: "file", Source: ComposeSource{Bucket: "src", Key: "paged"}, SHA256: want}}})
			if e != nil || got.Root == nil || got.Mapped != size || got.Copied != 0 || got.Sources[0].SHA256 != want {
				t.Fatal(got, e)
			}
			t.Logf("paged742 family=%s list=%d tail=%d mapped=%d wall=%s sha=%s", fam, sm.list.rows, sm.chunkCount(), got.Mapped, time.Since(at), want)
			files := []tree729Input{{"file", want, size}}
			digest := tree729Read(t, s, got.Root, files)
			if e = s.DeleteObject("src", "paged"); e != nil {
				t.Fatal(e)
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			zero := 0
			if _, e = pruneHistoryStore(dir, historyPruneOptions{Bucket: "src", KeepLast: &zero}, true); e != nil {
				t.Fatal(e)
			}
			gc, e := gcCollect(dir, true)
			if e != nil || gc.CurrentRootCount != 0 || gc.HistoricalRootCount != 0 || gc.FileTreeRootCount != 1 {
				t.Fatal(gc, e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			if tree729Read(t, s, got.Root, files) != digest {
				t.Fatal("post collection exact tree")
			}
			if v, e := s.Verify(true); e != nil || !v.OK() {
				t.Fatal(v, e)
			}
		})
	}
}
func TestBacklogPagedTreeFollowon742Bound(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("src"); e != nil {
		t.Fatal(e)
	}
	const size int64 = 129 << 20
	want := tree742Ingest(t, s, "paged", io.LimitReader(zeroReader{}, size), size)
	empty := tree742Ingest(t, s, "empty", bytes.NewReader(nil), 0)
	const count = 65536
	req := FileTreeObjectImportRequest{Version: 1, Entries: make([]FileTreeObjectImportEntry, 0, count+1)}
	prefix := strings.Repeat("n", 220)
	for i := range count {
		req.Entries = append(req.Entries, FileTreeObjectImportEntry{Path: fmt.Sprintf("%s%08x", prefix, i), Source: ComposeSource{Bucket: "src", Key: "empty"}, SHA256: empty})
	}
	req.Entries = append(req.Entries, FileTreeObjectImportEntry{Path: "paged", Source: ComposeSource{Bucket: "src", Key: "paged"}, SHA256: want})
	// First run cancels exactly at an intermediate native metadata flush,
	// before any root publication, rather than letting its staged rows escape.
	var flushes atomic.Int64
	ctx, cancel := context.WithCancel(context.Background())
	old := testHook
	defer func() { testHook = old }()
	testHook = func(point string) {
		if point == hookVolumeBlocksStored && flushes.Add(1) == 1 {
			cancel()
		}
	}
	res, e := s.FileTreeImportObjects(ctx, req)
	cancel()
	testHook = old
	if !errors.Is(e, context.Canceled) || res.Root != nil || flushes.Load() < 1 {
		t.Fatal("cancel after staged flush", e, res.Root, flushes.Load())
	}
	if ids, e := s.FileTrees(); e != nil || len(ids) != 0 {
		t.Fatal("partial root published", ids, e)
	}
	flushes.Store(0)
	testHook = func(point string) {
		if point == hookVolumeBlocksStored {
			flushes.Add(1)
		}
	}
	at := time.Now()
	res, e = s.FileTreeImportObjects(context.Background(), req)
	testHook = old
	if e != nil || res.Root == nil || res.Root.Counts.Files != count+1 || res.Root.Counts.Bytes != size || res.Mapped != size || res.Copied != 0 || flushes.Load() < 2 {
		t.Fatal("actual bounded native fold", e, res.Root, flushes.Load())
	}
	tree729Read(t, s, res.Root, []tree729Input{{fmt.Sprintf("%s%08x", prefix, 0), empty, 0}, {fmt.Sprintf("%s%08x", prefix, count-1), empty, 0}, {"paged", want, size}})
	if v, e := s.Verify(true); e != nil || !v.OK() {
		t.Fatal(v, e)
	}
	t.Logf("paged742 bounded metadata paths=%d actual_flushes=%d mapped=%d wall=%s cancel left no root", count+1, flushes.Load(), res.Mapped, time.Since(at))
}
