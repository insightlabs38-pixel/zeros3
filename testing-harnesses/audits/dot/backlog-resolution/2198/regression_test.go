package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"sync"
	"testing"
	"time"
)

func (s *Store) arrayImportStream2198(ctx context.Context, dir, tree, at string) (res ArrayCommit, err error) {
	sizes := map[string]int64{}
	var names []string
	nodes := map[string]*arrayNode{}
	err = arrayWalkHost(dir, func(rel string) error {
		if len(names) > 10_000_000 {
			return arrayErr("too many files")
		}
		names = append(names, rel)
		st, err := os.Stat(filepath.Join(dir, filepath.FromSlash(rel)))
		if err != nil {
			return err
		}
		sizes[rel] = st.Size()
		if path.Base(rel) == arrayMetaName {
			b, err := readHostFile(dir, rel)
			if err != nil {
				return err
			}
			n, err := parseArrayNode(path.Dir(rel), b)
			if err != nil {
				return err
			}
			nodes[arrayClean(path.Dir(rel))] = n
		}
		return nil
	})
	if err != nil {
		return res, err
	}
	at = arrayClean(at)
	x := ArrayChange{Tree: tree, Create: tree == "", Path: at}
	if x.Create {
		x.Tree = newUUIDv7()
	}
	res = ArrayCommit{Tree: x.Tree, Path: at}
	defer s.beginOp()()
	var ops []FileTreeOp
	a, err := s.FileTreeApply(x.Tree, FileTreeApplyOptions{Create: x.Create, plan: func(head *FileTreeRoot) (bool, error) {
		p := &arrayPlan{s: s, files: &arrayFiles{}, res: &res}
		if head != nil && head.Gen > 0 {
			rd, err := s.FileTreeOpenReader(x.Tree, head.Gen)
			if err != nil {
				return false, err
			}
			defer rd.Close()
			if _, err := rd.Stat(at); err == nil {
				return false, arrayErr("%q is there already", at)
			}
			p.files.rd = rd
		}
		slices.Sort(names)
		var total int64
		for _, rel := range names {
			total += sizes[rel]
		}
		var st VolumeCommitStats
		sink := s.newVolSink(total, &st)
		defer sink.abort()
		dirs := map[string]bool{}
		for _, rel := range names {
			if err := ctx.Err(); err != nil {
				return false, err
			}
			b, err := readHostFile(dir, rel)
			if err != nil {
				return false, err
			}
			var cuts []int64
			for d := path.Dir(rel); ; d = path.Dir(d) {
				d = arrayClean(d)
				if n := nodes[d]; n != nil && !n.group {
					key := strings.TrimPrefix(strings.TrimPrefix(rel, d), "/")
					if c, ok := n.cellOf(key); ok && n.opaque == "" && n.chain.ab.shard != nil {
						cuts = arrayShardCuts(n, c, b)
					}
					break
				}
				if d == "" {
					break
				}
			}
			if int64(len(b)) != sizes[rel] {
				return false, arrayErr("source file %s changed size during import", rel)
			}
			name := path.Join(at, rel)
			if d := path.Dir(name); d != "." && !dirs[d] {
				dirs[d] = true
				ops = append(ops, FileTreeOp{Op: "mkdir", Path: d, All: true})
			}
			if len(b) <= arrayInlineData && cuts == nil {
				ops = append(ops, FileTreeOp{Op: "put", Path: name, Data: b})
			} else {
				pieces, err := arrayPieces(b, cuts, func(sum [32]byte, b []byte) error { return sink.put(sum, b, false) })
				if err != nil {
					return false, err
				}
				size := int64(len(b))
				ops = append(ops, FileTreeOp{Op: "put", Path: name, Chunks: pieces, Size: &size})
			}
			p.res.Files++
			p.res.FileBytes += int64(len(b))
		}
		if err := sink.flush(); err != nil {
			return false, err
		}
		p.res.StoredNew = st.BlockBytes
		return false, nil
	}}, func(fn func(n int, op *FileTreeOp) error) error {
		for i := range ops {
			if err := fn(i+1, &ops[i]); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return ArrayCommit{}, err
	}
	res.Status, res.Generation, res.Commitment = a.Status, a.Root.Gen, hex.EncodeToString(a.Root.commit[:])
	return res, nil
}

func TestBacklogNativeArrayImportRetention2198(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := "/tmp/zs-resume/studies/2198"
	ctx := context.Background()
	var manifest struct {
		Arrays map[string]struct {
			Logical int64
			SHA256  string
		}
		Files map[string]struct {
			Bytes  int64
			SHA256 string
		}
	}
	b, e := os.ReadFile(root + "/fixture.json")
	must(e)
	must(json.Unmarshal(b, &manifest))
	for rep := 0; rep < 3; rep++ {
		for j := 0; j < 2; j++ {
			arm := (j + rep) % 2
			t.Run(fmt.Sprintf("rep=%d-arm=%d", rep, arm), func(t *testing.T) {
				s, e := OpenStore(t.TempDir())
				must(e)
				defer s.Close()
				runtime.GC()
				var before, after runtime.MemStats
				runtime.ReadMemStats(&before)
				peak := before.HeapAlloc
				stop := make(chan struct{})
				var wg sync.WaitGroup
				wg.Add(1)
				go func() {
					defer wg.Done()
					tm := time.NewTicker(2 * time.Millisecond)
					defer tm.Stop()
					for {
						select {
						case <-stop:
							return
						case <-tm.C:
							var m runtime.MemStats
							runtime.ReadMemStats(&m)
							peak = max(peak, m.HeapAlloc)
						}
					}
				}()
				start := time.Now()
				var r ArrayCommit
				if arm == 0 {
					r, e = s.ArrayImportDir(ctx, root+"/data", "", "")
				} else {
					r, e = s.arrayImportStream2198(ctx, root+"/data", "", "")
				}
				elapsed := time.Since(start)
				close(stop)
				wg.Wait()
				runtime.ReadMemStats(&after)
				peak = max(peak, after.HeapAlloc)
				must(e)
				check, e := s.ArrayCheck(r.Tree, r.Generation, "", true)
				must(e)
				if check.Damaged != 0 || len(check.Arrays) != len(manifest.Arrays) {
					t.Fatal(check)
				}
				for _, x := range check.Arrays {
					if manifest.Arrays[x.Path].SHA256 != x.Digest {
						t.Fatal("actual logical body mismatch", x)
					}
				}
				rd, e := s.FileTreeOpenReader(r.Tree, r.Generation)
				must(e)
				count := 0
				must(rd.Walk("", func(info FileTreeInfo) error {
					if info.Type != 0 {
						return nil
					}
					w, ok := manifest.Files[info.Path]
					if !ok {
						return fmt.Errorf("unexpected file %s", info.Path)
					}
					f, e := rd.Open(info.Path)
					if e != nil {
						return e
					}
					h := sha256.New()
					n, e := io.Copy(h, io.NewSectionReader(f, 0, f.Info.Size))
					if e != nil || n != w.Bytes || fmt.Sprintf("%x", h.Sum(nil)) != w.SHA256 {
						return fmt.Errorf("physical identity %s", info.Path)
					}
					count++
					return nil
				}))
				rd.Close()
				if count != len(manifest.Files) {
					t.Fatal("file coverage")
				}
				deep, e := s.Verify(true)
				must(e)
				if !deep.OK() {
					t.Fatal(deep.Issues)
				}
				t.Logf("actual arm=%d rep=%d files=%d physical=%d stored_new=%d peak_extra=%d alloc=%d wall=%v", arm, rep, r.Files, r.FileBytes, r.StoredNew, peak-before.HeapAlloc, after.TotalAlloc-before.TotalAlloc, elapsed)
			})
		}
	}
}
