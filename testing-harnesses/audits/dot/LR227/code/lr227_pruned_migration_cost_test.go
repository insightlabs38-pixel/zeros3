package main

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"
)

func TestLR227PrunedMigrationTradeoff(t *testing.T) {
	root := os.Getenv("LR222_INPUT")
	if root == "" {
		t.Fatal("set LR222_INPUT")
	}
	for _, row := range []struct{ name, a, b, ha, hb string }{
		{"lua", "lua-5.4.8.tar.gz", "lua-5.4.9.tar.gz", "4f18ddae154e793e46eeab727c59ef1c0c0c2b744e7b94219710d76f530629ae", "2335b6c582a52654f94612bf10d2f4672805d05329aa6568b1d8cd9e5c6fb8e6"},
		{"nginx", "nginx-1.28.2.tar.gz", "nginx-1.28.3.tar.gz", "20e5e0f2c917acfb51120eec2fba9a4ba4e1e10fd28465067cc87a7d81a829a3", "2c96a946bfb0882a21744ed429770a2123ae1828c7c48665092993ddee91a918"},
	} {
		t.Run(row.name, func(t *testing.T) {
			base := lr222Read(t, root, row.a, row.ha)
			target := lr222Read(t, root, row.b, row.hb)
			oldKey, newKey := "versions/"+row.a, "versions/"+row.b
			ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
			defer cancel()
			l := newAuthLab(t)
			l.s.writeBinaryManifests = true
			l.put(oldKey, base)
			l.put(newKey, target)
			if e := l.s.ensureFeature(agFeature); e != nil {
				t.Fatal(e)
			}
			setup := OptimizePolicy{
				AuthPolicy: AuthPolicy{Apply: true, Order: "oldest", AllowDelta: true, AllowRep: true, CodecReplay: true, MaxDepth: 3, HardCodecs: true},
				Profile:    "archive", Canonical: true, Splice: true, Executables: true, SparseFiles: true, FastReencode: true, CompiledTransforms: true,
			}
			finish := func() {
				if _, e := l.s.finishAuthorityArchivePlacement(ctx, 0, false, 0); e != nil {
					t.Fatal(e)
				}
				l.close()
				l.open()
			}
			r, e := l.s.AuthorityOptimize(ctx, setup)
			if e != nil || r.Failed != 0 {
				t.Fatal(e, r.Changes)
			}
			finish()
			if e := l.s.DeleteObject("b", oldKey); e != nil {
				t.Fatal(e)
			}
			delete(l.want, oldKey)
			l.offline(func() {
				if _, e := pruneHistoryStore(l.dir, historyPruneOptions{Bucket: "b", KeepLast: pruneKeep(0)}, true); e != nil {
					t.Fatal(e)
				}
			})
			finish()
			l.exact("pre-plan survivor")
			l.verifyOK("pre-plan survivor")
			before, beforePacks, _ := fb13Allocation(t, l.dir)
			scenario := []struct {
				name               string
				survivors, migrate float64
				physical           bool
			}{
				{"default", 0, .1, false}, {"retained1", 1, .1, false},
				{"retained2", 2, .1, false}, {"retained4", 4, .1, false},
				{"cheaprewrite", 1, .001, false}, {"physcost", 1, .1, true},
			}
			var best *OptimizePolicy
			for _, lane := range scenario {
				p := setup
				p.Apply = false
				p.SurvivorWeight = lane.survivors
				p.MigrationWeight = lane.migrate
				p.PriceCurrentStorage = lane.physical
				r, e := l.s.AuthorityOptimize(ctx, p)
				if e != nil || r.Failed != 0 {
					t.Fatal(e, r.Changes)
				}
				switched := false
				for _, c := range r.Changes {
					if c.Key == newKey && c.To == "cdc" {
						switched = true
					}
				}
				if switched && best == nil {
					v := p
					best = &v
				}
				df0Log(t, "LR227", map[string]any{
					"family": row.name, "lane": lane.name, "survivor_weight": lane.survivors, "migration_weight": lane.migrate, "physical_price": lane.physical,
					"cdc": r.CDCOnly, "keep": r.Current, "plan": r.Planned, "changes": r.Changes, "blocks": r.Blocked,
				})
			}
			if best == nil {
				t.Logf("LR227 %s no survivor lane chose CDC", row.name)
				return
			}
			best.Apply = true
			r, e = l.s.AuthorityOptimize(ctx, *best)
			if e != nil || r.Failed != 0 {
				t.Fatal(e, r.Changes)
			}
			finish()
			l.exact("after selected rewrite")
			l.verifyOK("after selected rewrite")
			after, packs, _ := fb13Allocation(t, l.dir)
			t.Logf("LR227 applied family=%s scenario=%s allocated=%d/%d packs=%d/%d changes=%v", row.name,
				fmt.Sprintf("retained%g/migrate%g/physical%t", best.SurvivorWeight, best.MigrationWeight, best.PriceCurrentStorage), before, after, beforePacks, packs, r.Changes)
		})
	}
}
