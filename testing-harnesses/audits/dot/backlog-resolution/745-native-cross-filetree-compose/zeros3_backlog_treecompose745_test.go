package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

type tree745Source struct {
	r      *FileTreeReader
	prefix string
}
type tree745Stats struct {
	mapped, copied, physical    int64
	files, aliases, dirs, links int
}

func tree745Attrs(w *FileTree, path string, i FileTreeInfo) error {
	return w.SetAttr(path, FileTreeAttr{Mode: &i.Mode, UID: &i.UID, GID: &i.GID, Mtime: &i.Mtime})
}
func tree745Compose(s *Store, sources []tree745Source, direct bool) (*FileTreeRoot, tree745Stats, error) {
	var st tree745Stats
	release := s.beginOp()
	defer release()
	w, e := s.fileTreeNew()
	if e != nil {
		return nil, st, e
	}
	defer w.Close()
	handles := &packHandles{scratch: true}
	defer handles.close()
	seen := map[[32]byte]int64{}
	for _, src := range sources {
		if direct && src.r.st.s != s {
			return nil, st, fmt.Errorf("direct reference requires same store")
		}
		var dirs []FileTreeInfo
		aliases := map[uint64]string{}
		e = src.r.Walk("", func(i FileTreeInfo) error {
			path := src.prefix
			if i.Path != "" {
				path += "/" + i.Path
			}
			switch i.Type {
			case fs.ModeDir:
				if e := w.MkdirAll(path, i.Mode); e != nil {
					return e
				}
				i.Path = path
				dirs = append(dirs, i)
				st.dirs++
				return nil
			case fs.ModeSymlink, 0:
			default:
				return fmt.Errorf("unsupported source type %v", i.Type)
			}
			if first, ok := aliases[i.Ino]; ok {
				if e := w.Link(first, path); e != nil {
					return e
				}
				st.aliases++
				return tree745Attrs(w, path, i)
			}
			aliases[i.Ino] = path
			if i.Type == fs.ModeSymlink {
				if e := w.Symlink(i.Target, path); e != nil {
					return e
				}
				st.links++
				return tree745Attrs(w, path, i)
			}
			if direct {
				ext, e := src.r.st.view.extents(i.Ino, 0, i.Size)
				if e != nil {
					return e
				}
				var end int64
				for _, row := range ext {
					if row.flags == ftWoven {
						return fmt.Errorf("woven root mapping is outside reference scope")
					}
					if row.start() < end || row.end > i.Size {
						return fmt.Errorf("source extent geometry")
					}
					end = row.end
					row.chunks(func(sum [32]byte, n int64) {
						if e != nil {
							return
						}
						if z, ok := seen[sum]; ok {
							if z != n {
								e = fmt.Errorf("same digest different length")
							}
							return
						}
						if !s.knownPresent(sum, int(n)) {
							e = fmt.Errorf("physical chunk not available")
							return
						}
						b, err := s.casReadH(sum, nil, handles)
						if err != nil || int64(len(b)) != n || sha256.Sum256(b) != sum {
							e = fmt.Errorf("physical proof %v", err)
							return
						}
						if len(seen) < 4096 {
							seen[sum] = n
						}
						st.physical += n
					})
					if e != nil {
						return e
					}
				}
				e = w.write(func() error {
					if i.Size > ftMaxBytes-w.counts.Bytes {
						return syscall.ENOSPC
					}
					parent, name, e := w.free("compose reference", path)
					if e != nil {
						return e
					}
					node := ftNew(ftFile, i.Mode)
					node.size = i.Size
					ino, e := w.add(parent, name, node)
					if e != nil {
						return e
					}
					for _, row := range ext {
						w.st.view.delta.set(ftExtentKey(ino, row.end), row.encode())
					}
					w.counts.Bytes += i.Size
					return nil
				})
				if e != nil {
					return e
				}
				st.mapped += i.Size
			} else {
				rd, e := src.r.openInfo(i)
				if e != nil {
					return e
				}
				f, e := w.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_RDWR, i.Mode)
				if e != nil {
					return e
				}
				buffer := make([]byte, min(int64(1<<20), max(i.Size, 1)))
				for at := int64(0); at < i.Size; {
					n := min(int64(len(buffer)), i.Size-at)
					k, e := rd.ReadAt(buffer[:n], at)
					if e != nil || int64(k) != n {
						f.Close()
						return fmt.Errorf("source full read %v", e)
					}
					k, e = f.WriteAt(buffer[:n], at)
					if e != nil || int64(k) != n {
						f.Close()
						return fmt.Errorf("destination write %v", e)
					}
					at += n
				}
				if e = f.Close(); e != nil {
					return e
				}
				st.copied += i.Size
			}
			st.files++
			return tree745Attrs(w, path, i)
		})
		if e != nil {
			return nil, st, e
		}
		for i := len(dirs) - 1; i >= 0; i-- {
			if e = tree745Attrs(w, dirs[i].Path, dirs[i]); e != nil {
				return nil, st, e
			}
		}
	}
	fixed := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	if e = w.SetAttr("", FileTreeAttr{Mtime: &fixed}); e != nil {
		return nil, st, e
	}
	r, e := w.Commit()
	return r, st, e
}
func tree745Allocated(dir string) (int64, error) {
	var n int64
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		info, e := d.Info()
		if e != nil {
			return e
		}
		if st, ok := info.Sys().(*syscall.Stat_t); ok {
			n += st.Blocks * 512
		}
		return nil
	})
	return n, err
}
func TestBacklogNativeTreeCompose745(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_745_ROOT")
	var want [32]byte
	for _, mode := range []int{0, 1, 2} {
		direct := mode != 0
		t.Run(fmt.Sprintf("mode=%d", mode), func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer func() { s.Close() }()
			var sources []tree745Source
			fixed := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
			for _, fam := range []string{"A", "B"} {
				w, e := s.fileTreeNew()
				if e != nil {
					t.Fatal(e)
				}
				if _, e = w.SyncDir(filepath.Join(root, "ext94", "tree"+fam), "", FileTreeSyncOptions{}); e != nil {
					t.Fatal(e)
				}
				if e = w.MkdirAll("extra", 0755); e != nil {
					t.Fatal(e)
				}
				i, e := w.Stat("src/old.go")
				if e != nil {
					t.Fatal(e)
				}
				if e = w.Link("src/old.go", "extra/alias"); e != nil {
					t.Fatal(e)
				}
				if e = w.SetAttr("src/old.go", FileTreeAttr{Mtime: &i.Mtime}); e != nil {
					t.Fatal(e)
				}
				if e = w.Clone("src/new.go", "extra/clone"); e != nil {
					t.Fatal(e)
				}
				if e = w.Symlink("../src/new.go", "extra/link"); e != nil {
					t.Fatal(e)
				}
				if e = w.SetAttr("extra/link", FileTreeAttr{Mtime: &fixed}); e != nil {
					t.Fatal(e)
				}
				f, e := w.OpenFile("extra/sparse", os.O_CREATE|os.O_RDWR, 0600)
				if e != nil {
					t.Fatal(e)
				}
				if _, e = f.WriteAt(bytes.Repeat([]byte(fam), 4096), 8<<20); e != nil {
					t.Fatal(e)
				}
				if e = f.Truncate(16 << 20); e != nil {
					t.Fatal(e)
				}
				f.Close()
				for _, k := range []string{"extra", "src", "extra/sparse", ""} {
					if e = w.SetAttr(k, FileTreeAttr{Mtime: &fixed}); e != nil {
						t.Fatal(e)
					}
				}
				r, e := w.Commit()
				if e != nil {
					t.Fatal(e)
				}
				w.Close()
				rd, e := s.FileTreeOpenReader(r.Tree, r.Gen)
				if e != nil {
					t.Fatal(e)
				}
				defer rd.Close()
				if e = rd.Check(); e != nil {
					t.Fatal(e)
				}
				sources = append(sources, tree745Source{rd, fam})
			}
			before, e := tree745Allocated(dir)
			if e != nil {
				t.Fatal(e)
			}
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			at := time.Now()
			var r *FileTreeRoot
			var st tree745Stats
			if mode == 2 {
				req := FileTreeComposeRequest{Version: 1, RootAttrs: &FileTreeAttr{Mtime: &fixed}}
				for _, src := range sources {
					rt := src.r.Root()
					req.Sources = append(req.Sources, FileTreeComposePart{Tree: rt.Tree, Generation: rt.Gen, Commitment: fmt.Sprintf("%x", rt.commit), Destination: src.prefix})
				}
				got, err := s.FileTreeCompose(context.Background(), req)
				e = err
				if e == nil {
					r = got.Root
					st.mapped, st.copied = got.Mapped, got.Copied
					if r != nil {
						st.files, st.dirs, st.links = int(r.Counts.Files), int(r.Counts.Dirs)-1, int(r.Counts.Links)
					}
					if r == nil || len(got.Sources) != 2 || got.Copied != 0 {
						t.Fatal(got)
					}
					for j, x := range got.Sources {
						if x.Generation != req.Sources[j].Generation || x.Commitment != req.Sources[j].Commitment {
							t.Fatal("resolved source identity", x)
						}
					}
				}
			} else {
				r, st, e = tree745Compose(s, sources, direct)
			}
			if e != nil {
				t.Fatal(e)
			}
			elapsed := time.Since(at)
			runtime.ReadMemStats(&b)
			after, e := tree745Allocated(dir)
			if e != nil {
				t.Fatal(e)
			}
			dest, e := s.FileTreeOpenReader(r.Tree, r.Gen)
			if e != nil {
				t.Fatal(e)
			}
			for _, src := range sources {
				linkGroups := map[uint64]uint64{}
				e = src.r.Walk("", func(i FileTreeInfo) error {
					path := src.prefix
					if i.Path != "" {
						path += "/" + i.Path
					}
					j, e := dest.Stat(path)
					if e != nil {
						return e
					}
					if i.Mode != j.Mode || i.Type != j.Type || i.Size != j.Size || i.UID != j.UID || i.GID != j.GID || !i.Mtime.Equal(j.Mtime) || i.Target != j.Target || i.Nlink != j.Nlink {
						return fmt.Errorf("metadata differs %s: %+v %+v", path, i, j)
					}
					if old, ok := linkGroups[i.Ino]; ok {
						if old != j.Ino {
							return fmt.Errorf("hardlink topology differs")
						}
						if mode == 2 {
							st.aliases++
						}
					}
					linkGroups[i.Ino] = j.Ino
					if i.Type == 0 && strings.HasSuffix(i.Path, "extra/sparse") {
						f, e := src.r.openInfo(i)
						if e != nil {
							return e
						}
						g, e := dest.openInfo(j)
						if e != nil {
							return e
						}
						h1, h2 := sha256.New(), sha256.New()
						if n, e := io.Copy(h1, io.NewSectionReader(f, 0, i.Size)); e != nil || n != i.Size {
							return fmt.Errorf("source sparse read %v", e)
						}
						if n, e := io.Copy(h2, io.NewSectionReader(g, 0, j.Size)); e != nil || n != j.Size || !bytes.Equal(h1.Sum(nil), h2.Sum(nil)) {
							return fmt.Errorf("sparse content")
						}
						if direct {
							a, e := src.r.st.view.extents(i.Ino, 0, i.Size)
							if e != nil {
								return e
							}
							b, e := dest.st.view.extents(j.Ino, 0, j.Size)
							if e != nil || len(a) != len(b) {
								return fmt.Errorf("direct sparse extent count")
							}
							for k := range a {
								if a[k].end != b[k].end || !bytes.Equal(a[k].encode(), b[k].encode()) {
									return fmt.Errorf("direct sparse extent geometry")
								}
							}
						}
					}
					return nil
				})
				if e != nil {
					t.Fatal(e)
				}
			}
			digest, e := dest.Digest()
			if e != nil {
				t.Fatal(e)
			}
			if !direct {
				want = digest
			} else if digest != want {
				t.Fatalf("stock/direct complete logical digest %x != %x", digest, want)
			}
			if e = dest.Check(); e != nil {
				t.Fatal(e)
			}
			dest.Close()
			t.Logf("treecompose745 mode=%d files=%d aliases=%d dirs=%d links=%d mapped=%d copied=%d physical_checked=%d alloc=%d disk_delta=%d wall=%s digest=%x", mode, st.files, st.aliases, st.dirs, st.links, st.mapped, st.copied, st.physical, b.TotalAlloc-a.TotalAlloc, after-before, elapsed, digest)
			for _, src := range sources {
				id := src.r.Root().Tree
				src.r.Close()
				if e = s.FileTreeDelete(id); e != nil {
					t.Fatal(e)
				}
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			gc, e := gcCollect(dir, true)
			if e != nil || gc.FileTreeRootCount != 1 {
				t.Fatal(gc, e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			dest, e = s.FileTreeOpenReader(r.Tree, r.Gen)
			if e != nil {
				t.Fatal(e)
			}
			defer dest.Close()
			if d, e := dest.Digest(); e != nil || d != digest {
				t.Fatal("post-GC complete tree", d, e)
			}
			if e = dest.Check(); e != nil {
				t.Fatal(e)
			}
			if v, e := s.Verify(true); e != nil || !v.OK() {
				t.Fatal(v, e)
			}
		})
	}
}

func TestBacklogTreeComposeLifecycle745(t *testing.T) {
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { s.Close() }()
	w, e := s.fileTreeNew()
	if e != nil {
		t.Fatal(e)
	}
	if e = w.Mkdir("sub", 0755); e != nil {
		t.Fatal(e)
	}
	data := bytes.Repeat([]byte("ordinary"), 4096)
	f, e := w.OpenFile("sub/a", os.O_CREATE|os.O_RDWR, 0600)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = f.WriteAt(data, 0); e != nil {
		t.Fatal(e)
	}
	f.Close()
	if e = w.Link("sub/a", "sub/b"); e != nil {
		t.Fatal(e)
	}
	if e = w.Link("sub/a", "outside"); e != nil {
		t.Fatal(e)
	}
	if e = w.Symlink("a", "sub/link"); e != nil {
		t.Fatal(e)
	}
	release := s.beginOp()
	u := bytes.Repeat([]byte{1, 2, 3, 4}, 1024)
	v := bytes.Repeat([]byte{5, 6, 7, 8}, 1024)
	a, e := s.casWrite(u)
	if e != nil {
		release()
		t.Fatal(e)
	}
	b, e := s.casWrite(v)
	if e != nil {
		release()
		t.Fatal(e)
	}
	weave := (&ftWeave{lanes: []ftLane{{run: 4, stride: 4, start: 0}, {run: 4, stride: 4, start: int64(len(u))}}, src: []ftSource{{sum: a, clen: int64(len(u)), n: int64(len(u))}, {sum: b, clen: int64(len(v)), n: int64(len(v))}}}).seal()
	expected := make([]byte, 0, len(u)+len(v))
	for i := 0; i < len(u); i += 4 {
		expected = append(expected, u[i:i+4]...)
		expected = append(expected, v[i:i+4]...)
	}
	f, e = w.OpenFile("sub/woven", os.O_CREATE|os.O_RDWR, 0644)
	if e != nil {
		release()
		t.Fatal(e)
	}
	if e = f.mapRange(0, int64(len(expected)), []ftExt{{end: int64(len(expected)), n: int64(len(expected)), flags: ftWoven, weave: weave}}); e != nil {
		release()
		t.Fatal(e)
	}
	f.Close()
	source, e := w.Commit()
	release()
	if e != nil || !source.woven {
		t.Fatal(source, e)
	}
	w.Close()
	fixed := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	req := FileTreeComposeRequest{Version: 1, RootAttrs: &FileTreeAttr{Mtime: &fixed}, Sources: []FileTreeComposePart{
		{Tree: source.Tree, Generation: source.Gen, Commitment: fmt.Sprintf("%x", source.commit), Path: "sub", Destination: "/new/./picked"},
		{Tree: source.Tree, Generation: source.Gen, Path: "outside", Destination: "copy"},
	}}
	got, e := s.FileTreeCompose(context.Background(), req)
	if e != nil || got.Root == nil || !got.Root.woven || got.Copied != 0 || got.Mapped != int64(2*len(data)+len(expected)) {
		t.Fatal(got, e)
	}
	root := got.Root
	if got.Sources[0].Destination != "new/picked" {
		t.Fatal(got.Sources)
	}
	rd, e := s.FileTreeOpenReader(root.Tree, root.Gen)
	if e != nil {
		t.Fatal(e)
	}
	one, e := rd.Stat("new/picked/a")
	if e != nil {
		t.Fatal(e)
	}
	two, e := rd.Stat("new/picked/b")
	if e != nil {
		t.Fatal(e)
	}
	copyi, e := rd.Stat("copy")
	if e != nil {
		t.Fatal(e)
	}
	if one.Ino != two.Ino || one.Nlink != 2 || copyi.Ino == one.Ino || copyi.Nlink != 1 {
		t.Fatal("selected hardlink semantics", one, two, copyi)
	}
	link, e := rd.Stat("new/picked/link")
	if e != nil || link.Target != "a" || link.Type != fs.ModeSymlink {
		t.Fatal(link, e)
	}
	wf, e := rd.Open("new/picked/woven")
	if e != nil {
		t.Fatal(e)
	}
	p := make([]byte, len(expected))
	if n, e := wf.ReadAt(p, 0); e != nil || n != len(p) || !bytes.Equal(p, expected) {
		t.Fatal("woven exact", n, e)
	}
	ext, e := rd.st.view.extents(wf.Info.Ino, 0, wf.Info.Size)
	if e != nil || len(ext) != 1 || ext[0].flags != ftWoven {
		t.Fatal(ext, e)
	}
	if e = rd.Check(); e != nil {
		t.Fatal(e)
	}
	digest, e := rd.Digest()
	if e != nil {
		t.Fatal(e)
	}
	rd.Close()
	existing := FileTreeComposeRequest{Version: 1, Tree: root.Tree, Expect: root.Gen, Sources: []FileTreeComposePart{{Tree: source.Tree, Generation: source.Gen, Path: "outside", Destination: "added"}}}
	fail := func(q FileTreeComposeRequest, ctx context.Context, want error) {
		t.Helper()
		res, e := s.FileTreeCompose(ctx, q)
		if e == nil || res.Root != nil || want != nil && !errors.Is(e, want) {
			t.Fatal("unexpected failure semantics", res, e, want)
		}
		rr, e := s.FileTreeOpenReader(root.Tree, 0)
		if e != nil || rr.root.Gen != root.Gen {
			t.Fatal("head changed", e)
		}
		d, e := rr.Digest()
		rr.Close()
		if e != nil || d != digest {
			t.Fatal("unchanged tree", e)
		}
		ids, e := s.FileTrees()
		if e != nil || len(ids) != 2 {
			t.Fatal("partial new tree", ids, e)
		}
	}
	q := existing
	q.Sources = append(slices.Clone(q.Sources), FileTreeComposePart{Tree: source.Tree, Path: "outside", Destination: "copy"})
	fail(q, context.Background(), os.ErrExist)
	q = existing
	q.Tree = ""
	q.Expect = 0
	q.Sources = append(slices.Clone(q.Sources), q.Sources[0])
	fail(q, context.Background(), os.ErrExist)
	q = existing
	q.Tree = ""
	q.Expect = 0
	q.Sources = []FileTreeComposePart{{Tree: source.Tree, Path: "sub", Destination: "nested"}, {Tree: source.Tree, Path: "outside", Destination: "nested/child"}}
	fail(q, context.Background(), os.ErrExist)
	q = existing
	q.Expect = 99
	fail(q, context.Background(), errVolumeConflict)
	q = existing
	q.Sources = slices.Clone(q.Sources)
	q.Sources[0].Commitment = fmt.Sprintf("%064x", 0)
	fail(q, context.Background(), errComposeStale)
	q = existing
	q.Sources = slices.Clone(q.Sources)
	q.Sources[0].Destination = "a/../bad"
	fail(q, context.Background(), nil)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	fail(existing, ctx, context.Canceled)
	// Actual CLI handler accepts an exact same-tree old-generation source and
	// publishes one new generation, preserving the existing old reader.
	existing.Sources = []FileTreeComposePart{{Tree: root.Tree, Generation: root.Gen, Path: "new/picked", Destination: "duplicate"}}
	wire, e := json.Marshal(existing)
	if e != nil {
		t.Fatal(e)
	}
	var out bytes.Buffer
	if e = s.treeCommand("compose", []string{"-"}, treeArgs{}, bytes.NewReader(wire), &out); e != nil {
		t.Fatal(e)
	}
	rr, e := s.FileTreeOpenReader(root.Tree, 0)
	if e != nil || rr.root.Gen != root.Gen+1 || !rr.root.woven {
		t.Fatal(rr, e)
	}
	d, e := rr.Digest()
	if e != nil {
		t.Fatal(e)
	}
	rr.Close()
	if e = s.FileTreeDelete(source.Tree); e != nil {
		t.Fatal(e)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	if _, e = gcCollect(dir, true); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	rr, e = s.FileTreeOpenReader(root.Tree, 0)
	if e != nil {
		t.Fatal(e)
	}
	defer rr.Close()
	if x, e := rr.Digest(); e != nil || x != d {
		t.Fatal("post GC exact composed tree", e)
	}
	for _, k := range []string{"duplicate/woven", "new/picked/woven"} {
		f, e := rr.Open(k)
		if e != nil {
			t.Fatal(e)
		}
		p := make([]byte, len(expected))
		if n, e := f.ReadAt(p, 0); e != nil || n != len(p) || !bytes.Equal(p, expected) {
			t.Fatal(k, n, e)
		}
	}
	if e = rr.Check(); e != nil {
		t.Fatal(e)
	}
	if v, e := s.Verify(true); e != nil || !v.OK() {
		t.Fatal(v, e)
	}
}

func TestBacklogTreeComposeMissing745(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	body := bytes.Repeat([]byte("owned local fixture"), 1024)
	release := s.beginOp()
	sum, e := s.casWrite(body)
	if e != nil {
		release()
		t.Fatal(e)
	}
	w, e := s.fileTreeNew()
	if e != nil {
		release()
		t.Fatal(e)
	}
	f, e := w.OpenFile("data", os.O_CREATE|os.O_RDWR, 0600)
	if e != nil {
		release()
		t.Fatal(e)
	}
	n := int64(len(body))
	if e = f.mapRange(0, n, []ftExt{{end: n, n: n, flags: ftChunkOp, sum: sum, clen: n}}); e != nil {
		release()
		t.Fatal(e)
	}
	f.Close()
	source, e := w.Commit()
	release()
	if e != nil {
		t.Fatal(e)
	}
	w.Close()
	// Only an owned disposable chunk is removed to exercise ordinary-reader
	// unavailability after physical proof refuses. Restore exact bytes afterwards.
	path := s.chunkPath(sum)
	if _, e = os.Stat(path); e != nil {
		t.Fatal("fixture loose chunk expected", e)
	}
	if e = os.Remove(path); e != nil {
		t.Fatal(e)
	}
	got, e := s.FileTreeCompose(context.Background(), FileTreeComposeRequest{Version: 1, Sources: []FileTreeComposePart{{Tree: source.Tree, Path: "data", Destination: "copied"}}})
	if e == nil || got.Root != nil {
		t.Fatal("missing source accepted", got, e)
	}
	if ids, e := s.FileTrees(); e != nil || len(ids) != 1 {
		t.Fatal("partial destination root", ids, e)
	}
	if restored, e := s.casWrite(body); e != nil || restored != sum {
		t.Fatal("restore exact fixture", e)
	}
	rd, e := s.FileTreeOpenReader(source.Tree, source.Gen)
	if e != nil {
		t.Fatal(e)
	}
	defer rd.Close()
	rf, e := rd.Open("data")
	if e != nil {
		t.Fatal(e)
	}
	b := make([]byte, len(body))
	if n, e := rf.ReadAt(b, 0); e != nil || n != len(b) || !bytes.Equal(b, body) {
		t.Fatal("restored source", n, e)
	}
	if v, e := s.Verify(true); e != nil || !v.OK() {
		t.Fatal(v, e)
	}
}
