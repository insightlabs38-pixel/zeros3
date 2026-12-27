package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogExactArchiveRootCoverage2404(t *testing.T) {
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
	a, e := OpenStore(filepath.Join(dir, "a"))
	must(e)
	defer a.Close()
	b, e := OpenStore(filepath.Join(dir, "b"))
	must(e)
	defer b.Close()
	tr, e := a.FileTreeCreate()
	must(e)
	writeTree := func(s *Store, old *FileTreeRoot, body []byte) *FileTreeRoot {
		w, e := s.FileTreeOpen(old.Tree, old.Gen)
		must(e)
		f, e := w.OpenFile("/source", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0644)
		must(e)
		n, e := f.WriteAt(body, 0)
		must(e)
		if n != len(body) {
			t.Fatal("write")
		}
		must(f.Close())
		got, e := w.Commit()
		must(e)
		must(w.Close())
		return got
	}
	tr = writeTree(a, tr, raw[:65536])
	vr, e := a.VolumeCreate(4<<20, VolumeGeometry{Block: 4096, Fanout: 64})
	must(e)
	writeVolume := func(s *Store, old *VolumeRoot, body []byte) *VolumeRoot {
		w, e := s.VolumeOpenWriter(old.Volume, old.Gen)
		must(e)
		n, e := w.WriteAt(body, 8192)
		must(e)
		if n != len(body) {
			t.Fatal("write volume")
		}
		got, e := w.Commit()
		must(e)
		must(w.Close())
		return got
	}
	vr = writeVolume(a, vr, raw[65536:131072])
	var tb, vb bytes.Buffer
	_, e = a.FileTreeBundleExport(tr.Tree, tr.Gen, 0, &tb)
	must(e)
	_, e = b.FileTreeBundleImport(bytes.NewReader(tb.Bytes()), false)
	must(e)
	_, e = a.VolumeBundleExport(vr.Volume, vr.Gen, 0, &vb)
	must(e)
	_, e = b.VolumeBundleImport(bytes.NewReader(vb.Bytes()), false)
	must(e)
	bt, e := b.FileTreeRootAt(tr.Tree, tr.Gen)
	must(e)
	bv, e := b.VolumeRootAt(vr.Volume, vr.Gen)
	must(e)
	if bt.commit != tr.commit || bv.commit != vr.commit {
		t.Fatal("shared source roots")
	}
	ta := writeTree(a, tr, raw[2<<20:(2<<20)+65536])
	tb2 := writeTree(b, bt, raw[3<<20:(3<<20)+65536])
	va := writeVolume(a, vr, raw[4<<20:(4<<20)+65536])
	vb2 := writeVolume(b, bv, raw[5<<20:(5<<20)+65536])
	if ta.Gen != tb2.Gen || va.Gen != vb2.Gen || ta.Tree != tb2.Tree || va.Volume != vb2.Volume || ta.commit == tb2.commit || va.commit == vb2.commit {
		t.Fatal("actual independent edit identities")
	}
	must(a.CreateBucket("objects"))
	_, e = a.PutObject("objects", "same", raw[:1024], "application/octet-stream", nil)
	must(e)
	snap := newUUIDv7()
	_, e = a.createSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: snap, CreatedAt: time.Now().UTC(), SourceBucket: "objects"}, a.publishSnapshotData)
	must(e)
	// Export two ordinary authentic archives. Different roots are never combined in an input set.
	export := func(s *Store, path string, roots []archiveRoot) {
		f, e := os.Create(path)
		must(e)
		_, e = writeArchive(s, nil, roots, f, archiveOptions{codec: archRaw, workers: 2})
		must(e)
		must(f.Close())
	}
	base := []archiveRoot{{Kind: "tree", ID: tr.Tree, Generation: tr.Gen}, {Kind: "volume", ID: vr.Volume, Generation: vr.Gen}}
	goodRoots := append(append([]archiveRoot{}, base...), archiveRoot{Kind: "tree", ID: ta.Tree, Generation: ta.Gen}, archiveRoot{Kind: "volume", ID: va.Volume, Generation: va.Gen}, archiveRoot{Kind: "snapshot", ID: snap})
	otherRoots := append(append([]archiveRoot{}, base...), archiveRoot{Kind: "tree", ID: tb2.Tree, Generation: tb2.Gen}, archiveRoot{Kind: "volume", ID: vb2.Volume, Generation: vb2.Gen})
	good, other := filepath.Join(dir, "same.tar"), filepath.Join(dir, "independent.tar")
	export(a, good, goodRoots)
	export(b, other, otherRoots)
	checkArchive := func(path string, wantT, wantV [32]byte) {
		v, e := openBundles([]string{path}, false)
		must(e)
		defer closeBundles(v)
		rt, e := v.FileTreeRootAt(ta.Tree, ta.Gen)
		must(e)
		rv, e := v.VolumeRootAt(va.Volume, va.Gen)
		must(e)
		if rt.commit != wantT || rv.commit != wantV {
			t.Fatal("actual archived root")
		}
	}
	checkArchive(good, ta.commit, va.commit)
	checkArchive(other, tb2.commit, vb2.commit)
	type seen struct{ old, new bool }
	native := func(path string, wrong bool) {
		p, e := a.recoveryState()
		must(e)
		q, e := a.recoveryState()
		must(e)
		must(p.recoveryArchives([]string{path}))
		must(q.stockRecoveryArchives2404([]string{path}))
		p.finish()
		q.finish()
		if len(p.Sources) != 1 || len(q.Sources) != 1 || p.Sources[0].ID != q.Sources[0].ID {
			t.Fatal("source lookup")
		}
		found := map[string]seen{}
		for _, r := range p.Roots {
			for _, r0 := range q.Roots {
				if r.name() != r0.name() {
					continue
				}
				old, new := len(r0.Covered) > 0, len(r.Covered) > 0
				found[r.name()] = seen{old, new}
			}
		}
		for _, x := range base {
			key := fmt.Sprintf("%s:%s@%d", x.Kind, x.ID, x.Generation)
			if found[key] != (seen{true, true}) {
				t.Fatal("shared base", key, found[key])
			}
		}
		for _, key := range []string{fmt.Sprintf("tree:%s@%d", ta.Tree, ta.Gen), fmt.Sprintf("volume:%s@%d", va.Volume, va.Gen)} {
			if found[key] != (seen{true, !wrong}) {
				t.Fatal("typed exact coverage", wrong, key, found[key])
			}
		}
		if found["snapshot:"+snap] != (seen{!wrong, !wrong}) {
			t.Fatal("unchanged snapshot coverage")
		}
		if found["bucket:objects"] != (seen{}) {
			t.Fatal("uncovered ordinary bucket")
		}
		if wrong && len(p.Uncovered) != len(q.Uncovered)+2 {
			t.Fatal("two additional accurately uncovered roots", p.Uncovered, q.Uncovered)
		}
		t.Logf("independent=%v roots=%d stock_uncovered=%d actual_uncovered=%d source=%s exact_archive_tree=%s exact_target_tree=%s", wrong, len(p.Roots), len(q.Uncovered), len(p.Uncovered), p.Sources[0].ID, hex.EncodeToString(tb2.commit[:]), hex.EncodeToString(ta.commit[:]))
	}
	native(good, false)
	native(other, true)
	for _, s := range []*Store{a, b} {
		v, e := s.Verify(true)
		must(e)
		if !v.OK() {
			t.Fatal(v.Issues)
		}
	}
}
