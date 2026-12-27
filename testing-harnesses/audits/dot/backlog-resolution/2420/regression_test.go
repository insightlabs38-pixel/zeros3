package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogNativeDomainTypedCoverage2420(t *testing.T) {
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
	root := filepath.Join(dir, "source")
	s, e := OpenStore(root)
	must(e)
	defer func() { s.Close() }()
	must(s.CreateBucket("ordinary"))
	_, e = s.PutObject("ordinary", "kept", raw[:65536], "application/octet-stream", nil)
	must(e)
	tr, e := s.FileTreeCreate()
	must(e)
	vr, e := s.VolumeCreate(4<<20, VolumeGeometry{Block: 4096, Fanout: 64})
	must(e)
	writeTree := func(old *FileTreeRoot, body []byte) *FileTreeRoot {
		w, e := s.FileTreeOpen(old.Tree, old.Gen)
		must(e)
		f, e := w.OpenFile("/source", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0644)
		must(e)
		n, e := f.WriteAt(body, 0)
		must(e)
		if n != len(body) {
			t.Fatal("tree body")
		}
		must(f.Close())
		r, e := w.Commit()
		must(e)
		must(w.Close())
		return r
	}
	writeVol := func(old *VolumeRoot, body []byte) *VolumeRoot {
		w, e := s.VolumeOpenWriter(old.Volume, old.Gen)
		must(e)
		n, e := w.WriteAt(body, 8192)
		must(e)
		if n != len(body) {
			t.Fatal("volume body")
		}
		r, e := w.Commit()
		must(e)
		must(w.Close())
		return r
	}
	tr = writeTree(tr, raw[1<<20:(1<<20)+65536])
	vr = writeVol(vr, raw[2<<20:(2<<20)+65536])
	must(s.Close())
	var domains []string
	for i := range 3 {
		p := filepath.Join(dir, fmt.Sprint("domain", i))
		must(os.Mkdir(p, 0700))
		domains = append(domains, p)
	}
	must(protectInit(root, protInitOptions{K: 2, M: 1, Domains: domains, SharedDevice: true}))
	s, e = OpenStore(root)
	must(e)
	mark := func() (*liveSet, error) {
		r, e := s.reachabilityScan(false, nil)
		if e != nil {
			return nil, e
		}
		if !r.OK() {
			return nil, fmt.Errorf("native closure incomplete")
		}
		return r.liveSet(), nil
	}
	sync := func() {
		r, e := s.protectSync(context.Background(), 0, mark, nil)
		must(e)
		if r.Meta == nil || !r.Meta.Published || r.Uncovered != 0 {
			t.Fatal("native generation", r)
		}
	}
	sync()
	_, oldSeq := s.journalEnd()
	nowTree := writeTree(tr, raw[3<<20:(3<<20)+65536])
	nowVol := writeVol(vr, raw[4<<20:(4<<20)+65536])
	_, newSeq := s.journalEnd()
	if oldSeq != newSeq {
		t.Logf("typed updates do advance sequence: old=%d new=%d", oldSeq, newSeq)
	}
	check := func(stage string, ds []string, newRoots bool) {
		p, e := s.recoveryState()
		must(e)
		must(p.recoveryDomains(ds))
		p.finish()
		old, e := s.recoveryState()
		must(e)
		must(old.stockRecoveryDomains2420(ds))
		old.finish()
		oldCovered := map[string]bool{}
		for _, r := range old.Roots {
			oldCovered[r.name()] = len(r.Covered) > 0
		}
		pl, set, e := protRestorePlaces(ds, "")
		must(e)
		source, e := openMendSource(pl)
		must(e)
		wantSeq := oldSeq
		if newRoots {
			wantSeq = newSeq
		}
		if source.g.JournalSeq != wantSeq {
			t.Fatal("actual source sequence mismatch", source.g.JournalSeq, oldSeq)
		}
		var typed, verified, covered, unbacked, stockTyped int
		for _, r := range p.Roots {
			if r.Kind != "tree" && r.Kind != "volume" {
				continue
			}
			typed++
			if oldCovered[r.name()] {
				stockTyped++
			}
			k := volumeKind
			if r.Kind == "tree" {
				k = fileTreeKind
			}
			path := filepath.ToSlash(filepath.Join(k.dir, r.ID, fmt.Sprintf("%016x", r.Generation)+k.ext))
			en := source.at(path)
			exact := false
			if en != nil {
				b, e := source.bytes(en)
				must(e)
				x, e := parseBundleRoot(k, b)
				must(e)
				exact = x.id == r.ID && x.gen == r.Generation && hex.EncodeToString(x.commit[:]) == r.Commitment
			}
			if exact {
				verified++
			}
			if len(r.Covered) > 0 {
				covered++
				if !exact {
					unbacked++
				}
			}
			isNew := r.Kind == "tree" && r.Generation == nowTree.Gen || r.Kind == "volume" && r.Generation == nowVol.Gen
			if exact != (!isNew || newRoots) {
				t.Fatal("captured typed commitment", r, stage, exact)
			}
		}
		source.r.close()
		pl.close()
		dest := filepath.Join(dir, "restore-"+stage)
		_, v, e := protectRestore(context.Background(), ds, set, dest)
		must(e)
		if !v.OK() {
			t.Fatal(v.Issues)
		}
		restored, e := OpenStore(dest)
		must(e)
		defer restored.Close()
		rp, e := restored.recoveryState()
		must(e)
		var actual int
		for _, r := range p.Roots {
			if r.Kind != "tree" && r.Kind != "volume" {
				continue
			}
			for _, rr := range rp.Roots {
				if r.name() == rr.name() && r.Commitment == rr.Commitment {
					actual++
				}
			}
		}
		if actual != verified {
			t.Fatal("metadata proof vs actual restore", actual, verified)
		}
		if unbacked != 0 || covered != verified {
			t.Fatal("exact typed coverage", covered, verified, unbacked)
		}
		if !newRoots && stage != "behind" && oldSeq == newSeq && stockTyped != verified+2 {
			t.Fatal("stock same-sequence boundary", stockTyped, verified)
		}
		if stage == "behind" && stockTyped != 0 {
			t.Fatal("stock behind coverage", stockTyped)
		}
		if newRoots && (unbacked != 0 || covered != typed) {
			t.Fatal("fresh actual coverage", covered, typed)
		}
		t.Logf("stage=%s domains=%d source_sequence=%d plan_sequence=%d typed=%d stock_typed_covered=%d recorded_covered=%d verified_typed_records=%d independently_restored=%d unsupported_coverage=%d", stage, len(ds), source.g.JournalSeq, p.JournalSeq, typed, stockTyped, covered, verified, actual, unbacked)
	}
	check("old", domains, false)
	check("old-one-lost", domains[:2], false)
	_, e = s.PutObject("ordinary", "later", raw[250000:255000], "application/octet-stream", nil)
	must(e)
	_, newSeq = s.journalEnd()
	if newSeq <= oldSeq {
		t.Fatal("actual namespace advance")
	}
	check("behind", domains, false)
	sync()
	check("fresh", domains, true)
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
