package main

import (
	"fmt"
	"io/fs"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"syscall"
	"testing"
	"time"
)

type stat749Result struct {
	info FileTreeInfo
	err  error
}
type stat749Step struct {
	ino uint64
	typ uint8
}

func stat749Batch(r *FileTreeReader, paths []string, sortInput bool) ([]stat749Result, int) {
	defer r.st.s.beginRead()()
	order := make([]int, len(paths))
	for j := range order {
		order[j] = j
	}
	if sortInput {
		sort.SliceStable(order, func(i, j int) bool { return paths[order[i]] < paths[order[j]] })
	}
	out := make([]stat749Result, len(paths))
	steps := []stat749Step{{ftRootIno, ftDir}}
	var prev []string
	probes := 0
	for _, j := range order {
		p := paths[j]
		names, e := ftSplit("stat", p)
		if e != nil {
			out[j].err = e
			continue
		}
		same := 0
		for same < len(prev) && same < len(names) && prev[same] == names[same] {
			same++
		}
		steps = steps[:same+1]
		success := same
		for _, n := range names[same:] {
			x := steps[len(steps)-1]
			if x.typ != ftDir {
				e = ftErr("stat", p, syscall.ENOTDIR)
				break
			}
			probes++
			typ, ino, ok, err := r.st.entry(x.ino, n)
			if err != nil {
				e = err
				break
			}
			if !ok {
				e = ftErr("stat", p, fs.ErrNotExist)
				break
			}
			steps = append(steps, stat749Step{ino, typ})
			success++
		}
		prev = names[:success]
		if e != nil {
			out[j].err = e
			continue
		}
		x := steps[len(steps)-1]
		in, e := r.st.inode(x.ino)
		out[j] = stat749Result{ftInfo(p, x.ino, &in), e}
	}
	return out, probes
}
func stat749Same(a, b stat749Result) bool {
	if a.err != nil || b.err != nil {
		return fmt.Sprint(a.err) == fmt.Sprint(b.err)
	}
	x, y := a.info, b.info
	return x.Path == y.Path && x.Ino == y.Ino && x.Type == y.Type && x.Mode == y.Mode && x.Nlink == y.Nlink && x.UID == y.UID && x.GID == y.GID && x.Size == y.Size && x.Mtime.Equal(y.Mtime) && x.Target == y.Target
}
func TestBacklogTreeStat749(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_749_ROOT")
	for _, fam := range []string{"A", "B"} {
		t.Run(fam, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			w, e := s.fileTreeNew()
			if e != nil {
				t.Fatal(e)
			}
			if _, e = w.SyncDir(filepath.Join(root, "ext94", "tree"+fam), "", FileTreeSyncOptions{}); e != nil {
				t.Fatal(e)
			}
			// Actual persisted native metadata at 1,024 deep distinct names,
			// all sharing original real source contents through native links.
			for j := 0; j < 1024; j++ {
				p := fmt.Sprintf("deep/group%03d/sub%02d/a/b/c/d/e/f", j/32, (j/4)%8)
				if e = w.MkdirAll(p, 0755); e != nil {
					t.Fatal(e)
				}
				if e = w.Link("src/old.go", fmt.Sprintf("%s/file%04d", p, j)); e != nil {
					t.Fatal(e)
				}
			}
			if e = w.Symlink("old.go", "src/link"); e != nil {
				t.Fatal(e)
			}
			root, e := w.Commit()
			if e != nil {
				t.Fatal(e)
			}
			w.Close()
			rd, e := s.FileTreeOpenReader(root.Tree, root.Gen)
			if e != nil {
				t.Fatal(e)
			}
			defer rd.Close()
			if e = rd.Check(); e != nil {
				t.Fatal(e)
			}
			var all []string
			if e = rd.Walk("", func(i FileTreeInfo) error { all = append(all, i.Path); return nil }); e != nil {
				t.Fatal(e)
			}
			profiles := map[string][]string{"dfs": all, "random": append([]string(nil), all...), "mixed": append([]string(nil), all...)}
			rng := rand.New(rand.NewSource(749))
			rng.Shuffle(len(all), func(i, j int) {
				profiles["random"][i], profiles["random"][j] = profiles["random"][j], profiles["random"][i]
			})
			for j := 0; j < 100; j++ {
				profiles["mixed"] = append(profiles["mixed"], "//src/./old.go", "src/old.go/child", "src/link/child", "missing/child", "../invalid", "", "deep/missing", "src/old.go")
			}
			rng.Shuffle(len(profiles["mixed"]), func(i, j int) {
				profiles["mixed"][i], profiles["mixed"][j] = profiles["mixed"][j], profiles["mixed"][i]
			})
			for _, profile := range []string{"dfs", "random", "mixed"} {
				paths := profiles[profile]
				for _, n := range []int{32, 256, len(paths)} {
					paths := paths[:n]
					want := make([]stat749Result, len(paths))
					nativeProbes := 0
					for j, p := range paths {
						want[j].info, want[j].err = rd.Stat(p)
						if ns, e := ftSplit("stat", p); e == nil {
							nativeProbes += len(ns)
						}
					}
					for round := 0; round < 3; round++ {
						for arm := 0; arm < 3; arm++ {
							mode := (round + arm) % 3
							runtime.GC()
							var a, b runtime.MemStats
							runtime.ReadMemStats(&a)
							at := time.Now()
							probes := 0
							var out []stat749Result
							if mode == 0 {
								out = make([]stat749Result, len(paths))
								for j, p := range paths {
									out[j].info, out[j].err = rd.Stat(p)
								}
								probes = nativeProbes
							} else {
								out, probes = stat749Batch(rd, paths, mode == 2)
							}
							elapsed := time.Since(at)
							runtime.ReadMemStats(&b)
							for j := range out {
								if !stat749Same(out[j], want[j]) {
									t.Fatalf("path=%q mode=%d got=%+v want=%+v", paths[j], mode, out[j], want[j])
								}
							}
							t.Logf("family=%s profile=%s count=%d mode=%d round=%d probes_or_upper=%d alloc=%d wall=%s", fam, profile, n, mode, round, probes, b.TotalAlloc-a.TotalAlloc, elapsed)
						}
					}
				}
			}
		})
	}
}
