package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"
)

func TestMA445HeldNewestCompiledBasis(t *testing.T) {
	root := os.Getenv("LR222_INPUT")
	if root == "" {
		t.Fatal("set LR222_INPUT")
	}
	for _, row := range []struct{ name, a, b, ha, hb string }{
		{"lua", "lua-5.4.8.tar.gz", "lua-5.4.9.tar.gz", "4f18ddae154e793e46eeab727c59ef1c0c0c2b744e7b94219710d76f530629ae", "2335b6c582a52654f94612bf10d2f4672805d05329aa6568b1d8cd9e5c6fb8e6"},
		{"nginx", "nginx-1.28.2.tar.gz", "nginx-1.28.3.tar.gz", "20e5e0f2c917acfb51120eec2fba9a4ba4e1e10fd28465067cc87a7d81a829a3", "2c96a946bfb0882a21744ed429770a2123ae1828c7c48665092993ddee91a918"},
	} {
		t.Run(row.name, func(t *testing.T) {
			old := lr222Read(t, root, row.a, row.ha)
			newest := lr222Read(t, root, row.b, row.hb)
			ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
			defer cancel()
			l := newAuthLab(t)
			l.s.writeBinaryManifests = true
			const key = "history/releases.tar.gz"
			l.put(key, old)
			before := l.man(key)
			time.Sleep(2 * time.Millisecond)
			l.put(key, newest)
			if e := l.s.ensureFeature(agFeature); e != nil {
				t.Fatal(e)
			}
			oldID, newID := sha256.Sum256(old), sha256.Sum256(newest)
			p := OptimizePolicy{
				AuthPolicy: AuthPolicy{Order: "newest", AllowDelta: true, AllowRep: true, CodecReplay: true, MaxDepth: 3, HardCodecs: true},
				Profile:    "archive", Canonical: true, Splice: true, Executables: true, SparseFiles: true, FastReencode: true, CompiledTransforms: true,
				SurvivorWeight: 1,
			}
			inspect := func(p OptimizePolicy, want bool) {
				g, e := l.s.rgBuild(ctx, p.norm())
				if e != nil {
					t.Fatal(e)
				}
				if e = g.generate(ctx); e != nil {
					t.Fatal(e)
				}
				i, ok := g.idx[oldID]
				if !ok {
					t.Fatal("old version not in graph")
				}
				j, ok := g.idx[newID]
				if !ok || (p.Order == "newest" && !g.nodes[j].newest) {
					t.Fatal("newest not marked")
				}
				count := 0
				for _, o := range g.nodes[i].opts {
					if o.compiled != nil && o.compiled.basis == newID {
						count++
					}
				}
				if (count > 0) != want {
					t.Fatal("reverse option scope", p.Order, p.SurvivorWeight, count, want)
				}
				t.Logf("MA445 family=%s order=%s weight=%.1f reverse_opts=%d", row.name, p.Order, p.SurvivorWeight, count)
			}
			candidate := os.Getenv("MA445_CANDIDATE") == "1"
			inspect(p, candidate)
			z := p
			z.SurvivorWeight = 0
			inspect(z, false)
			z = p
			z.Order = "oldest"
			inspect(z, false)
			p.Apply = true
			p.PackSmall = true
			r, e := l.s.AuthorityOptimize(ctx, p)
			if e != nil || r.Failed != 0 {
				t.Fatal(e, r.Changes)
			}
			if _, e = l.s.finishAuthorityArchivePlacement(ctx, 0, p.PackSmall, p.MigrationWeight); e != nil {
				t.Fatal(e)
			}
			l.close()
			l.open()
			l.exact("newest basis")
			l.verifyOK("newest basis")
			got := repReadAll(t, l.s, before, byteRange{0, int64(len(old)) - 1})
			if !bytes.Equal(got, old) {
				t.Fatal("historical output differs")
			}
			readKind := func(id [32]byte) string {
				rec, e := l.s.authLoad(id)
				if errors.Is(e, os.ErrNotExist) || (e == nil && rec == nil) {
					return "cdc"
				}
				if e != nil {
					t.Fatal(e)
				}
				kind := authFormName(rec.Form)
				if rec.Root != nil {
					k, _, e := l.s.repTopCodec(rec.Root)
					if e != nil {
						t.Fatal(e)
					}
					kind = fmt.Sprintf("%s-%d", kind, k)
				}
				return kind
			}
			measure := func(stage string) {
				native, pack, _ := fb13Allocation(t, l.dir)
				retained := 0
				for _, c := range before.Chunks {
					h, e := decodeHexSHA256(c.SHA256)
					if e != nil {
						t.Fatal(e)
					}
					if n, e := l.s.casStat(h); e == nil && n == c.Length {
						retained++
					}
				}
				df0Log(t, "MA445", map[string]any{"family": row.name, "stage": stage, "candidate": candidate, "native_alloc": native, "pack_alloc": pack, "old_chunks": len(before.Chunks), "old_chunks_retained": retained, "new_kind": readKind(newID), "changes": r.Changes, "encodes": r.Encodes, "encode_s": r.EncodeSeconds, "written_B": r.Written, "plan_s": r.Seconds})
			}
			t.Log("old representation", readKind(oldID))
			measure("pair")
			l.offline(func() {
				p, e := pruneHistoryStore(l.dir, historyPruneOptions{Bucket: "b", KeepLast: pruneKeep(0)}, true)
				if e != nil || p.VersionsPruned != 1 {
					t.Fatal("prune", p, e)
				}
			})
			if _, e = l.s.finishAuthorityArchivePlacement(ctx, 0, true, p.MigrationWeight); e != nil {
				t.Fatal(e)
			}
			l.close()
			l.open()
			l.exact("after same-key history expiry")
			l.verifyOK("after same-key history expiry")
			measure("pruned")
		})
	}
}
