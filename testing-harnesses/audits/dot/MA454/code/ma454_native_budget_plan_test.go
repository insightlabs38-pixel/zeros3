package main

import (
	"crypto/sha256"
	"os"
	"testing"
)

func TestMA454NativeBudgetPlan(t *testing.T) {
	root, zroot := os.Getenv("LR222_INPUT"), os.Getenv("LR236_INPUT")
	if root == "" || zroot == "" {
		t.Fatal("set LR222_INPUT and LR236_INPUT")
	}
	changed := os.Getenv("MA454_CANDIDATE") == "1"
	for _, r := range []struct{ family, root, a, b, ha, hb string }{
		{"lua", root, "lua-5.4.8.tar.gz", "lua-5.4.9.tar.gz", "4f18ddae154e793e46eeab727c59ef1c0c0c2b744e7b94219710d76f530629ae", "2335b6c582a52654f94612bf10d2f4672805d05329aa6568b1d8cd9e5c6fb8e6"},
		{"nginx", root, "nginx-1.28.2.tar.gz", "nginx-1.28.3.tar.gz", "20e5e0f2c917acfb51120eec2fba9a4ba4e1e10fd28465067cc87a7d81a829a3", "2c96a946bfb0882a21744ed429770a2123ae1828c7c48665092993ddee91a918"},
		{"zlib", zroot, "zlib-1.3.2.tar.gz", "zlib-1.4.tar.gz", "bb329a0a2cd0274d05519d61c667c062e06990d72e125ee2dfa8de64f0119d16", "02dd159783677a749c04adbdd02b55b8a2bcc7e054f51b76b549199a916ad584"},
	} {
		t.Run(r.family, func(t *testing.T) {
			a, v := lr222Read(t, r.root, r.a, r.ha), lr222Read(t, r.root, r.b, r.hb)
			l := newAuthLab(t)
			l.s.writeBinaryManifests = true
			l.put("base", a)
			l.put("target", v)
			x := lr232Compile(t, a, v, lr232Fixed(len(a), 32<<10))
			bch := l.s.newCASBatch()
			defer bch.Abort()
			add := func(p []byte) [32]byte { id, e := bch.Add(p); mustOK(t, e); return id }
			var pin []authPiece
			for i, m := range x.members {
				p, e := x.get(m.SHA)
				mustOK(t, e)
				if add(p) != m.SHA {
					t.Fatal("compiled member identity")
				}
				if i < x.count {
					pin = append(pin, authPiece{m.SHA, m.Size})
				}
			}
			id := add(x.wire)
			mustOK(t, bch.Flush())
			mustOK(t, l.s.ensureFeature(agFeature))
			aSHA, vSHA := sha256.Sum256(a), sha256.Sum256(v)
			publish := func(rec *authRecord) { _, _, e := l.s.authProve(rec, 8); mustOK(t, e); mustOK(t, l.s.authPublish(rec)) }
			publish(&authRecord{SHA: aSHA, Size: int64(len(a)), Gen: 1, Form: authFormPin, Pieces: pin})
			publish(&authRecord{SHA: vSHA, Size: int64(len(v)), Gen: 1, Form: authFormRep, Root: &repRoot{Rep: id, ObjSHA: vSHA, ObjSize: int64(len(v)), ManifestUUID: l.man("target").ManifestUUID}})
			_, e := l.s.finishAuthorityArchivePlacement(t.Context(), 0, true, 0)
			mustOK(t, e)
			l.close()
			l.open()
			l.exact("read budget basis")
			l.verifyOK("read budget basis")
			p := OptimizePolicy{AuthPolicy: AuthPolicy{Order: "oldest", AllowDelta: true, AllowRep: true, CodecReplay: true, MaxDepth: 3}, Profile: "archive", ReadBudget: 2.5, noPlanCache: true, PackSmall: true}
			var dry, applied OptimizeReport
			dry, e = l.s.AuthorityOptimize(t.Context(), p)
			mustOK(t, e)
			if dry.Failed != 0 || dry.Applied != 0 {
				t.Fatal("dry run mutated authority", dry.Changes)
			}
			vrec, e := l.s.authLoad(vSHA)
			mustOK(t, e)
			if vrec == nil || vrec.Root == nil || vrec.Root.Rep != id {
				t.Fatal("dry plan changed authority")
			}
			// Apply in a disposable store only; verify every final byte and
			// account the actual outcome rather than assuming the solver flips.
			p.Apply = true
			applied, e = l.s.AuthorityOptimize(t.Context(), p)
			mustOK(t, e)
			if applied.Failed != 0 {
				t.Fatal(applied.Changes)
			}
			_, e = l.s.finishAuthorityArchivePlacement(t.Context(), 0, true, 0)
			mustOK(t, e)
			l.close()
			l.open()
			l.exact("hard read budget plan applied")
			l.verifyOK("hard read budget plan applied")
			total, pack, _ := fb13Allocation(t, l.dir)
			vrec, e = l.s.authLoad(vSHA)
			mustOK(t, e)
			kind := "cdc"
			if vrec != nil {
				kind = authFormName(vrec.Form)
			}
			df0Log(t, "MA454_PLAN", map[string]any{"family": r.family, "candidate": changed, "dry_changes": dry.Changes, "actual_changes": applied.Changes, "target_kind": kind, "alloc_B": total, "pack_B": pack, "modeled_budget": p.ReadBudget})
		})
	}
}
