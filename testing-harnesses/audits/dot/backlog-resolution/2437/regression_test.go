package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestBacklogNativeIncrementalArchiveMedia2437(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
		t.Fatal("owner")
	}
	dir := t.TempDir()
	s, e := OpenStore(filepath.Join(dir, "store"))
	must(e)
	defer s.Close()
	r, e := s.FileTreeCreate()
	must(e)
	write := func(r *FileTreeRoot, body []byte) *FileTreeRoot {
		w, e := s.FileTreeOpen(r.Tree, r.Gen)
		must(e)
		f, e := w.OpenFile("/body", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0644)
		must(e)
		n, e := f.WriteAt(body, 0)
		must(e)
		if n != len(body) {
			t.Fatal("write")
		}
		must(f.Close())
		next, e := w.Commit()
		must(e)
		must(w.Close())
		return next
	}
	a := bytes.Clone(raw[:6<<20])
	r = write(r, a)
	r0 := r
	mk := func(path string, bases []string, r *FileTreeRoot) ArchiveStats {
		var bs *Store
		if len(bases) > 0 {
			var e error
			bs, e = openBundles(bases, false)
			must(e)
			defer closeBundles(bs)
		}
		f, e := os.Create(path)
		must(e)
		st, e := writeArchive(s, bs, []archiveRoot{{Kind: "tree", ID: r.Tree, Generation: r.Gen}}, f, archiveOptions{codec: archRaw, workers: 2})
		must(e)
		must(f.Close())
		return st
	}
	base := filepath.Join(dir, "base.tar")
	baseStats := mk(base, nil, r0)
	b := bytes.Clone(a)
	copy(b[131072:196608], raw[7<<20:7<<20+65536])
	r = write(r, b)
	r1 := r
	inc := filepath.Join(dir, "inc.tar")
	child := mk(inc, []string{base}, r1)
	if child.External == 0 || !slices.Equal(child.Bases, []string{baseStats.ID}) {
		t.Fatal("actual dependent archive", child)
	}
	c := bytes.Clone(b)
	copy(c[2<<20:2<<20+65536], raw[8<<20:8<<20+65536])
	r = write(r, c)
	r2 := r
	inc2 := filepath.Join(dir, "inc2.tar")
	grand := mk(inc2, []string{base, inc}, r2)
	if grand.External == 0 || len(grand.Bases) == 0 {
		t.Fatal("actual transitive archive")
	}
	other, e := s.FileTreeCreate()
	must(e)
	other = write(other, raw[9<<20:9<<20+65536])
	unrelated := filepath.Join(dir, "unrelated.tar")
	_ = mk(unrelated, nil, other)
	mediaDirs := func(label string) []string {
		p := filepath.Join(dir, label)
		must(os.Mkdir(p, 0700))
		var out []string
		for i := range 3 {
			x := filepath.Join(p, fmt.Sprint(i))
			must(os.Mkdir(x, 0700))
			out = append(out, x)
		}
		return out
	}
	noOutput := func(ds []string) {
		for _, d := range ds {
			a, e := os.ReadDir(d)
			must(e)
			if len(a) != 0 {
				t.Fatal("refused workflow wrote medium", d)
			}
		}
	}
	missing := mediaDirs("missing")
	_, e = writeMedia(inc, 2, 1, missing, "missing base")
	if e == nil {
		t.Fatal("dependent medium accepted without base")
	}
	noOutput(missing)
	extra := mediaDirs("extra")
	_, e = writeMediaWithBases(inc, 2, 1, extra, "unrelated", []string{base, unrelated})
	if e == nil {
		t.Fatal("unrelated dependency accepted")
	}
	noOutput(extra)
	bm, e := writeMedia(base, 2, 1, mediaDirs("base-media"), "base")
	must(e)
	if len(bm.Bases) != 0 || len(bm.Media) != 3 {
		t.Fatal("ordinary unchanged")
	}
	im, e := writeMediaWithBases(inc, 2, 1, mediaDirs("inc-media"), "dependent child", []string{base})
	must(e)
	if !slices.Equal(im.Bases, []string{baseStats.ID}) || im.Archive != child.ID || len(im.Media) != 3 || len(im.Roots) != 1 || len(im.Roots[0].BaseNeeds) != 1 || im.Roots[0].BaseNeeds[0].Archive != baseStats.ID || im.Roots[0].BaseNeeds[0].Bytes <= 0 {
		t.Fatal("actual explicit base dependency", im)
	}
	// Use already-created actual base and child media as the planning sources for a second increment.
	bases := append(slices.Clone(bm.Media), im.Media...)
	gm, e := writeMediaWithBases(inc2, 2, 1, mediaDirs("grand-media"), "transitive", bases)
	must(e)
	if !slices.Contains(gm.Bases, baseStats.ID) || !slices.Contains(gm.Bases, child.ID) || len(gm.Bases) != 2 || gm.Archive != grand.ID {
		t.Fatal("transitive actual closure", gm)
	}
	for _, mm := range []MediaStats{im, gm} {
		for _, p := range mm.Media {
			f, e := os.Open(p)
			must(e)
			info, _, e := readMedium(f)
			must(e)
			must(f.Close())
			if !slices.Equal(info.Bases, mm.Bases) || info.Archive != mm.Archive || len(info.Roots) != 1 {
				t.Fatal("persisted base declaration", info)
			}
		}
	}
	if v, e := openBundles(im.Media, false); e == nil {
		closeBundles(v)
		t.Fatal("dependency cannot be silently ignored")
	}
	// Select two of each actual 2+1 set; exact degraded archive read using ordinary native bundle path.
	names := []string{gm.Media[2], gm.Media[0], im.Media[2], im.Media[0], bm.Media[2], bm.Media[0]}
	v, e := openBundles(names, false)
	must(e)
	defer closeBundles(v)
	for i, rt := range []*FileTreeRoot{r0, r1, r2} {
		native, e := v.FileTreeRootAt(rt.Tree, rt.Gen)
		must(e)
		if native.commit != rt.commit {
			t.Fatal("native root")
		}
		rd, e := v.FileTreeOpenReader(rt.Tree, rt.Gen)
		must(e)
		f, e := rd.Open("/body")
		must(e)
		expect := [][]byte{a, b, c}[i]
		got := make([]byte, len(expect))
		n, e := f.ReadAt(got, 0)
		if e != nil && e != io.EOF {
			must(e)
		}
		if n != len(got) || !bytes.Equal(got, expect) {
			t.Fatal("complete original source")
		}
		must(rd.Check())
		must(rd.Close())
	}
	// Restore to an independent native recipient using selected full dependency media sets.
	dest, e := OpenStore(filepath.Join(dir, "recipient"))
	must(e)
	defer dest.Close()
	_, e = dest.importArchives(v, []archiveRoot{{Kind: "tree", ID: r2.Tree, Generation: r2.Gen}})
	must(e)
	got, e := dest.FileTreeRootAt(r2.Tree, r2.Gen)
	must(e)
	if got.commit != r2.commit {
		t.Fatal("actual recipient")
	}
	vr, e := dest.Verify(true)
	must(e)
	if !vr.OK() {
		t.Fatal(vr.Issues)
	}
	// Explicit CLI media write through the same base closure, using ordinary archive base.
	cd := mediaDirs("cli")
	args := []string{"media", "-k", "2", "-m", "1", "-base", base}
	for _, x := range cd {
		args = append(args, "-to", x)
	}
	args = append(args, inc)
	runArchive(args)
	t.Logf("base_bytes=%d child_bytes=%d grand_bytes=%d child_local_need=%d child_base_need=%d grand_base_count=%d exact_degraded_read_and_recipient=true", baseStats.ArchiveBytes, child.ArchiveBytes, grand.ArchiveBytes, im.Roots[0].Bytes, im.Roots[0].BaseNeeds[0].Bytes, len(gm.Bases))
}
