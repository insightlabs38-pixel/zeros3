package main

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"
)

func TestLR223NaturalReleaseOptimizer(t *testing.T) {
	root := os.Getenv("LR222_INPUT")
	if root == "" {
		t.Fatal("set LR222_INPUT from release checksums")
	}
	for _, row := range []struct{ name, a, b, ha, hb string }{
		{"lua", "lua-5.4.8.tar.gz", "lua-5.4.9.tar.gz", "4f18ddae154e793e46eeab727c59ef1c0c0c2b744e7b94219710d76f530629ae", "2335b6c582a52654f94612bf10d2f4672805d05329aa6568b1d8cd9e5c6fb8e6"},
		{"nginx", "nginx-1.28.2.tar.gz", "nginx-1.28.3.tar.gz", "20e5e0f2c917acfb51120eec2fba9a4ba4e1e10fd28465067cc87a7d81a829a3", "2c96a946bfb0882a21744ed429770a2123ae1828c7c48665092993ddee91a918"},
	} {
		base := lr222Read(t, root, row.a, row.ha)
		target := lr222Read(t, root, row.b, row.hb)
		for _, lane := range []struct {
			name        string
			compiled    bool
			read, whole float64
		}{
			{"archive-stock", false, 0, 0}, {"archive-compiled", true, 0, 0},
			{"reader-stock", false, 2, 3}, {"reader-compiled", true, 2, 3},
		} {
			t.Run(row.name+"/"+lane.name, func(t *testing.T) {
				l := newAuthLab(t)
				l.s.writeBinaryManifests = true
				l.put("versions/"+row.a, base)
				l.put("versions/"+row.b, target)
				if e := l.s.ensureFeature(agFeature); e != nil {
					t.Fatal(e)
				}
				p := OptimizePolicy{
					AuthPolicy: AuthPolicy{Apply: true, Order: "oldest", AllowDelta: true, AllowRep: true, CodecReplay: true, MaxDepth: 3, HardCodecs: true},
					Profile:    "archive", Canonical: true, Splice: true, Executables: true, SparseFiles: true, FastReencode: true,
					CompiledTransforms: lane.compiled, ReadWeight: lane.read, WholeWeight: lane.whole,
				}
				ctx, stop := context.WithTimeout(t.Context(), 75*time.Second)
				defer stop()
				rep, e := l.s.AuthorityOptimize(ctx, p)
				if e != nil || rep.Failed != 0 {
					t.Fatal(e, rep.Changes)
				}
				_, e = l.s.finishAuthorityArchivePlacement(ctx, 0, p.PackSmall, p.MigrationWeight)
				if e != nil {
					t.Fatal(e)
				}
				l.close()
				l.open()
				l.exact("after native optimizer and reopen")
				l.verifyOK("release authority proof")
				all, packs, manifest := fb13Allocation(t, l.dir)
				flavor := "cdc"
				stored, e := l.s.authLoad(sha256.Sum256(target))
				if e != nil && !errors.Is(e, os.ErrNotExist) {
					t.Fatal(e)
				}
				if stored != nil {
					flavor = authFormName(stored.Form)
					if stored.Root != nil {
						k, _, e := l.s.repTopCodec(stored.Root)
						if e != nil {
							t.Fatal(e)
						}
						flavor = fmt.Sprintf("%s-%d", flavor, k)
					}
				}
				fmtrow := map[string]any{"family": row.name, "lane": lane.name, "target_flavor": flavor, "native_alloc": all, "pack_alloc": packs, "manifest_alloc": manifest,
					"candidate_seconds": rep.CandidateSeconds, "encodes": rep.Encodes, "apply": rep.Applied, "planned": rep.Planned, "changes": rep.Changes}
				df0Log(t, "LR223", fmtrow)
			})
		}
	}
}
