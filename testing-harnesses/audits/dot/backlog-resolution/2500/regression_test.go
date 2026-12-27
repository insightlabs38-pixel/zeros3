package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"testing"
	"time"
)

func TestBacklogSharedDependentRecall2500(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
		t.Fatal("fixture pin")
	}
	dir := t.TempDir()
	s, e := OpenStore(filepath.Join(dir, "source"))
	must(e)
	defer s.Close()
	r, e := s.FileTreeCreate()
	must(e)
	write := func(r *FileTreeRoot, b []byte) *FileTreeRoot {
		w, e := s.FileTreeOpen(r.Tree, r.Gen)
		must(e)
		f, e := w.OpenFile("body", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
		must(e)
		n, e := f.WriteAt(b, 0)
		must(e)
		if n != len(b) {
			t.Fatal("write")
		}
		must(f.Close())
		z, e := w.Commit()
		must(e)
		must(w.Close())
		return z
	}
	data := [3][]byte{bytes.Clone(raw[:6<<20]), bytes.Clone(raw[:6<<20]), bytes.Clone(raw[:6<<20])}
	copy(data[1][1<<20:(1<<20)+65536], raw[7<<20:(7<<20)+65536])
	copy(data[2][3<<20:(3<<20)+65536], raw[8<<20:(8<<20)+65536])
	var roots [3]*FileTreeRoot
	var paths [3]string
	var ars [3]ArchiveStats
	var media [3]MediaStats
	for i := 0; i < 3; i++ {
		r = write(r, data[i])
		roots[i] = r
		paths[i] = filepath.Join(dir, fmt.Sprintf("archive-%d.tar", i))
		f, e := os.Create(paths[i])
		must(e)
		var base *Store
		if i > 0 {
			base, e = openBundles([]string{paths[0]}, false)
			must(e)
		}
		ars[i], e = writeArchive(s, base, []archiveRoot{{Kind: "tree", ID: r.Tree, Generation: r.Gen}}, f, archiveOptions{codec: archRaw, workers: 2})
		must(e)
		must(f.Close())
		if base != nil {
			must(closeBundles(base))
			if !slices.Equal(ars[i].Bases, []string{ars[0].ID}) || ars[i].External == 0 {
				t.Fatal("actual base dependency", ars[i])
			}
		}
		var ds []string
		for j := 0; j < 3; j++ {
			d := filepath.Join(dir, fmt.Sprintf("media-%d-%d", i, j))
			must(os.Mkdir(d, 0700))
			ds = append(ds, d)
		}
		if i == 0 {
			media[i], e = writeMedia(paths[i], 2, 1, ds, "base")
		} else {
			media[i], e = writeMediaWithBases(paths[i], 2, 1, ds, "child", []string{paths[0]})
		}
		must(e)
	}
	type plan struct {
		info       MediumInfo
		g          protGeom
		need       [][]int
		boot, sums []byte
		roots      []archiveRoot
	}
	pl := func(idx int) map[string]*plan {
		target := archiveRoot{Kind: "tree", ID: roots[idx].Tree, Generation: roots[idx].Gen}
		names := []string{media[0].Media[1], media[0].Media[2], media[idx].Media[1], media[idx].Media[2]}
		v, e := openBundles(names, false)
		must(e)
		defer closeBundles(v)
		need, e := mediaNeed(v, []archiveRoot{target})
		must(e)
		out := map[string]*plan{}
		for _, a := range v.bundles.archives {
			m, ok := a.f.(*mediaSet)
			if !ok {
				t.Fatal("actual set")
			}
			p := &plan{info: m.info, g: m.g, need: make([][]int, m.g.k+m.g.m)}
			if m.info.Archive == media[idx].Archive {
				p.roots = []archiveRoot{target}
			}
			for j, sl := range mediaSlices(m.g, need[a]) {
				p.need[j] = sl
			}
			for _, b := range m.info.Bootstrap {
				raw := make([]byte, b.Len)
				_, e = m.boot.ReadAt(raw, m.bootAt+b.From)
				must(e)
				p.boot = append(p.boot, raw...)
			}
			for _, col := range m.sums {
				for _, h := range col {
					p.sums = append(p.sums, h[:]...)
				}
			}
			out[m.info.Archive] = p
		}
		if len(out) != 2 {
			t.Fatal("exact dependency closure")
		}
		return out
	}
	a, b := pl(1), pl(2)
	baseID := media[0].Archive
	x, y := a[baseID], b[baseID]
	if x.info.Set != y.info.Set || x.info.Archive != y.info.Archive || !bytes.Equal(x.boot, y.boot) || !bytes.Equal(x.sums, y.sums) {
		t.Fatal("base identity")
	}
	union := *x
	union.need = make([][]int, len(x.need))
	for i := range union.need {
		union.need[i] = slices.Compact(slices.Sorted(slices.Values(append(slices.Clone(x.need[i]), y.need[i]...))))
	}
	type receipt struct {
		dir                                string
		need, staged, allocated, fileBytes int64
		rebuild, submissions               int
		model                              float64
	}
	stage := func(label string, p *plan, mm MediaStats) receipt {
		jdir := filepath.Join(dir, label)
		must(os.Mkdir(jdir, 0700))
		if p.info.Set != mm.Set || p.info.Archive != mm.Archive {
			t.Fatal("exact set identity")
		}
		job := RecallJob{Format: recallFormat, Version: 1, Set: mm.Set, Archive: mm.Archive, Roots: p.roots, Need: p.need, Lost: []int{0}, Created: time.Now().UTC()}
		j, e := json.MarshalIndent(job, "", " ")
		must(e)
		m, e := json.MarshalIndent(p.info, "", " ")
		must(e)
		for n, v := range map[string][]byte{recallFile: append(j, '\n'), "medium.json": append(m, '\n'), "bootstrap.bin": p.boot, "slices.bin": p.sums} {
			must(writeFileSync(filepath.Join(jdir, n), v))
		}
		first, e := runRecall(jdir, nil, nil, nil, []string{mm.Media[1]}, mediaGeometries["tape"], false)
		must(e)
		last, e := runRecall(jdir, nil, nil, nil, []string{mm.Media[2]}, mediaGeometries["tape"], false)
		must(e)
		if last.Status != "complete" {
			t.Fatal("actual delayed recall", last)
		}
		var alloc, logical int64
		must(filepath.WalkDir(jdir, func(p string, d fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if d.Type().IsRegular() {
				v, e := d.Info()
				if e != nil {
					return e
				}
				logical += v.Size()
				alloc += v.Sys().(*syscall.Stat_t).Blocks * 512
			}
			return nil
		}))
		t.Logf("label=%s first=%s need=%d staged=%d rebuilt=%d allocated=%d fileBytes=%d tape-model-seconds=%.3f", label, first.Status, last.Needed, last.Staged, last.Rebuilt, alloc, logical, first.ModelSec+last.ModelSec)
		return receipt{jdir, last.Needed, last.Staged, alloc, logical, last.Rebuilt, 2, first.ModelSec + last.ModelSec}
	}
	oldA := stage("independent-base-A", x, media[0])
	oldB := stage("independent-base-B", y, media[0])
	u := stage("shared-base", &union, media[0])
	childA := stage("child-A", a[media[1].Archive], media[1])
	childB := stage("child-B", b[media[2].Archive], media[2])
	if u.need >= oldA.need+oldB.need || u.allocated >= oldA.allocated+oldB.allocated {
		t.Fatal("no actual shared savings", u, oldA, oldB)
	}
	for _, arm := range []struct {
		label string
		bases []receipt
	}{{"independent", []receipt{oldA, oldB}}, {"shared", []receipt{u, u}}} {
		for i := 1; i <= 2; i++ {
			child := []receipt{childA, childB}[i-1]
			v, e := openBundles([]string{arm.bases[i-1].dir, child.dir}, false)
			must(e)
			r, e := v.FileTreeRootAt(roots[i].Tree, roots[i].Gen)
			must(e)
			if r.commit != roots[i].commit {
				t.Fatal("target root")
			}
			rd, e := v.FileTreeOpenReader(r.Tree, r.Gen)
			must(e)
			f, e := rd.Open("body")
			must(e)
			got := make([]byte, len(data[i]))
			n, e := f.ReadAt(got, 0)
			if e != nil && e != io.EOF {
				must(e)
			}
			if n != len(got) || !bytes.Equal(got, data[i]) {
				t.Fatal("actual exact read", arm.label, i)
			}
			must(rd.Check())
			must(rd.Close())
			dst, e := OpenStore(filepath.Join(dir, fmt.Sprintf("recipient-%s-%d", arm.label, i)))
			must(e)
			_, e = dst.importArchives(v, []archiveRoot{{Kind: "tree", ID: r.Tree, Generation: r.Gen}})
			must(e)
			vfy, e := dst.Verify(true)
			must(e)
			if !vfy.OK() {
				t.Fatal(vfy.Issues)
			}
			must(dst.Close())
			must(closeBundles(v))
		}
	}
	t.Logf("actual independent total need=%d staged=%d allocated=%d submissions=%d tape-model=%.3f; shared need=%d staged=%d allocated=%d submissions=%d tape-model=%.3f; exact four native recipients", oldA.need+oldB.need+childA.need+childB.need, oldA.staged+oldB.staged+childA.staged+childB.staged, oldA.allocated+oldB.allocated+childA.allocated+childB.allocated, 8, oldA.model+oldB.model+childA.model+childB.model, u.need+childA.need+childB.need, u.staged+childA.staged+childB.staged, u.allocated+childA.allocated+childB.allocated, 6, u.model+childA.model+childB.model)
}
