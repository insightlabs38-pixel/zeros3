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

func TestLR226NewestBasisSurvivor(t *testing.T) {
	root := os.Getenv("LR222_INPUT")
	if root == "" {
		t.Fatal("set LR222_INPUT")
	}
	for _, row := range []struct{ name, a, b, ha, hb string }{
		{"lua", "lua-5.4.8.tar.gz", "lua-5.4.9.tar.gz", "4f18ddae154e793e46eeab727c59ef1c0c0c2b744e7b94219710d76f530629ae", "2335b6c582a52654f94612bf10d2f4672805d05329aa6568b1d8cd9e5c6fb8e6"},
		{"nginx", "nginx-1.28.2.tar.gz", "nginx-1.28.3.tar.gz", "20e5e0f2c917acfb51120eec2fba9a4ba4e1e10fd28465067cc87a7d81a829a3", "2c96a946bfb0882a21744ed429770a2123ae1828c7c48665092993ddee91a918"},
	} {
		base := lr222Read(t, root, row.a, row.ha)
		target := lr222Read(t, root, row.b, row.hb)
		for _, compile := range []bool{true} {
			t.Run(fmt.Sprintf("%s/compiled%t", row.name, compile), func(t *testing.T) {
				ctx, stop := context.WithTimeout(t.Context(), 90*time.Second)
				defer stop()
				l := newAuthLab(t)
				l.s.writeBinaryManifests = true
				oldKey, newKey := "versions/"+row.a, "versions/"+row.b
				// Import the modern release first: only ingestion order changes.
				l.put(newKey, target)
				l.put(oldKey, base)
				if e := l.s.ensureFeature(agFeature); e != nil {
					t.Fatal(e)
				}
				man := l.man(oldKey)
				p := OptimizePolicy{
					AuthPolicy: AuthPolicy{Apply: true, Order: "oldest", AllowDelta: true, AllowRep: true, CodecReplay: true, MaxDepth: 3, HardCodecs: true},
					Profile:    "archive", Canonical: true, Splice: true, Executables: true, SparseFiles: true, FastReencode: true, CompiledTransforms: compile,
				}
				measure := func(stage string, rep OptimizeReport) {
					t.Helper()
					if _, e := l.s.finishAuthorityArchivePlacement(ctx, 0, p.PackSmall, p.MigrationWeight); e != nil {
						t.Fatal(e)
					}
					l.close()
					l.open()
					l.exact(stage)
					l.verifyOK(stage)
					raw, pack, manifest := fb13Allocation(t, l.dir)
					var keptSource int
					var keptBytes int64
					for _, c := range man.Chunks {
						h, e := decodeHexSHA256(c.SHA256)
						if e != nil {
							t.Fatal(e)
						}
						if n, e := l.s.casStat(h); e == nil && n == c.Length {
							keptSource++
							keptBytes += n
						}
					}
					tag := "cdc"
					r, e := l.s.authLoad(sha256.Sum256(target))
					if e != nil && !errors.Is(e, os.ErrNotExist) {
						t.Fatal(e)
					}
					if r != nil {
						tag = authFormName(r.Form)
						if r.Root != nil {
							k, _, e := l.s.repTopCodec(r.Root)
							if e != nil {
								t.Fatal(e)
							}
							tag = fmt.Sprintf("%s-%d", tag, k)
						}
					}
					df0Log(t, "LR226", map[string]any{"family": row.name, "compiled": compile, "stage": stage, "native_alloc": raw, "pack_alloc": pack,
						"manifest_alloc": manifest, "basis_chunks": len(man.Chunks), "basis_kept_chunks": keptSource, "basis_kept_B": keptBytes,
						"target_kind": tag, "changes": rep.Changes, "survivor_model_B": rep.Planned.SurvivorBytes})
				}
				r, e := l.s.AuthorityOptimize(ctx, p)
				if e != nil || r.Failed != 0 {
					t.Fatal(e, r.Changes)
				}
				measure("pair", r)
				if e := l.s.DeleteObject("b", oldKey); e != nil {
					t.Fatal(e)
				}
				delete(l.want, oldKey)
				l.offline(func() {
					_, e := pruneHistoryStore(l.dir, historyPruneOptions{Bucket: "b", KeepLast: pruneKeep(0)}, true)
					if e != nil {
						t.Fatal(e)
					}
				})
				measure("pruned-kept-selection", OptimizeReport{})
				p.SurvivorWeight = 1
				r, e = l.s.AuthorityOptimize(ctx, p)
				if e != nil || r.Failed != 0 {
					t.Fatal(e, r.Changes)
				}
				measure("pruned-reoptimized", r)
			})
		}
	}
}
