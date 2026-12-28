package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
)

func TestBacklogNativeRecallGroup2501(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	if mode := os.Getenv("ZS_RECALL_GROUP_2501_MODE"); mode != "" {
		var args []string
		must(json.Unmarshal([]byte(os.Getenv("ZS_RECALL_GROUP_2501_ARGS")), &args))
		if mode == "cut" {
			testHook = func(p string) {
				if p == "recall-group-before-publish" {
					os.Exit(73)
				}
			}
		}
		runArchive(args)
		return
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
	head := archiveRoot{Kind: "tree", ID: r2.Tree}
	boot := []string{bm.Media[1], im.Media[1], gm.Media[1]}
	loss := map[string][]int{bm.Set: {0}, im.Set: {0}, gm.Set: {0}}
	planned, e := runRecallWithLoss("", []archiveRoot{head}, nil, nil, loss, boot, mediaGeometries["none"], true)
	must(e)
	if planned.Status != "planned" || len(planned.Sets) != 3 || planned.Group == "" {
		t.Fatal("native multi-set plan", planned)
	}
	stranger, e := writeMedia(unrelated, 2, 1, mediaDirs("unrelated-media"), "unrelated")
	must(e)
	extraJob := filepath.Join(dir, "extra-group")
	if _, e = runRecall(extraJob, []archiveRoot{target}, nil, []int{0}, append(slices.Clone(boot), stranger.Media[1]), mediaGeometries["none"], false); e == nil {
		t.Fatal("unrelated initial set accepted")
	}
	if _, e = os.Stat(extraJob); !os.IsNotExist(e) {
		t.Fatal("unrelated initial group wrote destination", e)
	}
	missingJob := filepath.Join(dir, "missing-group")
	if _, e = runRecall(missingJob, []archiveRoot{target}, nil, []int{0}, boot[1:], mediaGeometries["none"], false); e == nil {
		t.Fatal("missing dependency accepted")
	}
	if _, e = os.Stat(missingJob); !os.IsNotExist(e) {
		t.Fatal("missing dependency wrote destination", e)
	}
	cli := func(mode string, args []string) ([]byte, error) {
		b, e := json.Marshal(args)
		must(e)
		cmd := exec.Command(os.Args[0], "-test.run=^TestBacklogNativeRecallGroup2501$", "-test.v")
		cmd.Env = append(os.Environ(), "ZS_RECALL_GROUP_2501_MODE="+mode, "ZS_RECALL_GROUP_2501_ARGS="+string(b))
		return cmd.CombinedOutput()
	}
	job := filepath.Join(dir, "group")
	args := []string{"recall", "-job", job, "-tree", r2.Tree, "-geometry", "none", "-lost", bm.Set + ":0", "-lost", im.Set + ":0", "-lost", gm.Set + ":0"}
	args = append(args, boot...)
	cut, e := cli("cut", args)
	var exit *exec.ExitError
	if !errors.As(e, &exit) || exit.ExitCode() != 73 {
		t.Fatal("actual parent process cut", e, string(cut))
	}
	if _, e = os.Stat(job); !os.IsNotExist(e) {
		t.Fatal("unpublished parent became visible", e)
	}
	out, e := cli("normal", args)
	if e != nil {
		t.Fatal("native CLI create", e, string(out))
	}
	p, children, e := readRecallGroup(job)
	must(e)
	if len(children) != 3 || len(p.Roots) != 1 || p.Roots[0].Generation != r2.Gen || p.Roots[0].ID != r2.Tree {
		t.Fatal("exact sealed head", p)
	}
	for _, c := range children {
		if !slices.Equal(c.job.Lost, []int{0}) {
			t.Fatal("per-set loss declaration")
		}
	}
	digestDir := func(path string) [32]byte {
		h := sha256.New()
		must(filepath.WalkDir(path, func(n string, d fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if d.Type().IsRegular() {
				r, e := filepath.Rel(path, n)
				if e != nil {
					return e
				}
				h.Write([]byte(r))
				b, e := os.ReadFile(n)
				if e != nil {
					return e
				}
				h.Write(b)
			}
			return nil
		}))
		return [32]byte(h.Sum(nil))
	}
	before := digestDir(job)
	if _, e = runRecall(job, nil, nil, nil, []string{stranger.Media[1]}, mediaGeometries["none"], false); e == nil {
		t.Fatal("foreign existing group source accepted")
	}
	if before != digestDir(job) {
		t.Fatal("foreign set changed group")
	}
	if _, e = runRecallWithLoss(job, nil, nil, nil, map[string][]int{bm.Set: {0, 1}}, nil, mediaGeometries["none"], false); e == nil || before != digestDir(job) {
		t.Fatal("invalid loss must preflight all children")
	}
	for i, x := range []string{gm.Media[2], bm.Media[2], im.Media[2]} {
		st, e := runRecall(job, nil, nil, nil, []string{x}, mediaGeometries["none"], false)
		must(e)
		expected := "waiting"
		if i == 2 {
			expected = "complete"
		}
		if st.Status != expected || len(st.Sets) != 3 || st.Group != p.Sum {
			t.Fatal("actual delayed parent status", i, st)
		}
		t.Logf("arrival=%d status=%s need=%d staged=%d rebuilt=%d", i, st.Status, st.Needed, st.Staged, st.Rebuilt)
	}
	st, e := runRecall(job, nil, nil, nil, nil, mediaGeometries["none"], false)
	must(e)
	if st.Status != "complete" || st.Group != p.Sum {
		t.Fatal("offline resume", st)
	}
	// Proof is not a marker: remove an actual needed reconstructed column in
	// disposable scratch, leave its durable marker. The native group must
	// invalidate that marker and recover exact bytes from the staged helpers.
	var baseChild recallGroupChild
	for _, c := range children {
		if c.entry.Set == bm.Set {
			baseChild = c
		}
	}
	if len(baseChild.job.Need) == 0 || len(baseChild.job.Need[0]) == 0 {
		t.Fatal("actual lost base column")
	}
	must(os.Remove(recallPath(baseChild.dir, "col", 0)))
	fixed, e := runRecall(job, nil, nil, nil, nil, mediaGeometries["none"], false)
	must(e)
	if fixed.Status != "complete" || fixed.Rebuilt == 0 {
		t.Fatal("actual stale marker not repaired", fixed)
	}
	t.Logf("native parent revalidated and rebuilt missing staged column slices=%d", fixed.Rebuilt)
	// Static checksum table is bound by the group; changed local table must
	// be refused, not used as an alternate proof. Restore it for readback.
	sf := filepath.Join(baseChild.dir, "slices.bin")
	saved, e := os.ReadFile(sf)
	must(e)
	must(writeFileSync(sf, saved[:len(saved)-1]))
	if _, e = runRecall(job, nil, nil, nil, nil, mediaGeometries["none"], false); e == nil {
		t.Fatal("changed static slice table accepted")
	}
	must(writeFileSync(sf, saved))
	v, e := openBundles([]string{job}, false)
	must(e)
	rt, e := v.FileTreeRootAt(r2.Tree, r2.Gen)
	must(e)
	if rt.commit != r2.commit {
		t.Fatal("native target commitment")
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
		t.Fatal("exact staged-only group target")
	}
	must(rd.Check())
	must(rd.Close())
	must(closeBundles(v))
	recipient := filepath.Join(dir, "recipient-native-group")
	out, e = cli("normal", []string{"import", "-store", recipient, job})
	if e != nil {
		t.Fatal("native parent CLI import", e, string(out))
	}
	dest, e := OpenStoreShared(recipient)
	must(e)
	rt, e = dest.FileTreeRootAt(r2.Tree, r2.Gen)
	must(e)
	if rt.commit != r2.commit {
		t.Fatal("exact recipient")
	}
	gens, e := dest.rootGenerations(fileTreeKind, r2.Tree)
	must(e)
	if !slices.Equal(gens, []uint64{r2.Gen}) {
		t.Fatal("group import included unselected ancestor roots", gens)
	}
	vr, e := dest.Verify(true)
	must(e)
	if !vr.OK() {
		t.Fatal(vr.Issues)
	}
	must(dest.Close())
	// Single-set ordinary recall still creates its old job format and works.
	single := filepath.Join(dir, "ordinary")
	ordinary, e := runRecall(single, []archiveRoot{{Kind: "tree", ID: r0.Tree, Generation: r0.Gen}}, nil, []int{0}, []string{bm.Media[1], bm.Media[2]}, mediaGeometries["none"], false)
	must(e)
	if ordinary.Group != "" || len(ordinary.Sets) != 0 || ordinary.Status != "complete" || !isRecallJob(single) || isRecallGroup(single) {
		t.Fatal("ordinary single-set compatibility", ordinary)
	}
	t.Logf("native group=%s three sets exact roots=%v staged=%d; process cut/retry, wrong source/loss, offline damaged marker recovery, static proof, CLI import and ordinary compatibility passed", p.Sum, gens, st.Staged)
}
