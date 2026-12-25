package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

type tree728Input struct {
	path, sha string
	size      int64
}

func tree728Alloc(t *testing.T, root string) int64 {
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
func tree728Files(t *testing.T, path string) []tree728Input {
	t.Helper()
	b, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	var out []tree728Input
	for _, l := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		a := strings.SplitN(l, "\t", 3)
		if len(a) != 3 {
			t.Fatal(l)
		}
		n, e := strconv.ParseInt(a[0], 10, 64)
		if e != nil {
			t.Fatal(e)
		}
		out = append(out, tree728Input{a[2], a[1], n})
	}
	return out
}
func tree728Stream(t *testing.T, s *Store, w *FileTree, f tree728Input, sm *servedManifest) {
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
func tree728Map(t *testing.T, s *Store, w *FileTree, f tree728Input, sm *servedManifest) (int64, bool) {
	t.Helper()
	// Only complete, ordinary manifest rows within native extent bounds.
	// Inline, paged, absent, and unknown representations stay on native stream path.
	if f.size <= ftInlineMax || sm.list != nil || sm.base != 0 || sm.man.TotalLength != f.size || sm.chunkCount() == 0 || sm.start(sm.chunkCount()) != f.size {
		return 0, false
	}
	for i := range sm.chunkCount() {
		n := sm.length(i)
		if n <= 0 || n > cdcMaxChunkSize || !s.knownPresent(sm.sum(i), int(n)) {
			return 0, false
		}
	}
	// Exact source content proof before any destination inode mutation. Read
	// grouped adjacent native source chunks and independently check each row.
	sha := sha256.New()
	var ext []ftExt
	for i := 0; i < sm.chunkCount(); {
		j := i + 1
		for j < sm.chunkCount() && sm.start(j+1)-sm.start(i) <= 1<<20 {
			j++
		}
		lo, hi := sm.start(i), sm.start(j)
		b, e := s.readServedRange(sm, lo, hi)
		if e != nil || int64(len(b)) != hi-lo {
			t.Fatal("exact source read", f.path, e)
		}
		sha.Write(b)
		for k := i; k < j; k++ {
			a, z := sm.start(k)-lo, sm.start(k+1)-lo
			sum := sm.sum(k)
			if sha256.Sum256(b[a:z]) != sum {
				t.Fatal("exact source chunk", f.path, k)
			}
			flags := uint8(ftChunk)
			if k+1 == sm.chunkCount() {
				flags = ftChunkOp
			}
			ext = append(ext, ftExt{end: sm.start(k + 1), n: z - a, flags: flags, sum: sum, clen: z - a})
		}
		i = j
	}
	if hex.EncodeToString(sha.Sum(nil)) != f.sha || sm.man.ObjectSHA256 != f.sha {
		t.Fatal("full source manifest identity", f.path)
	}
	// Source current roots are deliberately retained until destination commit.
	// Existing beginOp lifetime and mpin protect the direct references in this reference.
	e := w.write(func() error {
		if f.size > ftMaxBytes-w.counts.Bytes {
			return syscall.ENOSPC
		}
		dir, name, e := w.free("reference object to tree", f.path)
		if e != nil {
			return e
		}
		in := ftNew(ftFile, 0600)
		in.size = f.size
		ino, e := w.add(dir, name, in)
		if e != nil {
			return e
		}
		for _, x := range ext {
			s.mpin(x.sum)
			w.st.view.delta.set(ftExtentKey(ino, x.end), x.encode())
		}
		w.counts.Bytes += f.size
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	return f.size, true
}
func tree728Read(t *testing.T, s *Store, r *FileTreeRoot, files []tree728Input) [32]byte {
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
func TestBacklogNativeObjectTree728(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_728_ROOT")
	fixed := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, family := range []string{"A", "B"} {
		t.Run(family, func(t *testing.T) {
			files := tree728Files(t, filepath.Join(root, "ext94", "files"+family+".tsv"))
			tree := filepath.Join(root, "ext94", "tree"+family)
			var expected [32]byte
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
					before := tree728Alloc(t, dir)
					runtime.GC()
					var x, y runtime.MemStats
					runtime.ReadMemStats(&x)
					start := time.Now()
					release := sync.OnceFunc(s.beginOp())
					defer release()
					w, e := s.fileTreeNew()
					if e != nil {
						release()
						t.Fatal(e)
					}
					var dirs []string
					ds := map[string]bool{}
					for _, f := range files {
						for p := filepath.ToSlash(filepath.Dir(f.path)); p != "."; p = filepath.ToSlash(filepath.Dir(p)) {
							if !ds[p] {
								ds[p] = true
								dirs = append(dirs, p)
							}
						}
					}
					slices.Sort(dirs)
					for _, p := range dirs {
						if e = w.MkdirAll(p, 0755); e != nil {
							release()
							t.Fatal(e)
						}
					}
					var mapped, copied int64
					var directFiles, ordinaryFiles int
					for _, f := range files {
						var n int64
						ok := false
						if direct {
							n, ok = tree728Map(t, s, w, f, manifests[f.path])
						}
						if ok {
							mapped += n
							directFiles++
						} else {
							tree728Stream(t, s, w, f, manifests[f.path])
							copied += f.size
							ordinaryFiles++
						}
						if e = w.SetAttr(f.path, FileTreeAttr{Mtime: &fixed}); e != nil {
							release()
							t.Fatal(e)
						}
					}
					for _, p := range dirs {
						if e = w.SetAttr(p, FileTreeAttr{Mtime: &fixed}); e != nil {
							release()
							t.Fatal(e)
						}
					}
					if e = w.SetAttr("", FileTreeAttr{Mtime: &fixed}); e != nil {
						release()
						t.Fatal(e)
					}
					r, e := w.Commit()
					release()
					if e != nil {
						t.Fatal(e)
					}
					elapsed := time.Since(start)
					runtime.ReadMemStats(&y)
					after := tree728Alloc(t, dir)
					if e = w.Close(); e != nil {
						t.Fatal(e)
					}
					if mapped+copied != logical || direct && mapped < 45<<20 {
						t.Fatal("real mapping coverage", mapped, copied, logical)
					}
					sum := tree728Read(t, s, r, files)
					if !direct {
						expected = sum
					} else if sum != expected {
						t.Fatal("exact stock/direct visible tree digest", sum, expected)
					}
					t.Logf("tree728 family=%s direct=%v logical=%d mapped=%d copied=%d direct_files=%d ordinary_files=%d dirs=%d disk_delta=%d wall=%s alloc=%d digest=%x", family, direct, logical, mapped, copied, directFiles, ordinaryFiles, len(dirs), after-before, elapsed, y.TotalAlloc-x.TotalAlloc, sum)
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
					if tree728Read(t, s, r, files) != sum {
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
