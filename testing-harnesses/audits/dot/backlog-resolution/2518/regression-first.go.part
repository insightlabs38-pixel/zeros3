package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
)

func TestBacklogMixedRecallGroup2518(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	if x := os.Getenv("ZS_MIXED_RECALL_2518"); x != "" {
		var args []string
		must(json.Unmarshal([]byte(x), &args))
		runArchive(args)
		return
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
		t.Fatal("source pin")
	}
	dir := t.TempDir()
	s, e := OpenStore(filepath.Join(dir, "source"))
	must(e)
	defer s.Close()
	r, e := s.FileTreeCreate()
	must(e)
	treeWrite := func(r *FileTreeRoot, b []byte) *FileTreeRoot {
		w, e := s.FileTreeOpen(r.Tree, r.Gen)
		must(e)
		f, e := w.OpenFile("/body", os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
		must(e)
		n, e := f.WriteAt(b, 0)
		must(e)
		if n != len(b) {
			t.Fatal("tree write")
		}
		must(f.Close())
		rr, e := w.Commit()
		must(e)
		must(w.Close())
		return rr
	}
	a := bytes.Clone(raw[:6<<20])
	r0 := treeWrite(r, a)
	b := bytes.Clone(a)
	copy(b[1<<20:(1<<20)+65536], raw[7<<20:(7<<20)+65536])
	r1 := treeWrite(r0, b)
	c := bytes.Clone(a)
	copy(c[3<<20:(3<<20)+65536], raw[8<<20:(8<<20)+65536])
	r2 := treeWrite(r1, c)
	vol, e := s.VolumeCreate(4<<20, VolumeGeometry{Block: 4096, Fanout: 64})
	must(e)
	w, e := s.VolumeOpenWriter(vol.Volume, vol.Gen)
	must(e)
	v0data := bytes.Clone(raw[:4<<20])
	n, e := w.WriteAt(v0data, 0)
	must(e)
	if n != len(v0data) {
		t.Fatal("volume write")
	}
	v0, e := w.Commit()
	must(e)
	must(w.Close())
	w, e = s.VolumeOpenWriter(v0.Volume, v0.Gen)
	must(e)
	vdata := bytes.Clone(v0data)
	replacement := raw[9<<20 : (9<<20)+65536]
	copy(vdata[2<<20:(2<<20)+65536], replacement)
	n, e = w.WriteAt(replacement, 2<<20)
	must(e)
	if n != len(replacement) {
		t.Fatal("volume edit")
	}
	v1, e := w.Commit()
	must(e)
	must(w.Close())
	targets := []archiveRoot{{Kind: "tree", ID: r1.Tree, Generation: r1.Gen}, {Kind: "tree", ID: r2.Tree, Generation: r2.Gen}, {Kind: "volume", ID: v1.Volume, Generation: v1.Gen}}
	var paths [4]string
	var ar [4]ArchiveStats
	var mm [4]MediaStats
	for i := 0; i < 4; i++ {
		paths[i] = filepath.Join(dir, fmt.Sprintf("archive-%d.tar", i))
		var base *Store
		var roots []archiveRoot
		if i == 0 {
			roots = []archiveRoot{{Kind: "tree", ID: r0.Tree, Generation: r0.Gen}, {Kind: "volume", ID: v0.Volume, Generation: v0.Gen}}
		} else {
			base, e = openBundles([]string{paths[0]}, false)
			must(e)
			roots = []archiveRoot{targets[i-1]}
		}
		f, e := os.Create(paths[i])
		must(e)
		ar[i], e = writeArchive(s, base, roots, f, archiveOptions{codec: archRaw, workers: 2})
		must(e)
		must(f.Close())
		if base != nil {
			must(closeBundles(base))
			if ar[i].External == 0 || !slices.Equal(ar[i].Bases, []string{ar[0].ID}) {
				t.Fatal("actual shared dependency", ar[i])
			}
		}
		var ds []string
		for j := 0; j < 3; j++ {
			d := filepath.Join(dir, fmt.Sprintf("media-%d-%d", i, j))
			must(os.Mkdir(d, 0700))
			ds = append(ds, d)
		}
		if i == 0 {
			mm[i], e = writeMedia(paths[i], 2, 1, ds, "base")
		} else {
			mm[i], e = writeMediaWithBases(paths[i], 2, 1, ds, "child", []string{paths[0]})
		}
		must(e)
	}
	expected := map[string][][]int{}
	var separate int64
	geoms := map[string]protGeom{}
	for i, target := range targets {
		v, e := openBundles([]string{mm[0].Media[1], mm[0].Media[2], mm[i+1].Media[1], mm[i+1].Media[2]}, false)
		must(e)
		need, e := mediaNeed(v, []archiveRoot{target})
		must(e)
		for _, a := range v.bundles.archives {
			m := a.f.(*mediaSet)
			geoms[m.info.Set] = m.g
			sl := mediaSlices(m.g, need[a])
			x := expected[m.info.Set]
			if x == nil {
				x = make([][]int, m.g.k+m.g.m)
			}
			for j, ls := range sl {
				for _, k := range ls {
					lo, hi := m.g.span(j, k)
					separate += hi - lo
				}
				x[j] = slices.Compact(slices.Sorted(slices.Values(append(x[j], ls...))))
			}
			expected[m.info.Set] = x
		}
		must(closeBundles(v))
	}
	var boots []string
	for _, m := range mm {
		boots = append(boots, m.Media[1])
	}
	job := filepath.Join(dir, "group")
	st, e := runRecall(job, targets, nil, []int{0}, boots, mediaGeometries["none"], false)
	must(e)
	if st.Status != "waiting" || len(st.Sets) != 4 {
		t.Fatal("actual initial parent", st)
	}
	p, children, e := readRecallGroup(job)
	must(e)
	if len(p.Roots) != 3 || len(children) != 4 {
		t.Fatal("actual mixed roots", p)
	}
	for _, target := range targets {
		if !slices.ContainsFunc(p.Roots, func(r archiveRoot) bool {
			return r.Kind == target.Kind && r.ID == target.ID && r.Generation == target.Generation
		}) {
			t.Fatal("exact selected root missing", target)
		}
	}
	var union int64
	for _, child := range children {
		x, ok := expected[child.entry.Set]
		if !ok || len(x) != len(child.job.Need) {
			t.Fatal("expected exact set union")
		}
		g := geoms[child.entry.Set]
		for j, ls := range x {
			if !slices.Equal(ls, child.job.Need[j]) {
				t.Fatal("actual child need differs from independent union", child.entry.Set, j)
			}
			for _, k := range ls {
				lo, hi := g.span(j, k)
				union += hi - lo
			}
		}
	}
	if union >= separate {
		t.Fatal("real shared base did not reduce need", union, separate)
	}
	for i, j := range []int{3, 1, 0, 2} {
		st, e = runRecall(job, nil, nil, nil, []string{mm[j].Media[2]}, mediaGeometries["none"], false)
		must(e)
		want := "waiting"
		if i == 3 {
			want = "complete"
		}
		if st.Status != want {
			t.Fatal("delayed mixed roots", i, st)
		}
		t.Logf("arrival=%d status=%s need=%d staged=%d rebuilt=%d", i, st.Status, st.Needed, st.Staged, st.Rebuilt)
	}
	v, e := openBundles([]string{job}, false)
	must(e)
	check := func(v *Store) {
		for i, r := range []*FileTreeRoot{r1, r2} {
			rr, e := v.FileTreeRootAt(r.Tree, r.Gen)
			must(e)
			if rr.commit != r.commit {
				t.Fatal("tree commit")
			}
			rd, e := v.FileTreeOpenReader(r.Tree, r.Gen)
			must(e)
			f, e := rd.Open("/body")
			must(e)
			want := [][]byte{b, c}[i]
			got := make([]byte, len(want))
			n, e := f.ReadAt(got, 0)
			if e != nil && e != io.EOF {
				must(e)
			}
			if n != len(got) || !bytes.Equal(got, want) {
				t.Fatal("tree exact")
			}
			must(rd.Check())
			must(rd.Close())
		}
		vr, e := v.VolumeRootAt(v1.Volume, v1.Gen)
		must(e)
		if vr.commit != v1.commit {
			t.Fatal("volume commit")
		}
		rd, e := v.VolumeOpenReader(v1.Volume, v1.Gen)
		must(e)
		got := make([]byte, len(vdata))
		n, e := rd.ReadAt(got, 0)
		if e != nil && e != io.EOF {
			must(e)
		}
		if n != len(vdata) || !bytes.Equal(got, vdata) {
			t.Fatal("volume exact")
		}
		must(rd.Close())
	}
	check(v)
	must(closeBundles(v))
	destPath := filepath.Join(dir, "dest")
	args, e := json.Marshal([]string{"import", "-store", destPath, job})
	must(e)
	cmd := exec.Command(os.Args[0], "-test.run=^TestBacklogMixedRecallGroup2518$")
	cmd.Env = append(os.Environ(), "ZS_MIXED_RECALL_2518="+string(args))
	if out, e := cmd.CombinedOutput(); e != nil {
		t.Fatal("actual CLI import", e, string(out))
	}
	dest, e := OpenStoreShared(destPath)
	must(e)
	defer dest.Close()
	check(dest)
	tg, e := dest.rootGenerations(fileTreeKind, r1.Tree)
	must(e)
	vg, e := dest.VolumeGenerations(v1.Volume)
	must(e)
	if !slices.Equal(tg, []uint64{r1.Gen, r2.Gen}) || !slices.Equal(vg, []uint64{v1.Gen}) {
		t.Fatal("selected roots only", tg, vg)
	}
	vr, e := dest.Verify(true)
	must(e)
	if !vr.OK() {
		t.Fatal(vr.Issues)
	}
	t.Logf("actual mixed root exact selected %d, sets %d, independent needed=%d union=%d staged=%d", len(p.Roots), len(children), separate, union, st.Staged)
}
