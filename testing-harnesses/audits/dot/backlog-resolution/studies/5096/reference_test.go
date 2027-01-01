package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"
)

type subtree5096 struct {
	sum       [32]byte
	ids       map[uint64]bool
	root      uint64
	present   bool
	rows, raw int64
}

func fullSubtree5096(rd *FileTreeReader, path string) (out subtree5096, err error) {
	out.ids = map[uint64]bool{}
	root, e := rd.Stat(path)
	if errors.Is(e, fs.ErrNotExist) {
		return out, nil
	}
	if e != nil {
		return out, e
	}
	out.present, out.root = true, root.Ino
	h := sha256.New()
	add := func(b []byte) { h.Write(binary.AppendUvarint(nil, uint64(len(b)))); h.Write(b) }
	e = rd.Walk(path, func(i FileTreeInfo) error {
		add([]byte(i.Path))
		h.Write(binary.BigEndian.AppendUint64(nil, i.Ino))
		out.ids[i.Ino] = true
		return nil
	})
	if e != nil {
		return out, e
	}
	ids := make([]uint64, 0, len(out.ids))
	for id := range out.ids {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	for _, id := range ids {
		p := ftKey(id, 0)[:8]
		it := rd.st.view.iter(p)
		for it.next() && strings.HasPrefix(it.key, p) {
			add([]byte(it.key))
			add(it.val)
			out.rows++
			out.raw += int64(len(it.key) + len(it.val))
		}
		if e = it.err(); e != nil {
			return out, e
		}
	}
	copy(out.sum[:], h.Sum(nil))
	return out, nil
}
func changedTreeInodes5096(s *Store, a, b *FileTreeReader) (map[uint64]bool, int, error) {
	keys, e := s.ftDiffKeys(a.root, b.root)
	if e != nil {
		return nil, 0, e
	}
	aa, bb := ftNear{v: &a.st.view}, ftNear{v: &b.st.view}
	out := map[uint64]bool{}
	for _, k := range keys {
		x, xok, e := aa.get(k)
		if e != nil {
			return nil, 0, e
		}
		y, yok, e := bb.get(k)
		if e != nil {
			return nil, 0, e
		}
		if xok != yok || !bytes.Equal(x, y) {
			out[ftKeyIno(k)] = true
		}
	}
	return out, len(keys), nil
}
func subtreeChanged5096(a, b *FileTreeReader, path string, changed map[uint64]bool) (bool, int, error) {
	aa, e := a.Stat(path)
	aok := e == nil
	if e != nil && !errors.Is(e, fs.ErrNotExist) {
		return false, 0, e
	}
	bb, e := b.Stat(path)
	bok := e == nil
	if e != nil && !errors.Is(e, fs.ErrNotExist) {
		return false, 0, e
	}
	if aok != bok {
		return true, 0, nil
	}
	if !aok {
		return false, 0, nil
	}
	if aa.Ino != bb.Ino {
		return true, 0, nil
	}
	if len(changed) == 0 {
		return false, 0, nil
	}
	count := 0
	found := errors.New("affected inode")
	// Both cuts matter: a removed hardlink or directory entry is in the old cut.
	for _, r := range []*FileTreeReader{a, b} {
		e = r.Walk(path, func(i FileTreeInfo) error {
			count++
			if changed[i.Ino] {
				return found
			}
			return nil
		})
		if errors.Is(e, found) {
			return true, count, nil
		}
		if e != nil {
			return false, count, e
		}
	}
	return false, count, nil
}
func TestFileTreeSubtreeRangeReference5096(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var source []struct {
		Path, Family, SHA256 string
		Size                 int
	}
	b, e := os.ReadFile(filepath.Join(os.Getenv("ZS_ROOT5096"), "studies/5096/out/source.json"))
	must(e)
	must(json.Unmarshal(b, &source))
	if len(source) != 850 {
		t.Fatal("actual sources", len(source))
	}
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	paths := map[string][]string{}
	for _, r := range source {
		b, e := os.ReadFile(filepath.Join(os.Getenv("ZS_GO_ROOT5096"), "src", r.Path))
		must(e)
		h := sha256.Sum256(b)
		if len(b) != r.Size || hex.EncodeToString(h[:]) != r.SHA256 {
			t.Fatal("source pin", r.Path)
		}
		must(w.MkdirAll(filepath.ToSlash(filepath.Dir(r.Path)), 0755))
		f, e := w.OpenFile(r.Path, os.O_CREATE|os.O_WRONLY, 0644)
		must(e)
		n, e := f.WriteAt(b, 0)
		must(e)
		if n != len(b) {
			t.Fatal("short write")
		}
		must(f.Close())
		paths[r.Family] = append(paths[r.Family], r.Path)
	}
	base, e := w.Commit()
	must(e)
	must(w.Close())
	versions := []*FileTreeRoot{base}
	edit := func(w *FileTree, path string) {
		f, e := w.OpenFile(path, os.O_RDWR, 0644)
		must(e)
		p := []byte("actual-change")
		_, e = f.WriteAt(p, 0)
		must(e)
		must(f.Close())
	}
	for phase := 1; phase <= 5; phase++ {
		w, e = s.FileTreeOpen(root.Tree, versions[len(versions)-1].Gen)
		must(e)
		switch phase {
		case 1:
			edit(w, paths["crypto"][0])
		case 2:
			must(w.SetXattr(paths["net"][0], "user.zs5096", []byte("source-derived attribute")))
		case 3:
			must(w.Link(paths["net"][1], "encoding/external-link.go"))
			edit(w, "encoding/external-link.go")
		case 4:
			must(w.Rename("encoding", "encoding-old"))
		case 5:
			must(w.Remove("encoding-old/external-link.go"))
		}
		h, e := w.Commit()
		must(e)
		must(w.Close())
		versions = append(versions, h)
	}
	queries := []string{"", "cmd/compile/internal/ssa", "net", "crypto", "encoding", "encoding-old", "net/not-present.go", paths["crypto"][0], paths["net"][0], paths["net"][1], "encoding/external-link.go", "encoding-old/external-link.go"}
	for i := 1; i < len(versions); i++ {
		for _, j := range []int{0, i - 1} {
			if i == 1 && j == i-1 && j == 0 { // only one actual difference when same baseline
				// handled below by skipping the second iteration via no special state; exact repeats not harmful
			}
			a, e := s.FileTreeOpenReader(root.Tree, versions[j].Gen)
			must(e)
			bb, e := s.FileTreeOpenReader(root.Tree, versions[i].Gen)
			must(e)
			start := time.Now()
			touch, nkeys, e := changedTreeInodes5096(s, a, bb)
			must(e)
			diffMS := time.Since(start)
			var fullRows, fullBytes int64
			var seen, changed int
			var fullTime, selectTime time.Duration
			for _, p := range queries {
				start = time.Now()
				x, e := fullSubtree5096(a, p)
				must(e)
				y, e := fullSubtree5096(bb, p)
				must(e)
				fullTime += time.Since(start)
				fullRows += x.rows + y.rows
				fullBytes += x.raw + y.raw
				want := x.present != y.present || x.root != y.root || x.sum != y.sum
				start = time.Now()
				got, k, e := subtreeChanged5096(a, bb, p, touch)
				must(e)
				selectTime += time.Since(start)
				seen += k
				if got != want {
					t.Fatalf("subtree exact mismatch %d->%d %s got=%v want=%v", j, i, p, got, want)
				}
				if got {
					changed++
				}
			}
			t.Logf("generations=%d->%d candidate_map_keys=%d changed_inodes=%d queries=%d changed=%d full_raw_rows=%d full_raw_bytes=%d selected_walk_entries=%d diff_ms=%.3f full_ms=%.3f selective_ms=%.3f exact=true", versions[j].Gen, versions[i].Gen, nkeys, len(touch), len(queries), changed, fullRows, fullBytes, seen, float64(diffMS.Microseconds())/1000, float64(fullTime.Microseconds())/1000, float64(selectTime.Microseconds())/1000)
			must(a.Close())
			must(bb.Close())
			if i == 1 {
				break
			}
		}
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v)
	}
}
