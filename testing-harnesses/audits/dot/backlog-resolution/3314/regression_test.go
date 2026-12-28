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

func TestBacklogNativeRecallGroupSeed3314(t *testing.T) {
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
	if _, e := seedRecallGroup(old, old); e == nil {
		t.Fatal("self seed")
	}
	lock, e := lockRecallGroup(seeded, true)
	must(e)
	if _, e = seedRecallGroup(seeded, old); e == nil {
		t.Fatal("busy target lock ignored")
	}
	must(lock.Close())
	lock, e = lockRecallGroup(old, true)
	must(e)
	if _, e = seedRecallGroup(seeded, old); e == nil {
		t.Fatal("busy source lock ignored")
	}
	must(lock.Close())
	seededReport, e := seedRecallGroup(seeded, old)
	must(e)
	reused, sets := seededReport.ReusedBytes, seededReport.MatchedSets
	if reused == 0 || reused >= normal || sets != 1 {
		t.Fatal("expected shared base only", reused, normal, sets)
	}
	args, e := json.Marshal([]string{"recall", "-job", seeded, "-seed", old})
	must(e)
	cmd := exec.Command(os.Args[0], "-test.run=^TestBacklogNativeRecallGroupSeed3314$")
	cmd.Env = append(os.Environ(), "ZS_LATER_RECALL_3304="+string(args))
	cli, e := cmd.CombinedOutput()
	must(e)
	var again RecallGroupSeedStatus
	dec := json.NewDecoder(bytes.NewReader(cli))
	must(dec.Decode(&again))
	if again.ReusedBytes != 0 || again.Status != "waiting" {
		t.Fatal("non-idempotent CLI seed", again)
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
	aliasDest := filepath.Join(dir, "alias-seed")
	st, e = runRecall(aliasDest, targets[1:], nil, nil, boots, geo, false)
	must(e)
	_, as, e := readRecallGroup(old)
	must(e)
	_, ad, e := readRecallGroup(aliasDest)
	must(e)
	linked := false
	for _, x := range as {
		for _, y := range ad {
			if x.entry.Set != y.entry.Set {
				continue
			}
			g := recoveryGeom(x.info.ArchiveBytes, x.info.DataMedia, x.info.Media-x.info.DataMedia)
			for j := range g.k + g.m {
				prior, target := recallPath(x.dir, "col", j), recallPath(y.dir, "col", j)
				if _, e := os.Stat(prior); e != nil {
					continue
				}
				if _, e := os.Stat(target); !os.IsNotExist(e) {
					continue
				}
				must(os.Link(prior, target))
				if _, e = seedRecallGroup(aliasDest, old); e == nil {
					t.Fatal("aliased mutable file accepted")
				}
				must(os.Remove(target))
				linked = true
				break
			}
			if linked {
				break
			}
		}
		if linked {
			break
		}
	}
	if !linked || d0 != sourceDigest() {
		t.Fatal("alias control did not preserve source")
	}

	badSource := filepath.Join(dir, "copy-old-damaged")
	must(filepath.WalkDir(old, func(path string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		rel, e := filepath.Rel(old, path)
		if e != nil {
			return e
		}
		to := filepath.Join(badSource, rel)
		if d.IsDir() {
			return os.MkdirAll(to, 0700)
		}
		b, e := os.ReadFile(path)
		if e != nil {
			return e
		}
		return os.WriteFile(to, b, 0600)
	}))
	badDest := filepath.Join(dir, "later-damaged-seed")
	st, e = runRecall(badDest, targets[1:], nil, nil, boots, geo, false)
	must(e)
	_, bs, e := readRecallGroup(badSource)
	must(e)
	_, bd, e := readRecallGroup(badDest)
	must(e)
	var damagedBytes int64
	var changedFile string
	var changedDigest [32]byte
	for _, x := range bs {
		for _, y := range bd {
			if x.entry.Set != y.entry.Set {
				continue
			}
			m, e := openRecallSet(x.dir)
			must(e)
			for j, ls := range y.job.Need {
				for _, i := range ls {
					b := m.slice(j, i)
					if len(b) == 0 {
						continue
					}
					lo, hi := m.g.span(j, i)
					p := recallPath(x.dir, "col", j)
					f, e := os.OpenFile(p, os.O_RDWR, 0)
					must(e)
					b[0] ^= 1
					_, e = f.WriteAt(b[:1], lo)
					must(e)
					must(f.Sync())
					must(f.Close())
					damagedBytes = hi - lo
					changedFile = p
					all, e := os.ReadFile(p)
					must(e)
					changedDigest = sha256.Sum256(all)
					break
				}
				if damagedBytes > 0 {
					break
				}
			}
			must(m.Close())
			if damagedBytes > 0 {
				break
			}
		}
		if damagedBytes > 0 {
			break
		}
	}
	if damagedBytes == 0 {
		t.Fatal("no actual overlapping marked slice")
	}
	badReport, e := seedRecallGroup(badDest, badSource)
	must(e)
	if badReport.ReusedBytes != reused-damagedBytes {
		t.Fatal("damaged source reused or unrelated good slice lost", badReport, damagedBytes, reused)
	}
	all, e := os.ReadFile(changedFile)
	must(e)
	if sha256.Sum256(all) != changedDigest {
		t.Fatal("damaged source was modified")
	}
	st, e = runRecall(badDest, nil, nil, nil, newMedia, geo, false)
	must(e)
	if st.Status != "complete" || sumStage(st) != remain+damagedBytes {
		t.Fatal("damaged source control did not restage", st)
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
	for _, group := range []string{baseline, seeded, badDest} {
		v, e := openBundles([]string{group}, false)
		must(e)
		check(v)
		must(closeBundles(v))
		destPath := group + "-import"
		args, e := json.Marshal([]string{"import", "-store", destPath, group})
		must(e)
		cmd := exec.Command(os.Args[0], "-test.run=^TestBacklogNativeRecallGroupSeed3314$")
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
