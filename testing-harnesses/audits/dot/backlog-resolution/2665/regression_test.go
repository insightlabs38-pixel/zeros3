package main

import (
	"bytes"
	"fmt"
	"os"
	"testing"
	"time"
)

func TestBacklogNativeCRCSealMixed2665(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	dir := t.TempDir()
	s, e := OpenStore(dir)
	must(e)
	must(s.CreateBucket("fixture"))
	must(s.KeepVersions("fixture"))
	tree, e := s.FileTreeCreate()
	must(e)
	vol, e := s.VolumeCreate(1<<20, VolumeGeometry{Block: 4096, Fanout: 64})
	must(e)
	for i := 0; i < 128; i++ {
		var changes []TransactionChange
		for j := 0; j < 8; j++ {
			a := ((i*8 + j) * 131) % 1000000
			changes = append(changes, TransactionChange{Put: fmt.Sprintf("s3://fixture/obj-%04d", i%64*8+j), Base64: bytes.Clone(raw[a : a+4096])})
		}
		if i%8 == 0 {
			tr, e := s.FileTreeRootAt(tree.Tree, 0)
			must(e)
			vr, e := s.VolumeRootAt(vol.Volume, 0)
			must(e)
			req := TransactionRequest{Version: 2, Do: changes, Roots: []TransactionRoot{{Tree: tree.Tree, Expect: tr.Gen, Commitment: fmt.Sprintf("%x", tr.Commitment()), Do: []FileTreeOp{{Op: "put", Path: "/state", Data: raw[i*4096 : i*4096+4096]}}}, {Volume: vol.Volume, Expect: vr.Gen, Commitment: fmt.Sprintf("%x", vr.commit), Write: []TransactionWrite{{Offset: 0, Ranges: []RootRange{{Data: raw[i*4096 : i*4096+4096]}}}}}}}
			_, e = s.Transact(t.Context(), req)
			must(e)
		} else {
			_, e = s.Transact(t.Context(), TransactionRequest{Version: 1, Do: changes})
			must(e)
		}
	}
	for i := 0; i < 512; i++ {
		a := i * 131
		_, e = s.PutObject("fixture", fmt.Sprintf("ordinary-%04d", i), raw[a:a+4096], "", nil)
		must(e)
		if i%3 == 0 {
			must(s.DeleteObject("fixture", fmt.Sprintf("ordinary-%04d", i)))
		}
	}
	_, e = s.createSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "fixture"}, s.publishSnapshotData)
	must(e)
	end, seq := s.journalEnd()
	logical := make([]byte, end)
	_, e = s.journal.log.ReadAt(logical, 0)
	must(e)
	tr, e := s.FileTreeRootAt(tree.Tree, 0)
	must(e)
	vr, e := s.VolumeRootAt(vol.Volume, 0)
	must(e)
	_, e = s.sealJournal(sealOptions{limit: end, limitSeq: int64(seq), min: 1, compactCRC: true})
	must(e)
	st := s.journal.log.st.Load()
	n := 0
	for _, ref := range st.segs {
		idx, e := ref.index(st.desc.Store)
		must(e)
		for _, entry := range idx {
			if entry.codec == sealCodecCRCFlate {
				n++
			}
		}
	}
	if n == 0 {
		t.Fatal("mixed history did not select actual compact codec")
	}
	must(s.Close())
	s, e = OpenStore(dir)
	must(e)
	defer s.Close()
	got := make([]byte, end)
	_, e = s.journal.log.ReadAt(got, 0)
	must(e)
	if !bytes.Equal(got, logical) {
		t.Fatal("exact mixed logical bytes")
	}
	at, e := s.FileTreeRootAt(tree.Tree, 0)
	must(e)
	av, e := s.VolumeRootAt(vol.Volume, 0)
	must(e)
	if at.Gen != tr.Gen || at.Commitment() != tr.Commitment() || av.Gen != vr.Gen || av.commit != vr.commit {
		t.Fatal("typed commitment changed")
	}
	for i := 64; i < 128; i++ {
		for j := 0; j < 8; j++ {
			a := ((i*8 + j) * 131) % 1000000
			_, v, e := s.GetObject("fixture", fmt.Sprintf("obj-%04d", i%64*8+j))
			must(e)
			if !bytes.Equal(v, raw[a:a+4096]) {
				t.Fatal("exact current", i, j)
			}
		}
	}
	verify, e := s.Verify(true)
	must(e)
	if !verify.OK() {
		t.Fatal(verify.Issues)
	}
	t.Logf("actual mixed native compact blocks=%d logical=%d seq=%d exact typed roots=%d/%d and current objects/deep", n, end, seq, at.Gen, av.Gen)
}

func TestBacklogNativeCRCFolded2665(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	root := t.TempDir()
	s, e := OpenStore(root)
	must(e)
	must(s.CreateBucket("fixture"))
	must(s.KeepVersions("fixture"))
	selected := 0
	for epoch := 0; epoch < 4; epoch++ {
		for i := 0; i < 256; i++ {
			at := (epoch*256 + i) * 131
			_, e := s.PutObject("fixture", fmt.Sprintf("item-%04d", i), raw[at:at+4096], "", nil)
			must(e)
		}
		keep := 0
		p, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "fixture", KeepLast: &keep})
		must(e)
		must(s.ApplyHistoryPrune(&p))
		end, seq := s.journalEnd()
		rep, e := s.sealJournal(sealOptions{limit: end, limitSeq: int64(seq), min: 1, compactCRC: true, fold: true})
		must(e)
		if rep.Fold != nil && rep.Fold.Error != "" {
			t.Fatal(rep.Fold.Error)
		}
		st := s.journal.log.st.Load()
		for _, ref := range st.segs {
			idx, e := ref.index(st.desc.Store)
			must(e)
			for _, entry := range idx {
				if entry.codec == sealCodecCRCFlate {
					if ref.meta.Run {
						t.Fatal("folded row encoded as frame CRC")
					}
					selected++
				}
			}
		}
	}
	st := s.journal.log.st.Load()
	runs := 0
	for _, ref := range st.segs {
		if ref.meta.Run {
			runs++
		}
	}
	if runs == 0 || selected == 0 {
		t.Fatal("actual fold/compact coexistence absent", runs, selected)
	}
	check := func(ss *Store) {
		t.Helper()
		for i := 0; i < 256; i++ {
			at := (3*256 + i) * 131
			_, v, e := ss.GetObject("fixture", fmt.Sprintf("item-%04d", i))
			must(e)
			if !bytes.Equal(v, raw[at:at+4096]) {
				t.Fatal("current", i)
			}
		}
		d, e := ss.Verify(true)
		must(e)
		if !d.OK() {
			t.Fatal(d.Issues)
		}
	}
	check(s)
	must(s.Close())
	s, e = OpenStore(root)
	must(e)
	check(s)
	must(s.Close())
	_, e = unsealJournalStore(root)
	must(e)
	s, e = OpenStore(root)
	must(e)
	defer s.Close()
	check(s)
	for _, f := range s.formatSnapshot().Features {
		if f == journalSealCRCFeature {
			t.Fatal("compact fence survives unseal")
		}
	}
	t.Logf("actual folded runs=%d compact blocks observed=%d exact current objects/deep before and after native unfold", runs, selected)
}
