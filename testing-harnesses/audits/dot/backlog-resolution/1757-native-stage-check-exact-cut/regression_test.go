package main

import (
	"bytes"
	"errors"
	"testing"
)

func TestBacklogNativeStageCheckExactCut1757(t *testing.T) {
	for _, removeSelected := range []bool{false, true} {
		label := "preserved"
		if removeSelected {
			label = "retired-selected-root"
		}
		t.Run(label, func(t *testing.T) {
			ok := func(e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
			}
			var s *Store
			var e error
			var id, bucket, staged string
			var gen uint64
			armed := false
			fired := false
			verifiedCut := false
			testHook = func(p string) {
				if !armed {
					return
				}
				switch p {
				case hookStageCheckCut:
					if fired {
						return
					}
					fired = true
					_, e = s.PutObject(bucket, "fixture/key", []byte("new staged body"), "", nil)
					ok(e)
					_, e = s.PutObject(bucket, "fixture/extra", []byte("extra"), "", nil)
					ok(e)
					w, e := s.VolumeOpenWriter(staged, gen)
					ok(e)
					_, e = w.WriteAt([]byte("new typed"), 0)
					ok(e)
					_, e = w.Commit()
					ok(e)
					ok(w.Close())
					if removeSelected {
						ok(s.VolumeDeleteGeneration(staged, gen))
					}
				case hookStageCheckSnapshot:
					v, e := s.SnapshotOpenView(stageCheckID(id))
					ok(e)
					defer v.Close()
					f, e := v.open(func() *snapshotEntryV1 {
						for i := range v.d.Entries {
							if v.d.Entries[i].Key == "fixture/key" {
								return &v.d.Entries[i]
							}
						}
						t.Fatal("missing staged row")
						return nil
					}())
					ok(e)
					b := make([]byte, f.Size)
					_, e = f.ReadAt(b, 0)
					ok(e)
					if !bytes.Equal(b, []byte("old staged")) {
						t.Fatal("checked wrong staged object", b)
					}
					for _, x := range v.d.Entries {
						if x.Key == "fixture/extra" {
							t.Fatal("post-cut added row in old check")
						}
					}
					verifiedCut = true
				}
			}
			s, e = OpenStore(t.TempDir())
			ok(e)
			defer func() { s.Close(); testHook = nil }()
			ok(s.CreateBucket("fixture"))
			_, e = s.PutObject("fixture", "key", []byte("original"), "", nil)
			ok(e)
			h, e := s.VolumeCreate(1<<20, VolumeGeometry{Block: 4096, Fanout: 64})
			ok(e)
			id = newStageID()
			r, e := s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "create", Stage: id, Scopes: []string{"s3://fixture/"}})
			ok(e)
			bucket = r.Bucket
			_, e = s.PutObject(bucket, "fixture/key", []byte("old staged"), "", nil)
			ok(e)
			r, e = s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "root", Stage: id, Root: &StageRoot{Kind: "volume", Target: h.Volume}})
			ok(e)
			staged = r.Roots[0].Staged
			w, e := s.VolumeOpenWriter(staged, 0)
			ok(e)
			_, e = w.WriteAt([]byte("old typed"), 0)
			ok(e)
			sh, e := w.Commit()
			ok(e)
			ok(w.Close())
			gen = sh.Gen
			first, e := s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "check", Stage: id})
			ok(e)
			if !first.Ready || first.Prepared == "" || first.Objects != 1 || first.Bytes != int64(len("old staged")) {
				t.Fatal(first)
			}
			armed = true
			cut, e := s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "check", Stage: id})
			ok(e)
			armed = false
			if !fired || !verifiedCut || cut.Objects != 1 || cut.Bytes != int64(len("old staged")) {
				t.Fatal("incoherent check", cut)
			}
			if removeSelected {
				if cut.Ready || cut.Prepared != "" || len(cut.Refused) == 0 {
					t.Fatal("removed selected root must refuse", cut)
				}
			} else if !cut.Ready || cut.Prepared != first.Prepared || cut.Verified != first.Verified {
				t.Fatal("exact old receipt", first, cut)
			}
			next, e := s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "check", Stage: id})
			ok(e)
			if !next.Ready || next.Prepared == first.Prepared || next.Objects != 2 || next.Bytes != int64(len("new staged body")+len("extra")) {
				t.Fatal("new receipt", next)
			}
			if _, e = s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "commit", Stage: id, Prepared: first.Prepared}); e == nil {
				t.Fatal("stale commit accepted")
			}
			_, body, e := s.GetObject("fixture", "key")
			ok(e)
			if string(body) != "original" {
				t.Fatal(body)
			}
			r, e = s.StageDo(t.Context(), StageRequest{Version: stageVersion, Op: "commit", Stage: id, Prepared: next.Prepared})
			ok(e)
			if r.State != stageCommitted || r.Commit.Prepared != next.Prepared {
				t.Fatal(r)
			}
			_, body, e = s.GetObject("fixture", "key")
			ok(e)
			if string(body) != "new staged body" {
				t.Fatal(body)
			}
			_, body, e = s.GetObject("fixture", "extra")
			ok(e)
			if string(body) != "extra" {
				t.Fatal(body)
			}
			vr, e := s.VolumeOpenReader(h.Volume, 0)
			ok(e)
			defer vr.Close()
			b := make([]byte, len("new typed"))
			_, e = vr.ReadAt(b, 0)
			ok(e)
			if string(b) != "new typed" {
				t.Fatal(b)
			}
			if _, e = s.readSnapshot(stageCheckID(id)); !errors.Is(e, errNoSuchSnapshot) {
				t.Fatal("temporary check snapshot remains", e)
			}
			v, e := s.Verify(true)
			ok(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
			t.Logf("stage1757 retired=%t old_verified=%d new_verified=%d preserved old object cut and stale-token refusal", removeSelected, first.Verified, next.Verified)
		})
	}
}
