package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"sync"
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
func TestBacklogNativeTreeStat751(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_751_ROOT")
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
					for round := 0; round < 4; round++ {
						for arm := 0; arm < 4; arm++ {
							mode := (round + arm) % 4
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
							} else if mode == 3 {
								native, e := rd.StatMany(context.Background(), paths)
								if e != nil {
									t.Fatal(e)
								}
								out = make([]stat749Result, len(native))
								for j, x := range native {
									if x.Path != paths[j] {
										t.Fatal("order")
									}
									out[j] = stat749Result{x.Info, x.Err}
								}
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

// API, bounded stream and immutable generation lifecycle tests.
func TestBacklogTreeStatLifecycle751(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	w, e := s.fileTreeNew()
	if e != nil {
		t.Fatal(e)
	}
	if e = w.MkdirAll("dir", 0755); e != nil {
		t.Fatal(e)
	}
	for _, p := range []string{"dir/a", "dir/b", "dir/\xff"} {
		f, e := w.OpenFile(p, os.O_CREATE|os.O_RDWR, 0644)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = f.WriteAt([]byte(p), 0); e != nil {
			t.Fatal(e)
		}
		if e = f.Close(); e != nil {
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
	var paths []string
	for j := 0; j < 3073; j++ {
		paths = append(paths, []string{"dir/a", "dir/b", "", "//dir/./a", "absent", "dir/a/child"}[j%6])
	}
	want := make([]stat749Result, len(paths))
	for j, p := range paths {
		want[j].info, want[j].err = rd.Stat(p)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if a, e := rd.StatMany(ctx, paths); !errors.Is(e, context.Canceled) || a != nil {
		t.Fatal("cancellation", len(a), e)
	}
	// Read one old generation while a separate writer publishes new metadata.
	var wg sync.WaitGroup
	errs := make(chan error, 3)
	for g := 0; g < 2; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got, e := rd.StatMany(context.Background(), paths)
			if e != nil {
				errs <- e
				return
			}
			for j, x := range got {
				if !stat749Same(stat749Result{x.Info, x.Err}, want[j]) {
					errs <- fmt.Errorf("pinned generation mismatch")
					return
				}
			}
		}()
	}
	w, e = s.FileTreeOpen(r.Tree, r.Gen)
	if e != nil {
		t.Fatal(e)
	}
	if e = w.Rename("dir/a", "dir/c"); e != nil {
		t.Fatal(e)
	}
	nr, e := w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	w.Close()
	wg.Wait()
	close(errs)
	for e := range errs {
		t.Fatal(e)
	}
	now, e := s.FileTreeOpenReader(nr.Tree, nr.Gen)
	if e != nil {
		t.Fatal(e)
	}
	defer now.Close()
	got, e := now.StatMany(context.Background(), []string{"dir/a", "dir/c"})
	if e != nil || got[0].Err == nil || got[1].Err != nil {
		t.Fatal(got, e)
	}
	var input, output bytes.Buffer
	enc := json.NewEncoder(&input)
	for _, p := range paths {
		if e = enc.Encode(p); e != nil {
			t.Fatal(e)
		}
	}
	e = s.treeCommand("stat-many", []string{r.Tree}, treeArgs{gen: r.Gen}, &input, &output)
	if e == nil {
		t.Fatal("mixed CLI must report failures")
	}
	dec := json.NewDecoder(&output)
	for j, p := range paths {
		var x struct {
			Path  string
			Error string
			Info  json.RawMessage
		}
		if e = dec.Decode(&x); e != nil {
			t.Fatal(j, e)
		}
		if x.Path != p || (x.Error != "") != (want[j].err != nil) {
			t.Fatal("CLI order/outcome", j, x)
		}
	}
	output.Reset()
	if e = s.treeCommand("stat-many", []string{r.Tree, "dir/\xff"}, treeArgs{gen: r.Gen}, bytes.NewReader(nil), &output); e != nil {
		t.Fatal(e)
	}
	var x struct {
		Raw []byte `json:"path_base64"`
	}
	if e = json.Unmarshal(output.Bytes(), &x); e != nil || string(x.Raw) != "dir/\xff" {
		t.Fatal(x, e)
	}
	output.Reset()
	if e = s.treeCommand("stat-many", []string{r.Tree}, treeArgs{gen: r.Gen}, bytes.NewBufferString("null"), &output); e == nil {
		t.Fatal("null input accepted")
	}
	if e = rd.Check(); e != nil {
		t.Fatal(e)
	}
	if e = now.Check(); e != nil {
		t.Fatal(e)
	}
}
