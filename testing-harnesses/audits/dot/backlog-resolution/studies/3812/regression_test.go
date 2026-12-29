package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"
	"time"
)

func TestBacklogNativeWorksetSubtree3812(t *testing.T) {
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
		run := func(subtree bool) measurement {
			fork, e := s.FileTreeFork(root.Tree, root.Gen)
			must(e)
			w, e := s.FileTreeOpen(fork.Tree, fork.Gen)
			must(e)
			var z measurement
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			start := time.Now()
			if !subtree {
				var all []FileTreeInfo
				must(w.Walk("/", func(x FileTreeInfo) error { all = append(all, x); return nil }))
				z.enumerated = len(all)
				sort.Slice(all, func(i, j int) bool { return strings.Count(all[i].Path, "/") > strings.Count(all[j].Path, "/") })
				for _, x := range all {
					if x.Path != "" && !keep[x.Path] {
						must(w.Remove("/" + x.Path))
						z.removed++
					}
				}
			} else {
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
			must(r.Walk("/", func(x FileTreeInfo) error {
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
