package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestBacklogDependencyRecall2492(t *testing.T) {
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
	target := archiveRoot{Kind: "tree", ID: r2.Tree, Generation: r2.Gen}
	sources := []string{bm.Media[1], im.Media[1], gm.Media[1]}
	// Capture actual global native need from one bootstrap medium of each
	// dependency; only if the current implementation genuinely needs more
	// availability use the explicitly recorded two-medium fallback.
	view, e := openBundles(sources, false)
	var needs map[*archiveFile][][2]int64
	if e == nil {
		needs, e = mediaNeed(view, []archiveRoot{target})
	}
	bootstrapOnly := e == nil
	if e != nil {
		t.Logf("single-bootstrap planning not supported: %v", e)
		if view != nil {
			closeBundles(view)
		}
		sources = []string{bm.Media[1], bm.Media[2], im.Media[1], im.Media[2], gm.Media[1], gm.Media[2]}
		view, e = openBundles(sources, false)
		must(e)
		needs, e = mediaNeed(view, []archiveRoot{target})
		must(e)
	}
	if len(view.bundles.archives) != 3 {
		t.Fatal("actual transitive closure")
	}
	byID := map[string]MediaStats{bm.Archive: bm, im.Archive: im, gm.Archive: gm}
	jobs := map[string]string{}
	byteNeed := map[string]int64{}
	parent := filepath.Join(dir, "recall-parent")
	must(os.Mkdir(parent, 0700))
	var planIDs []string
	for _, a := range view.bundles.archives {
		aid := fmt.Sprintf("%x", a.id)
		media, ok := a.f.(*mediaSet)
		if !ok {
			t.Fatal("not actual media source")
		}
		if _, ok = byID[aid]; !ok || aid != media.info.Archive {
			t.Fatal("actual archive/source identity")
		}
		jobdir := filepath.Join(parent, aid)
		must(os.Mkdir(jobdir, 0700))
		jobs[aid] = jobdir
		planIDs = append(planIDs, aid)
		job := RecallJob{Format: recallFormat, Version: 1, Set: media.info.Set, Archive: aid, Need: make([][]int, media.g.k+media.g.m), Lost: []int{0}, Created: time.Now().UTC()}
		if aid == gm.Archive {
			job.Roots = []archiveRoot{target}
		}
		for j, list := range mediaSlices(media.g, needs[a]) {
			job.Need[j] = list
			for _, i := range list {
				lo, hi := media.g.span(j, i)
				byteNeed[aid] += hi - lo
			}
		}
		var boot, sums []byte
		for _, r := range media.info.Bootstrap {
			b := make([]byte, r.Len)
			_, e = media.boot.ReadAt(b, media.bootAt+r.From)
			must(e)
			boot = append(boot, b...)
		}
		for _, col := range media.sums {
			for _, h := range col {
				sums = append(sums, h[:]...)
			}
		}
		mi, e := json.MarshalIndent(media.info, "", " ")
		must(e)
		j, e := json.MarshalIndent(job, "", " ")
		must(e)
		for name, data := range map[string][]byte{"bootstrap.bin": boot, "slices.bin": sums, "medium.json": append(mi, '\n'), recallFile: append(j, '\n')} {
			must(writeFileSync(filepath.Join(jobdir, name), data))
		}
	}
	must(closeBundles(view))
	// The on-disk ordinary jobs are individually native; their global
	// dependency declaration is intentionally test-only, not native CLI.
	for _, aid := range planIDs {
		if byteNeed[aid] == 0 {
			t.Logf("dependency archive=%s bootstrap only", aid)
		}
	}
	targetJob := jobs[gm.Archive]
	before, e := os.ReadFile(filepath.Join(targetJob, recallFile))
	must(e)
	if _, e = runRecall(targetJob, nil, nil, nil, []string{bm.Media[1]}, mediaGeometries["none"], false); e == nil {
		t.Fatal("foreign medium accepted into target job")
	}
	after, e := os.ReadFile(filepath.Join(targetJob, recallFile))
	must(e)
	if !bytes.Equal(before, after) {
		t.Fatal("wrong source changed job")
	}
	// Arrival order differs across each dependency. Every lost data column
	// is reconstructed only after the ordinary native staged helper proof.
	var waiting, rebuilt int
	var staged, totalNeed int64
	for _, aid := range []string{gm.Archive, bm.Archive, im.Archive} {
		mm := byID[aid]
		job := jobs[aid]
		first, e := runRecall(job, nil, nil, nil, []string{mm.Media[1]}, mediaGeometries["none"], false)
		must(e)
		if first.Status == "waiting" {
			waiting++
		}
		last, e := runRecall(job, nil, nil, nil, []string{mm.Media[2]}, mediaGeometries["none"], false)
		must(e)
		if last.Status != "complete" || last.Needed != byteNeed[aid] {
			t.Fatal("actual per-set exact staged need", last, byteNeed[aid])
		}
		again, e := runRecall(job, nil, nil, nil, nil, mediaGeometries["none"], false)
		must(e)
		if again.Status != "complete" || again.Staged != last.Staged {
			t.Fatal("native offline resume", again)
		}
		totalNeed += last.Needed
		staged += last.Staged
		rebuilt += last.Rebuilt
		t.Logf("stage set=%s archive=%s first=%s needed=%d staged=%d rebuiltSlices=%d originalArchiveBytes=%d", last.Set, aid, first.Status, last.Needed, last.Staged, last.Rebuilt, mm.ArchiveBytes)
	}
	if waiting == 0 || rebuilt == 0 {
		t.Fatal("actual delayed and lost-column recovery not exercised", waiting, rebuilt)
	}
	names := []string{jobs[bm.Archive], jobs[im.Archive], jobs[gm.Archive]}
	v, e := openBundles(names, false)
	must(e)
	defer closeBundles(v)
	rt, e := v.FileTreeRootAt(r2.Tree, r2.Gen)
	must(e)
	if rt.commit != r2.commit {
		t.Fatal("native exact target root")
	}
	rd, e := v.FileTreeOpenReader(r2.Tree, r2.Gen)
	must(e)
	f, e := rd.Open("/body")
	must(e)
	got := make([]byte, len(c))
	n, e := f.ReadAt(got, 0)
	if e != nil && e != io.EOF {
		must(e)
	}
	if n != len(got) || !bytes.Equal(got, c) {
		t.Fatal("actual staged-only whole target")
	}
	must(rd.Check())
	must(rd.Close())
	dest, e := OpenStore(filepath.Join(dir, "recipient-delayed"))
	must(e)
	defer dest.Close()
	_, e = dest.importArchives(v, []archiveRoot{target})
	must(e)
	rt, e = dest.FileTreeRootAt(r2.Tree, r2.Gen)
	must(e)
	if rt.commit != r2.commit {
		t.Fatal("native exact recipient")
	}
	vr, e := dest.Verify(true)
	must(e)
	if !vr.OK() {
		t.Fatal(vr.Issues)
	}
	t.Logf("global exact delayed recall bootstrapOnly=%v sets=%d waiting=%d needed=%d staged=%d rebuilt=%d combinedArchiveBytes=%d completeNativeRecipient=true", bootstrapOnly, len(jobs), waiting, totalNeed, staged, rebuilt, bm.ArchiveBytes+im.ArchiveBytes+gm.ArchiveBytes)
}
