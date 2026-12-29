package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"strings"
	"testing"
	"time"
)

func TestBacklogNativeProjectAPI3864(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type file struct {
		Path, SHA string
		Size      int64
	}
	var tasks struct {
		Tasks []struct {
			Task  string
			Paths []file
		}
	}
	raw, e := os.ReadFile("/tmp/zs-resume/studies/3716/out/result.json")
	must(e)
	must(json.Unmarshal(raw, &tasks))
	base := "/workspace/scratch/59970b1bf780/zs-workset3718"
	var sourceFiles []file
	raw, e = os.ReadFile(filepath.Join(base, "manifest.json"))
	must(e)
	must(json.Unmarshal(raw, &sourceFiles))
	if len(sourceFiles) != 1050 || len(tasks.Tasks) != 18 {
		t.Fatal("actual source and tasks")
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	w, e := s.fileTreeNew()
	must(e)
	_, e = w.SyncDir(filepath.Join(base, "source"), "/", FileTreeSyncOptions{Checksum: true})
	must(e)
	// Actual source bytes plus controls for link membership and metadata.
	must(w.MkdirAll("/links", 0755))
	must(w.MkdirAll("/discard", 0755))
	original := "/" + sourceFiles[0].Path
	must(w.Link(original, "/links/one"))
	must(w.Link(original, "/discard/twin"))
	must(w.Symlink("../"+sourceFiles[0].Path, "/links/symbolic"))
	must(w.MkdirAll("/links/empty", 0700))
	must(w.SetXattr("/links/one", "user.workset", []byte("exact")))
	root, e := w.Commit()
	must(e)
	must(w.Close())
	rr, e := s.FileTreeOpenReader(root.Tree, root.Gen)
	must(e)
	prior, e := rr.Digest()
	must(e)
	must(rr.Close())
	// All compared unlink timestamps identical, while original source metadata
	// stays intact. No parallel tests from this test-only process.
	oldClock := ftNow
	ftNow = func() time.Time { return time.Unix(1798500000, 12345) }
	defer func() { ftNow = oldClock }()
	type trial struct {
		name  string
		paths []string
		files []file
	}
	var trials []trial
	for _, x := range tasks.Tasks {
		if x.Task == "gzip" || x.Task == "sqlite" || x.Task == "asyncio" || x.Task == "stats" {
			var p []string
			for _, f := range x.Paths {
				p = append(p, f.Path)
			}
			trials = append(trials, trial{x.Task, p, x.Paths})
		}
	}
	trials = append(trials, trial{"cross-link", []string{"links/one", "links/symbolic", "links/empty"}, []file{{Path: "links/one", SHA: sourceFiles[0].SHA, Size: sourceFiles[0].Size}}})
	var allPaths []string
	for _, f := range sourceFiles {
		allPaths = append(allPaths, f.Path)
	}
	trials = append(trials, trial{"dense", allPaths, sourceFiles}, trial{"empty", nil, nil})
	if len(trials) != 7 {
		t.Fatal("actual trial count")
	}
	type measurement struct {
		digest              [32]byte
		enumerated, removed int
		alloc               uint64
		elapsed             time.Duration
	}
	for ti, tr := range trials {
		keep := map[string]bool{"": true}
		for _, p := range tr.paths {
			if strings.HasPrefix(p, "/") || p == "" {
				t.Fatal("unexpected path")
			}
			keep[p] = true
			for p = path.Dir(p); p != "."; p = path.Dir(p) {
				keep[p] = true
			}
		}
		run := func(direct bool) measurement {
			source, e := s.FileTreeOpenReader(root.Tree, root.Gen)
			must(e)
			defer source.Close()
			var w *FileTree
			var z measurement
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			start := time.Now()
			if direct {
				out, e := s.FileTreeProject(root.Tree, root.Gen, tr.paths)
				must(e)
				w, e = s.FileTreeOpen(out.Tree, out.Gen)
				must(e)
				z.enumerated = int(out.Counts.Files + out.Counts.Dirs + out.Counts.Links)
				if out.Gen != 1 || out.OriginID != "" || out.ParentGen != 0 {
					t.Fatal("independent projection root")
				}
			} else {
				fork, e := s.FileTreeFork(root.Tree, root.Gen)
				must(e)
				w, e = s.FileTreeOpen(fork.Tree, fork.Gen)
				must(e)
				var prune func(string) error
				prune = func(rel string) error {
					xs, e := w.ReadDir("/" + rel)
					if e != nil {
						return e
					}
					z.enumerated += len(xs)
					for _, x := range xs {
						name := path.Join(rel, x.Path)
						if !keep[name] {
							if e = w.RemoveAll("/" + name); e != nil {
								return e
							}
							z.removed++
							continue
						}
						if x.Type.IsDir() {
							if e = prune(name); e != nil {
								return e
							}
						}
					}
					return nil
				}
				must(prune(""))
				// Pruning changes directory mtimes. Restore the exact source metadata
				// so both arms implement the same explicitly selected source semantics.
				for rel := range keep {
					i, e := source.Stat("/" + rel)
					must(e)
					if i.Type.IsDir() {
						must(w.SetAttr("/"+rel, FileTreeAttr{Mtime: &i.Mtime}))
					}
				}
			}
			z.elapsed = time.Since(start)
			runtime.ReadMemStats(&b)
			z.alloc = b.TotalAlloc - a.TotalAlloc
			out, e := w.Commit()
			must(e)
			must(w.Close())
			r, e := s.FileTreeOpenReader(out.Tree, out.Gen)
			must(e)
			z.digest, e = r.Digest()
			must(e)
			seen := map[string]bool{}
			expectedLinks := map[uint64]uint32{}
			for rel := range keep {
				i, e := source.Stat("/" + rel)
				must(e)
				expectedLinks[i.Ino]++
			}
			must(r.Walk("/", func(x FileTreeInfo) error {
				original, e := source.Stat("/" + x.Path)
				if e != nil {
					return e
				}
				if x.Type != original.Type || x.Mode != original.Mode || x.UID != original.UID || x.GID != original.GID || x.Size != original.Size || !x.Mtime.Equal(original.Mtime) || x.Target != original.Target || x.Device != original.Device || x.Nlink != expectedLinks[original.Ino] {
					return fmt.Errorf("selected source metadata or link count %s", x.Path)
				}
				want, e := source.Xattrs("/" + x.Path)
				if e != nil {
					return e
				}
				got, e := r.Xattrs("/" + x.Path)
				if e != nil {
					return e
				}
				if !reflect.DeepEqual(want, got) {
					return fmt.Errorf("selected source xattrs %s", x.Path)
				}
				if !keep[x.Path] {
					return fmt.Errorf("unwanted need=%s", x.Path)
				}
				seen[x.Path] = true
				return nil
			}))
			if len(seen) != len(keep) {
				t.Fatal("membership", len(seen), len(keep))
			}
			for _, x := range tr.files {
				f, e := r.Open("/" + x.Path)
				must(e)
				d := sha256.New()
				n, e := io.Copy(d, io.NewSectionReader(f, 0, x.Size))
				must(e)
				if n != x.Size || fmt.Sprintf("%x", d.Sum(nil)) != x.SHA {
					t.Fatal("body", x.Path)
				}
			}
			must(r.Close())
			if direct {
				var bundle bytes.Buffer
				_, e = s.FileTreeBundleExport(out.Tree, out.Gen, 0, &bundle)
				must(e)
				target, e := OpenStore(t.TempDir())
				must(e)
				receipt, e := target.FileTreeBundleImport(&bundle, false)
				must(e)
				got, e := target.FileTreeOpenReader(receipt.Root.Tree, receipt.Root.Gen)
				must(e)
				digest, e := got.Digest()
				must(e)
				if digest != z.digest {
					t.Fatal("portable direct projection digest")
				}
				must(got.Close())
				verify, e := target.Verify(true)
				must(e)
				if !verify.OK() {
					t.Fatal(verify.Issues)
				}
				must(target.Close())
			}
			return z
		}
		arms := [2]measurement{}
		for j := 0; j < 2; j++ {
			at := (ti + j) % 2
			arms[at] = run(at == 1)
		}
		if arms[0].digest != arms[1].digest {
			t.Fatal("visible digest differs", tr.name, arms[0].digest, arms[1].digest)
		}
		t.Logf("actual API %s exact digest=%x external enumerate=%d->%d delete calls=%d->%d alloc=%d->%d time=%s->%s", tr.name, arms[0].digest, arms[0].enumerated, arms[1].enumerated, arms[0].removed, arms[1].removed, arms[0].alloc, arms[1].alloc, arms[0].elapsed, arms[1].elapsed)
	}
	rr, e = s.FileTreeOpenReader(root.Tree, root.Gen)
	must(e)
	after, e := rr.Digest()
	must(e)
	must(rr.Close())
	if prior != after {
		t.Fatal("source mutated")
	}
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
}

func TestBacklogNativeProjectLifecycle3864(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	body, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	w, e := s.fileTreeNew()
	must(e)
	must(w.MkdirAll("/d", 0750))
	must(w.MkdirAll("/other", 0700))
	h, e := w.OpenFile("/d/f", os.O_CREATE|os.O_RDWR, 0600)
	must(e)
	_, e = h.WriteAt(body[:8192], 65536)
	must(e)
	must(h.Truncate(262145))
	must(h.Close())
	must(w.Link("/d/f", "/other/link"))
	must(w.SetXattr("/d/f", "user.origin", []byte("pinned")))
	must(w.Mknod("/special", os.ModeNamedPipe, 0600, 0))
	r1, e := w.Commit()
	must(e)
	must(w.MkdirAll("/new", 0755))
	r2, e := w.Commit()
	must(e)
	must(w.Close())
	before, e := s.FileTrees()
	must(e)
	for _, paths := range [][]string{{"../bad"}, {"missing"}, {"d/f/child"}, {"special"}} {
		if _, e = s.FileTreeProject(r1.Tree, r1.Gen, paths); e == nil {
			t.Fatal("invalid projection accepted", paths)
		}
		after, e := s.FileTrees()
		must(e)
		if !reflect.DeepEqual(before, after) {
			t.Fatal("failed projection visible", paths)
		}
	}
	// Hook observes actual staging-before-publication boundary while original
	// historical generation is pinned by the production reader.
	oldHook := testHook
	defer func() { testHook = oldHook }()
	var called bool
	var deleteErr error
	testHook = func(point string) {
		if point == hookVolumeBlocksStored && !called {
			called = true
			deleteErr = s.FileTreeDeleteGeneration(r1.Tree, r1.Gen)
		}
	}
	out, e := s.FileTreeProject(r1.Tree, r1.Gen, []string{"/d/f", "d//f", "/d", "/other/link", "/other"})
	must(e)
	testHook = oldHook
	if !called || !errors.Is(deleteErr, errVolumeBusy) {
		t.Fatal("source generation pin", called, deleteErr)
	}
	must(s.FileTreeDeleteGeneration(r1.Tree, r1.Gen))
	must(s.FileTreeDelete(r2.Tree))
	r, e := s.FileTreeOpenReader(out.Tree, out.Gen)
	must(e)
	defer r.Close()
	i, e := r.Stat("/d/f")
	must(e)
	j, e := r.Stat("/other/link")
	must(e)
	if i.Nlink != 2 || j.Ino != i.Ino || j.Nlink != 2 || i.Size != 262145 {
		t.Fatal("projected hardlinks", i, j)
	}
	f, e := r.Open("/other/link")
	must(e)
	b := make([]byte, 8192)
	n, e := f.ReadAt(b, 65536)
	must(e)
	if n != len(b) || !bytes.Equal(b, body[:8192]) {
		t.Fatal("source retired exact data")
	}
	if _, e = r.Stat("/new"); !errors.Is(e, os.ErrNotExist) {
		t.Fatal("historical selection", e)
	}
	xs, e := r.Xattrs("/d/f")
	must(e)
	if len(xs) != 1 || xs[0].Name != "user.origin" || !bytes.Equal(xs[0].Value, []byte("pinned")) {
		t.Fatal("preserved xattr", xs)
	}
	empty, e := s.FileTreeProject(out.Tree, out.Gen, nil)
	must(e)
	if empty.Counts.Dirs != 1 || empty.Counts.Files != 0 || empty.Counts.Bytes != 0 {
		t.Fatal("empty selection")
	}
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
}
