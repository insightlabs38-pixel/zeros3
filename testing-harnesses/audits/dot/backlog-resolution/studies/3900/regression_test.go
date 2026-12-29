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

func historyPostAdd3900[K comparable](m map[K]map[int]bool, k K, i int) {
	if m[k] == nil {
		m[k] = map[int]bool{}
	}
	m[k][i] = true
}
func historyPostDel3900[K comparable](m map[K]map[int]bool, k K, i int) {
	delete(m[k], i)
	if len(m[k]) == 0 {
		delete(m, k)
	}
}
func TestBacklogNativeWidePathPostings3900(t *testing.T) {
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
	type state struct {
		found   bool
		info    FileTreeInfo
		sha     [32]byte
		entries []string
		ids     []uint64
	}
	read := func(r *FileTreeReader, path string) (x state) {
		names := strings.Split(strings.TrimPrefix(path, "/"), "/")
		parent := "/"
		info, e := r.Stat(parent)
		must(e)
		x.ids = append(x.ids, info.Ino)
		for _, name := range names {
			if info.Type != os.ModeDir {
				return x
			}
			x.entries = append(x.entries, ftEntryKey(info.Ino, name))
			if parent == "/" {
				parent += name
			} else {
				parent += "/" + name
			}
			info, e = r.Stat(parent)
			if e != nil {
				if !os.IsNotExist(e) && !errors.Is(e, syscall.ENOTDIR) {
					t.Fatal(path, e)
				}
				return x
			}
			x.ids = append(x.ids, info.Ino)
		}
		x.found = true
		x.info = info
		if info.Type == 0 {
			f, e := r.Open(path)
			must(e)
			h := sha256.New()
			n, e := io.Copy(h, io.NewSectionReader(f, 0, info.Size))
			must(e)
			if n != info.Size {
				t.Fatal("actual native full")
			}
			copy(x.sha[:], h.Sum(nil))
		}
		return x
	}
	epost := map[string]map[int]bool{}
	tpost := map[uint64]map[int]bool{}
	apost := map[uint64]map[int]bool{}
	update := func(i int, x state, add bool) {
		for _, k := range x.entries {
			if add {
				historyPostAdd3900(epost, k, i)
			} else {
				historyPostDel3900(epost, k, i)
			}
		}
		for _, id := range x.ids {
			if add {
				historyPostAdd3900(apost, id, i)
			} else {
				historyPostDel3900(apost, id, i)
			}
		}
		if x.found {
			if add {
				historyPostAdd3900(tpost, x.info.Ino, i)
			} else {
				historyPostDel3900(tpost, x.info.Ino, i)
			}
		}
	}
	cache := make([]state, len(paths))
	rd, e := s.FileTreeOpenReader(roots[0].Tree, roots[0].Gen)
	must(e)
	var fullBytes, refreshBytes int64
	for i, p := range paths {
		cache[i] = read(rd, p)
		update(i, cache[i], true)
		if cache[i].found && cache[i].info.Type == 0 {
			fullBytes += cache[i].info.Size
			refreshBytes += cache[i].info.Size
		}
	}
	must(rd.Close())
	postHits, refresh, actual, total := 0, 0, 0, 0
	for g := 1; g < len(roots); g++ {
		a, b := roots[g-1], roots[g]
		keys, e := s.ftDiffKeys(a, b)
		must(e)
		old, e := s.FileTreeOpenReader(a.Tree, a.Gen)
		must(e)
		now, e := s.FileTreeOpenReader(b.Tree, b.Gen)
		must(e)
		changed := map[int]bool{}
		mark := func(ids map[int]bool) {
			for i := range ids {
				postHits++
				changed[i] = true
			}
		}
		for _, k := range keys {
			av, okA, e := old.st.view.get(k)
			must(e)
			bv, okB, e := now.st.view.get(k)
			must(e)
			if okA == okB && bytes.Equal(av, bv) {
				continue
			}
			id := ftKeyIno(k)
			if k[8] == ftKindEntry {
				mark(epost[k])
				continue
			}
			mark(tpost[id])
			if k[8] == ftKindInode {
				if !okA || !okB {
					mark(apost[id])
				} else {
					x, e := ftDecodeInode(av)
					must(e)
					y, e := ftDecodeInode(bv)
					must(e)
					if x.typ != y.typ {
						mark(apost[id])
					}
				}
			}
		}
		must(old.Close())
		nActual := 0
		for i, path := range paths {
			x := read(now, path)
			total++
			if x.found && x.info.Type == 0 {
				fullBytes += x.info.Size
			}
			if !reflect.DeepEqual(cache[i], x) {
				actual++
				nActual++
				if !changed[i] {
					t.Fatal("missed actual dependency/state", g, path)
				}
			}
			if changed[i] {
				refresh++
				if x.found && x.info.Type == 0 {
					refreshBytes += x.info.Size
				}
				update(i, cache[i], false)
				cache[i] = x
				update(i, x, true)
			}
			if !reflect.DeepEqual(cache[i], x) {
				t.Fatal("stale retained state")
			}
		}
		must(now.Close())
		t.Logf("edge=%d keys=%d exact state/dependency changes=%d candidates=%d", g, len(keys), nActual, len(changed))
	}
	if actual == 0 || refresh >= total || postHits >= total {
		t.Fatal("nonvacuous posting geometry", actual, refresh, postHits, total)
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Logf("actual queried paths=%d roots=%d stock path checks=%d actual changed=%d refresh=%d posting hits=%d exact full bytes=%d potential selected refresh bytes=%d final entry/terminal/ancestor indexes=%d/%d/%d", len(paths), len(roots), total, actual, refresh, postHits, fullBytes, refreshBytes, len(epost), len(tpost), len(apost))
}
