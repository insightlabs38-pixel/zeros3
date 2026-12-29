package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"io"
	"os"
	"reflect"
	"slices"
	"strings"
	"syscall"
	"testing"
)

func TestBacklogNativeWidePathHistory3905(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var manifest []struct {
		Path, SHA string
		Size      int64
	}
	raw, e := os.ReadFile("/tmp/zs-resume/studies/3718/out/manifest.json")
	must(e)
	must(json.Unmarshal(raw, &manifest))
	if len(manifest) != 1050 {
		t.Fatal("actual inventory")
	}
	base := "/workspace/scratch/59970b1bf780/zs-workset3718/source"
	var paths []string
	for _, x := range manifest {
		paths = append(paths, "/"+x.Path)
		if strings.HasPrefix(x.Path, "asyncio/") {
			paths = append(paths, "/asyncio-history/"+strings.TrimPrefix(x.Path, "asyncio/"))
		}
	}
	paths = append(paths, "/history-alias", "/history-symlink", "/history-symlink/child", "/asyncio", "/asyncio-history")
	slices.Sort(paths)
	paths = slices.Compact(paths)
	source, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	w, e := s.fileTreeNew()
	must(e)
	_, e = w.SyncDir(base, "/", FileTreeSyncOptions{Checksum: true, NoXattrs: true})
	must(e)
	root, e := w.Commit()
	must(e)
	must(w.Close())
	roots := []*FileTreeRoot{root}
	write := func(w *FileTree, p string, ord int, create bool) {
		flags := os.O_WRONLY
		if create {
			flags |= os.O_CREATE | os.O_TRUNC
		}
		f, e := w.OpenFile(p, flags, 0600)
		must(e)
		n, e := f.WriteAt(source[ord*4096:(ord+1)*4096], 0)
		must(e)
		if n != 4096 {
			t.Fatal("source write")
		}
		must(f.Close())
	}
	for g := 1; g <= 16; g++ {
		w, e = s.FileTreeOpen(root.Tree, root.Gen)
		must(e)
		switch g {
		case 3:
			must(w.Rename("/asyncio", "/asyncio-history"))
		case 5:
			must(w.Link("/gzip.py", "/history-alias"))
		case 6:
			write(w, "/history-alias", g, false)
		case 7:
			must(w.Remove("/history-alias"))
		case 8:
			must(w.Rename("/asyncio-history", "/asyncio"))
		case 9:
			must(w.Remove("/gzip.py"))
		case 10:
			write(w, "/gzip.py", g, true)
		case 11:
			must(w.Symlink("/gzip.py", "/history-symlink"))
		case 12:
			must(w.Remove("/history-symlink"))
			must(w.Mkdir("/history-symlink", 0700))
			write(w, "/history-symlink/child", g, true)
		default:
			write(w, "/gzip.py", g, false)
		}
		root, e = w.Commit()
		must(e)
		must(w.Close())
		roots = append(roots, root)
	}
	var want []FileTreePathHistoryEvent
	old := make([]FileTreePathHistoryEvent, len(paths))
	var gens []uint64
	var fullBytes int64
	same := func(x FileTreePathHistoryEvent) FileTreePathHistoryEvent {
		x.Generation = 0
		x.Commitment = [32]byte{}
		return x
	}
	for g, root := range roots {
		gens = append(gens, root.Gen)
		rd, e := s.FileTreeOpenReader(root.Tree, root.Gen)
		must(e)
		for i, path := range paths {
			x := FileTreePathHistoryEvent{Generation: root.Gen, Commitment: root.Commitment(), Path: path}
			info, e := rd.Stat(path)
			if e != nil {
				if !os.IsNotExist(e) && !errors.Is(e, syscall.ENOTDIR) {
					t.Fatal(path, e)
				}
			} else {
				x.Found = true
				x.Info = info
				xs, e := rd.Xattrs(path)
				must(e)
				for _, v := range xs {
					x.Xattrs = append(x.Xattrs, FileTreeXattr{Name: v.Name, Value: bytes.Clone(v.Value)})
				}
				if info.Type == 0 {
					f, e := rd.Open(path)
					must(e)
					h := sha256.New()
					n, e := io.Copy(h, io.NewSectionReader(f, 0, info.Size))
					must(e)
					if n != info.Size {
						t.Fatal("stock exact full bytes")
					}
					copy(x.Digest[:], h.Sum(nil))
					fullBytes += n
				}
			}
			if g == 0 || !reflect.DeepEqual(same(x), same(old[i])) {
				want = append(want, x)
			}
			old[i] = x
		}
		must(rd.Close())
	}
	var got []FileTreePathHistoryEvent
	stats, e := s.FileTreePathHistory(roots[0].Tree, gens, paths, fullBytes, func(x FileTreePathHistoryEvent) error { got = append(got, x); return nil })
	must(e)
	if !reflect.DeepEqual(want, got) {
		for i := 0; i < min(len(want), len(got)); i++ {
			if !reflect.DeepEqual(want[i], got[i]) {
				t.Fatalf("event %d expected=%+v actual=%+v", i, want[i], got[i])
			}
		}
		t.Fatal("event length", len(want), len(got))
	}
	checks := int64(len(paths) * len(roots))
	if stats.Events != int64(len(want)) || stats.PostingVisits <= 0 || stats.PostingVisits >= checks/4 || stats.Refreshed >= checks/4 || stats.ContentBytes >= fullBytes/2 || stats.FullScanPaths < int64(len(paths)) {
		t.Fatal("actual posting geometry", stats, checks, fullBytes)
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Logf("actual paths=%d roots=%d full checks=%d full content=%d native history content=%d refresh=%d postings=%d forceAll=%d exact events=%d", len(paths), len(roots), checks, fullBytes, stats.ContentBytes, stats.Refreshed, stats.PostingVisits, stats.FullScanPaths, stats.Events)
}
