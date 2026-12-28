package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
)

func TestBacklogLaterRecallGroupSeed3311(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	if x := os.Getenv("ZS_LATER_RECALL_3304"); x != "" {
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
			if !slices.Equal(ar[i].Bases, []string{ar[0].ID}) || (i < 3 && ar[i].External == 0) {
				t.Fatal("actual shared dependency", ar[i])
			}
			if child, e := openBundles([]string{paths[i]}, false); e == nil {
				closeBundles(child)
				t.Fatal("declared child unexpectedly opened without base")
			}
			t.Logf("child=%d externalRecordCount=%d declaredBase=%s", i, ar[i].External, ar[i].Bases[0])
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
	// This is not the earlier union-at-plan-time experiment. The first request
	// already completed before the next independent roots are requested.
	geo := mediaGeometries["none"]
	old := filepath.Join(dir, "first-group")
	var oldMedia, newMedia, boots []string
	oldMedia = append(oldMedia, mm[0].Media...)
	oldMedia = append(oldMedia, mm[1].Media...)
	for _, i := range []int{0, 2, 3} {
		newMedia = append(newMedia, mm[i].Media...)
		boots = append(boots, mm[i].Media[2])
	}
	st, e := runRecall(old, targets[:1], nil, nil, oldMedia, geo, false)
	must(e)
	if st.Status != "complete" {
		t.Fatal(st)
	}
	baseline := filepath.Join(dir, "later-baseline")
	seeded := filepath.Join(dir, "later-seeded")
	st, e = runRecall(baseline, targets[1:], nil, nil, boots, geo, false)
	must(e)
	if st.Status != "waiting" {
		t.Fatal(st)
	}
	st, e = runRecall(baseline, nil, nil, nil, newMedia, geo, false)
	must(e)
	if st.Status != "complete" {
		t.Fatal(st)
	}
	sumStage := func(st RecallStatus) int64 {
		var n int64
		for _, set := range st.Sets {
			for _, m := range set.Media {
				n += m.NewBytes
			}
		}
		return n
	}
	normal := sumStage(st)
	st, e = runRecall(seeded, targets[1:], nil, nil, boots, geo, false)
	must(e)
	if st.Status != "waiting" {
		t.Fatal(st)
	}
	sourceDigest := func() [32]byte {
		h := sha256.New()
		must(filepath.WalkDir(old, func(p string, d fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if d.IsDir() {
				return nil
			}
			b, e := os.ReadFile(p)
			if e != nil {
				return e
			}
			rel, e := filepath.Rel(old, p)
			if e != nil {
				return e
			}
			fmt.Fprintf(h, "%s:%x\n", rel, sha256.Sum256(b))
			return nil
		}))
		var z [32]byte
		copy(z[:], h.Sum(nil))
		return z
	}
	d0 := sourceDigest()
	reused, sets, e := referenceRecallGroupSeed3304(seeded, old)
	must(e)
	if reused == 0 || reused >= normal || sets != 1 {
		t.Fatal("expected shared base only", reused, normal, sets)
	}
	again, againSets, e := referenceRecallGroupSeed3304(seeded, old)
	must(e)
	if again != 0 || againSets != 0 {
		t.Fatal("non-idempotent seed", again, againSets)
	}
	st, e = runRecall(seeded, nil, nil, nil, newMedia, geo, false)
	must(e)
	if st.Status != "complete" {
		t.Fatal(st)
	}
	remain := sumStage(st)
	if reused+remain != normal {
		t.Fatal("stage coverage", reused, remain, normal)
	}
	if d0 != sourceDigest() {
		t.Fatal("first completed group changed")
	}
	check := func(v *Store) {
		rr, e := v.FileTreeRootAt(r2.Tree, r2.Gen)
		must(e)
		if rr.commit != r2.commit {
			t.Fatal("new tree commit")
		}
		rd, e := v.FileTreeOpenReader(r2.Tree, r2.Gen)
		must(e)
		f, e := rd.Open("/body")
		must(e)
		got := make([]byte, len(c))
		k, e := f.ReadAt(got, 0)
		if e != nil && e != io.EOF {
			must(e)
		}
		if k != len(c) || !bytes.Equal(got, c) {
			t.Fatal("new tree differs")
		}
		must(rd.Check())
		must(rd.Close())
		vr, e := v.VolumeRootAt(v1.Volume, v1.Gen)
		must(e)
		if vr.commit != v1.commit {
			t.Fatal("new volume commit")
		}
		volReader, e := v.VolumeOpenReader(v1.Volume, v1.Gen)
		must(e)
		got = make([]byte, len(vdata))
		k, e = volReader.ReadAt(got, 0)
		if e != nil && e != io.EOF {
			must(e)
		}
		if k != len(got) || !bytes.Equal(got, vdata) {
			t.Fatal("new volume differs")
		}
		must(volReader.Close())
	}
	for _, group := range []string{baseline, seeded} {
		v, e := openBundles([]string{group}, false)
		must(e)
		check(v)
		must(closeBundles(v))
		destPath := group + "-import"
		args, e := json.Marshal([]string{"import", "-store", destPath, group})
		must(e)
		cmd := exec.Command(os.Args[0], "-test.run=^TestBacklogLaterRecallGroupSeed3311$")
		cmd.Env = append(os.Environ(), "ZS_LATER_RECALL_3304="+string(args))
		if out, e := cmd.CombinedOutput(); e != nil {
			t.Fatal("actual CLI import", e, string(out))
		}
		v, e = OpenStoreShared(destPath)
		must(e)
		check(v)
		tg, e := v.rootGenerations(fileTreeKind, r2.Tree)
		must(e)
		vg, e := v.VolumeGenerations(v1.Volume)
		must(e)
		if !slices.Equal(tg, []uint64{r2.Gen}) || !slices.Equal(vg, []uint64{v1.Gen}) {
			t.Fatal("later selected roots only", tg, vg)
		}
		report, e := v.Verify(true)
		must(e)
		if !report.OK() {
			t.Fatal(report.Issues)
		}
		must(v.Close())
	}
	t.Logf("later distinct root requests: physical stage %d -> %d, local proven transferred %d, shared sets %d; both exact native imported roots and old request unchanged", normal, remain, reused, sets)
}

// Test-only reference reads both previously sealed group declarations, then
// stages verified marks for overlapping same-set children; no mutable linking.
func referenceRecallGroupSeed3304(dst, src string) (int64, int, error) {
	_, a, e := readRecallGroup(dst)
	if e != nil {
		return 0, 0, e
	}
	_, b, e := readRecallGroup(src)
	if e != nil {
		return 0, 0, e
	}
	old := map[string]recallGroupChild{}
	for _, c := range b {
		old[c.entry.Set] = c
	}
	var n int64
	var sets int
	for _, c := range a {
		v, ok := old[c.entry.Set]
		if !ok {
			continue
		}
		if c.entry.Archive != v.entry.Archive || c.entry.SumsSHA != v.entry.SumsSHA || c.info.BootstrapSHA != v.info.BootstrapSHA || c.info.ArchiveBytes != v.info.ArchiveBytes || c.info.Media != v.info.Media || c.info.DataMedia != v.info.DataMedia || c.info.Slice != v.info.Slice || !slices.Equal(c.info.Bases, v.info.Bases) {
			return n, sets, fmt.Errorf("same-set declaration mismatch")
		}
		m, e := openRecallSet(v.dir)
		if e != nil {
			return n, sets, e
		}
		before := n
		for j, ls := range c.job.Need {
			done, e := readRecallDone(c.dir, j, m.g.slices(j))
			if e != nil {
				m.Close()
				return n, sets, e
			}
			var todo []int
			for _, s := range ls {
				if !done[s] && m.slice(j, s) != nil {
					todo = append(todo, s)
				}
			}
			if len(todo) == 0 {
				continue
			}
			k, e := stageColumn(c.dir, m.g, j, todo, m.src[j], m.sums[j])
			for _, s := range todo[:k] {
				lo, hi := m.g.span(j, s)
				n += hi - lo
			}
			if e != nil {
				m.Close()
				return n, sets, e
			}
		}
		if e := m.Close(); e != nil {
			return n, sets, e
		}
		if n > before {
			sets++
		}
	}
	return n, sets, nil
}
