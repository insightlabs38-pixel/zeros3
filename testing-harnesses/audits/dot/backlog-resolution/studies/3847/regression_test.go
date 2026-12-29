package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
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

func TestBacklogNativeDirectWorkset3847(t *testing.T) {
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
				w, e = s.fileTreeNew()
				must(e)
				must(w.write(func() error { return directWorksetRows3847(w, source, keep, &z.enumerated) }))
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
		t.Logf("actual %s exact digest=%x external enumerate=%d->%d delete calls=%d->%d alloc=%d->%d time=%s->%s", tr.name, arms[0].digest, arms[0].enumerated, arms[1].enumerated, arms[0].removed, arms[1].removed, arms[0].alloc, arms[1].alloc, arms[0].elapsed, arms[1].elapsed)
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

// Test-only selected native row construction. The actual committed source remains
// held and available while staging; this is not a production concurrent GC proof.
func directWorksetRows3847(w *FileTree, source *FileTreeReader, keep map[string]bool, selected *int) error {
	if source.root.woven || w.head.Gen != 0 {
		return fmt.Errorf("ordinary new projection scope")
	}
	type chosen struct {
		ino uint64
		typ uint8
		in  ftInode
	}
	byPath := map[string]chosen{}
	byInode := map[uint64]ftInode{}
	linkCounts := map[uint64]uint32{}
	var rels []string
	for p := range keep {
		rels = append(rels, p)
	}
	sort.Strings(rels)
	w.counts = FileTreeCounts{}
	w.nextIno = source.root.nextIno
	w.meta = source.root.meta
	for _, rel := range rels {
		if rel != "" && (path.Clean(rel) != rel || strings.HasPrefix(rel, "/") || strings.HasPrefix(rel, "../") || rel == "..") {
			return fmt.Errorf("selected relative path")
		}
		ino, typ, e := source.st.lookup("project", "/"+rel)
		if e != nil {
			return e
		}
		in, e := source.st.inode(ino)
		if e != nil {
			return e
		}
		if in.typ != typ {
			return fmt.Errorf("selected entry/inode type")
		}
		byPath[rel] = chosen{ino, typ, in}
		if rel != "" {
			par := path.Dir(rel)
			if par == "." {
				par = ""
			}
			parent, ok := byPath[par]
			if !ok || parent.typ != ftDir {
				return fmt.Errorf("missing selected ancestor")
			}
			if typ == ftDir && in.parent != parent.ino {
				return fmt.Errorf("selected parent mismatch")
			}
			w.st.view.delta.set(ftEntryKey(parent.ino, path.Base(rel)), ftEncodeEntry(typ, ino))
		} else if ino != ftRootIno || typ != ftDir {
			return fmt.Errorf("selected root")
		}
		linkCounts[ino]++
		if _, seen := byInode[ino]; seen {
			continue
		}
		byInode[ino] = in
		*selected++
		switch typ {
		case ftDir:
			w.counts.Dirs++
		case ftFile:
			w.counts.Files++
			w.counts.Bytes += in.size
			ext, e := source.st.view.extents(ino, 0, ftMaxFile)
			if e != nil {
				return e
			}
			for _, x := range ext {
				if x.flags == ftWoven || x.end > in.size {
					return fmt.Errorf("nonordinary selected extent")
				}
				w.st.view.delta.set(ftExtentKey(ino, x.end), x.encode())
			}
		case ftLink:
			w.counts.Links++
		default:
			return fmt.Errorf("special projection held")
		}
		if w.meta {
			xs, e := source.st.view.xattrs(ino)
			if e != nil {
				return e
			}
			for _, x := range xs {
				w.st.view.delta.set(ftXattrKey(ino, x.Name), append([]byte{1}, x.Value...))
			}
		}
	}
	for ino, in := range byInode {
		n := linkCounts[ino]
		if in.typ == ftDir {
			if n != 1 || in.nlink != 1 {
				return fmt.Errorf("directory multiplicity")
			}
		} else {
			if n < 1 || n > in.nlink {
				return fmt.Errorf("selected link count")
			}
			in.nlink = n
		}
		w.st.view.delta.set(ftKey(ino, ftKindInode), in.encode())
	}
	return nil
}
