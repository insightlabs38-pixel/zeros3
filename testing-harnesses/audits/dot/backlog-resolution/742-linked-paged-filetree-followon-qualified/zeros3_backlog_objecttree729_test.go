package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

type tree729Input struct {
	path, sha string
	size      int64
}

func tree729Alloc(t *testing.T, root string) int64 {
	t.Helper()
	var n int64
	e := filepath.WalkDir(root, func(p string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		i, e := d.Info()
		if e != nil {
			return e
		}
		if s, ok := i.Sys().(*syscall.Stat_t); ok {
			n += s.Blocks * 512
		}
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	return n
}
func tree729Files(t *testing.T, path string) []tree729Input {
	t.Helper()
	b, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	var out []tree729Input
	for _, l := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		a := strings.SplitN(l, "\t", 3)
		if len(a) != 3 {
			t.Fatal(l)
		}
		n, e := strconv.ParseInt(a[0], 10, 64)
		if e != nil {
			t.Fatal(e)
		}
		out = append(out, tree729Input{a[2], a[1], n})
	}
	return out
}
func tree729Stream(t *testing.T, s *Store, w *FileTree, f tree729Input, sm *servedManifest) {
	t.Helper()
	h, e := w.OpenFile(f.path, os.O_CREATE|os.O_RDWR, 0600)
	if e != nil {
		t.Fatal(e)
	}
	sha := sha256.New()
	for at := int64(0); at < f.size; {
		end := min(f.size, at+1<<20)
		b, e := s.readServedRange(sm, at, end)
		if e != nil || int64(len(b)) != end-at {
			t.Fatal(e, len(b))
		}
		sha.Write(b)
		if n, e := h.WriteAt(b, at); e != nil || int64(n) != end-at {
			t.Fatal(n, e)
		}
		at = end
	}
	if hex.EncodeToString(sha.Sum(nil)) != f.sha {
		t.Fatal("source flat proof", f.path)
	}
	if e = h.Close(); e != nil {
		t.Fatal(e)
	}
}
func tree729Read(t *testing.T, s *Store, r *FileTreeRoot, files []tree729Input) [32]byte {
	t.Helper()
	rd, e := s.FileTreeOpenReader(r.Tree, r.Gen)
	if e != nil {
		t.Fatal(e)
	}
	defer rd.Close()
	for _, x := range files {
		f, e := rd.Open(x.path)
		if e != nil {
			t.Fatal(x.path, e)
		}
		h := sha256.New()
		n, e := io.Copy(h, io.NewSectionReader(f, 0, f.Info.Size))
		if e != nil || n != x.size || hex.EncodeToString(h.Sum(nil)) != x.sha {
			t.Fatal("exact independent file after source collection", x.path, n, e)
		}
	}
	if e = rd.Check(); e != nil {
		t.Fatal(e)
	}
	sum, e := rd.Digest()
	if e != nil {
		t.Fatal(e)
	}
	return sum
}
func TestBacklogNativeObjectTree729(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_729_ROOT")
	fixed := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, family := range []string{"A", "B"} {
		t.Run(family, func(t *testing.T) {
			files := tree729Files(t, filepath.Join(root, "ext94", "files"+family+".tsv"))
			tree := filepath.Join(root, "ext94", "tree"+family)
			for _, direct := range []bool{false, true} {
				t.Run(fmt.Sprintf("direct=%v", direct), func(t *testing.T) {
					dir := filepath.Join(t.TempDir(), "store")
					s, e := OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					defer s.Close()
					if e = s.CreateBucket("src"); e != nil {
						t.Fatal(e)
					}
					manifests := map[string]*servedManifest{}
					var logical int64
					for _, x := range files {
						logical += x.size
						b, e := os.ReadFile(filepath.Join(tree, x.path))
						if e != nil || int64(len(b)) != x.size || fmt.Sprintf("%x", sha256.Sum256(b)) != x.sha {
							t.Fatal("fixture", x.path, e)
						}
						release := s.beginOp()
						ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: x.size, overlapFlush: true})
						if e == nil {
							_, e = s.commitIngested("src", x.path, ing, "application/octet-stream", nil, putCondition{})
						}
						release()
						if e != nil {
							t.Fatal(e)
						}
						_, sm, e := s.headServed("src", x.path)
						if e != nil {
							t.Fatal(e)
						}
						manifests[x.path] = sm
					}
					before := tree729Alloc(t, dir)
					runtime.GC()
					var x, y runtime.MemStats
					runtime.ReadMemStats(&x)
					start := time.Now()
					var mapped, copied int64
					var r *FileTreeRoot
					if direct {
						mode := uint32(0600)
						req := FileTreeObjectImportRequest{Version: 1}
						for _, f := range files {
							req.Entries = append(req.Entries, FileTreeObjectImportEntry{Path: f.path, Source: ComposeSource{Bucket: "src", Key: f.path}, SHA256: f.sha, Mode: &mode, Mtime: &fixed})
						}
						got, err := s.FileTreeImportObjects(context.Background(), req)
						if err != nil {
							t.Fatal(err)
						}
						r, mapped, copied = got.Root, got.Mapped, got.Copied
						for i, x := range got.Sources {
							if x.Size != files[i].size || x.SHA256 != files[i].sha || x.Version == "" {
								t.Fatal("resolved identity", x)
							}
						}
					} else {
						w, err := s.fileTreeNew()
						if err != nil {
							t.Fatal(err)
						}
						defer w.Close()
						for _, f := range files {
							if p := filepath.ToSlash(filepath.Dir(f.path)); p != "." {
								if e = w.MkdirAll(p, 0755); e != nil {
									t.Fatal(e)
								}
							}
							tree729Stream(t, s, w, f, manifests[f.path])
							copied += f.size
							if e = w.SetAttr(f.path, FileTreeAttr{Mtime: &fixed}); e != nil {
								t.Fatal(e)
							}
						}
						r, e = w.Commit()
						if e != nil {
							t.Fatal(e)
						}
						if e = w.Close(); e != nil {
							t.Fatal(e)
						}
					}
					elapsed := time.Since(start)
					runtime.ReadMemStats(&y)
					after := tree729Alloc(t, dir)
					if mapped+copied != logical || direct && mapped < 45<<20 {
						t.Fatal("real mapping coverage", mapped, copied, logical)
					}
					sum := tree729Read(t, s, r, files)
					t.Logf("tree729 family=%s direct=%v logical=%d mapped=%d copied=%d disk_delta=%d wall=%s alloc=%d digest=%x", family, direct, logical, mapped, copied, after-before, elapsed, y.TotalAlloc-x.TotalAlloc, sum)
					// Scratch-only lifecycle: all source object names and retained history are removed;
					// destination FileTree root must independently own its mapped chunks.
					for _, f := range files {
						if e = s.DeleteObject("src", f.path); e != nil {
							t.Fatal(e)
						}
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
						t.Fatal("source retirement/root counts", gc, e)
					}
					s, e = OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					defer s.Close()
					if tree729Read(t, s, r, files) != sum {
						t.Fatal("post-GC exact visible tree")
					}
					if v, e := s.Verify(true); e != nil || !v.OK() {
						t.Fatal(v, e)
					}
				})
			}
		})
	}
}

func TestBacklogObjectTreeLifecycle729(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("src"); e != nil {
		t.Fatal(e)
	}
	write := func(k string, b []byte) *objectEntry {
		t.Helper()
		release := s.beginOp()
		defer release()
		ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
		if e != nil {
			t.Fatal(e)
		}
		if _, e = s.commitIngested("src", k, ing, "application/octet-stream", nil, putCondition{}); e != nil {
			t.Fatal(e)
		}
		x, e := s.lookupObject("src", k)
		if e != nil {
			t.Fatal(e)
		}
		return x
	}
	old := make([]byte, 1<<20)
	for i := range old {
		old[i] = byte(i*17 + i/997)
	}
	a := write("object", old)
	empty := write("empty", nil)
	small := []byte("inline")
	write("inline", small)
	entries, e := s.captureSnapshotEntries("src", "")
	if e != nil {
		t.Fatal(e)
	}
	snap := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "src", Entries: entries}
	if e = s.publishSnapshot(snap); e != nil {
		t.Fatal(e)
	}
	fresh := bytes.Repeat([]byte("current"), 80000)
	b := write("object", fresh)
	sha := func(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
	mode := uint32(0601)
	mt := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	req := FileTreeObjectImportRequest{Version: 1, Entries: []FileTreeObjectImportEntry{
		{Path: "/a/./old", Source: ComposeSource{Bucket: "src", Key: "object", Version: a.manifestUUID, ETag: a.etag}, SHA256: sha(old), Mode: &mode, Mtime: &mt},
		{Path: "a/snapshot", Source: ComposeSource{Snapshot: snap.SnapshotID, Key: "object"}, SHA256: sha(old)},
		{Path: "new", Source: ComposeSource{Bucket: "src", Key: "object", ETag: b.etag}, SHA256: sha(fresh)},
		{Path: "empty", Source: ComposeSource{Bucket: "src", Key: "empty", Version: empty.manifestUUID}, SHA256: sha(nil)},
		{Path: "small", Source: ComposeSource{Bucket: "src", Key: "inline"}, SHA256: sha(small)},
	}}
	raw, e := json.Marshal(req)
	if e != nil {
		t.Fatal(e)
	}
	var out bytes.Buffer
	if e = s.treeCommand("object-import", []string{"-"}, treeArgs{}, bytes.NewReader(raw), &out); e != nil {
		t.Fatal(e)
	}
	var wire struct {
		Root struct {
			Tree string `json:"tree"`
			Gen  uint64 `json:"generation"`
		} `json:"root"`
		Mapped  int64             `json:"mapped_bytes"`
		Copied  int64             `json:"copied_bytes"`
		Sources []ComposeResolved `json:"sources"`
	}
	if e = json.Unmarshal(out.Bytes(), &wire); e != nil {
		t.Fatal(e)
	}
	if wire.Root.Tree == "" || wire.Root.Gen != 1 || wire.Mapped != int64(2*len(old)+len(fresh)) || wire.Copied != int64(len(small)) {
		t.Fatal(out.String())
	}
	res := FileTreeObjectImportResult{Root: &FileTreeRoot{Tree: wire.Root.Tree, Gen: wire.Root.Gen}, Sources: wire.Sources}
	if res.Sources[0].Version != a.manifestUUID || res.Sources[1].Version != a.manifestUUID || res.Sources[2].Version != b.manifestUUID {
		t.Fatal(res.Sources)
	}
	files := []tree729Input{{"a/old", sha(old), int64(len(old))}, {"a/snapshot", sha(old), int64(len(old))}, {"new", sha(fresh), int64(len(fresh))}, {"empty", sha(nil), 0}, {"small", sha(small), int64(len(small))}}
	root := res.Root
	original := tree729Read(t, s, root, files)
	r, e := s.FileTreeOpenReader(root.Tree, root.Gen)
	if e != nil {
		t.Fatal(e)
	}
	info, e := r.Stat("a/old")
	if e != nil || info.Mode != mode || !info.Mtime.Equal(mt) {
		t.Fatal(info, e)
	}
	r.Close()
	add := FileTreeObjectImportEntry{Path: "extra", Source: ComposeSource{Bucket: "src", Key: "inline"}, SHA256: sha(small)}
	existing := FileTreeObjectImportRequest{Version: 1, Tree: root.Tree, Expect: 1, Entries: []FileTreeObjectImportEntry{add}}
	fail := func(q FileTreeObjectImportRequest, ctx context.Context, want error) {
		t.Helper()
		res, e := s.FileTreeImportObjects(ctx, q)
		if e == nil || res.Root != nil || want != nil && !errors.Is(e, want) {
			t.Fatal("unexpected result", res, e, want)
		}
		rr, e := s.FileTreeOpenReader(root.Tree, 0)
		if e != nil || rr.root.Gen != 1 {
			t.Fatal("head changed", e)
		}
		rr.Close()
		ids, e := s.FileTrees()
		if e != nil || len(ids) != 1 {
			t.Fatal("unexpected root", ids, e)
		}
	}
	wrong := add
	wrong.Path = "wrong"
	wrong.SHA256 = sha(old)
	q := existing
	q.Entries = []FileTreeObjectImportEntry{add, wrong}
	fail(q, context.Background(), errComposeSum)
	q = existing
	q.Entries = []FileTreeObjectImportEntry{add, {Path: "/extra/./", Source: add.Source}}
	fail(q, context.Background(), os.ErrExist)
	q = existing
	q.Expect = 99
	fail(q, context.Background(), errVolumeConflict)
	q = existing
	q.Tree = ""
	q.Expect = 0
	q.Entries = []FileTreeObjectImportEntry{wrong}
	fail(q, context.Background(), errComposeSum)
	stale := add
	stale.Source.ETag = "not-current"
	q = existing
	q.Entries = []FileTreeObjectImportEntry{stale}
	fail(q, context.Background(), errComposeStale)
	bad := add
	bad.Path = "a/../bad"
	q = existing
	q.Entries = []FileTreeObjectImportEntry{bad}
	fail(q, context.Background(), nil)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	fail(existing, ctx, context.Canceled)
	res, e = s.FileTreeImportObjects(context.Background(), existing)
	if e != nil || res.Root.Gen != 2 {
		t.Fatal(res, e)
	}
	if tree729Read(t, s, root, files) != original {
		t.Fatal("old generation changed")
	}
	files = append(files, tree729Input{"extra", sha(small), int64(len(small))})
	tree729Read(t, s, res.Root, files)
	w, e := s.FileTreeOpen(root.Tree, 2)
	if e != nil {
		t.Fatal(e)
	}
	defer w.Close()
	f, e := w.OpenFile("a/old", os.O_RDWR, 0)
	if e != nil {
		t.Fatal(e)
	}
	if n, e := f.WriteAt([]byte("tail"), int64(len(old))); e != nil || n != 4 {
		t.Fatal(n, e)
	}
	if e = f.Close(); e != nil {
		t.Fatal(e)
	}
	edited, e := w.Commit()
	if e != nil || edited.Gen != 3 {
		t.Fatal(edited, e)
	}
	files[0].size += 4
	files[0].sha = sha(append(bytes.Clone(old), []byte("tail")...))
	tree729Read(t, s, edited, files)
}
