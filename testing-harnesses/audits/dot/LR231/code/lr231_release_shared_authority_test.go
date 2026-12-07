package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand"
	"os"
	"testing"
)

func TestLR231SharedReleaseAuthority(t *testing.T) {
	root := os.Getenv("LR222_INPUT")
	if root == "" {
		t.Fatal("set LR222_INPUT")
	}
	for _, row := range []struct{ family, a, b, ha, hb string }{
		{"lua", "lua-5.4.8.tar.gz", "lua-5.4.9.tar.gz", "4f18ddae154e793e46eeab727c59ef1c0c0c2b744e7b94219710d76f530629ae", "2335b6c582a52654f94612bf10d2f4672805d05329aa6568b1d8cd9e5c6fb8e6"},
		{"nginx", "nginx-1.28.2.tar.gz", "nginx-1.28.3.tar.gz", "20e5e0f2c917acfb51120eec2fba9a4ba4e1e10fd28465067cc87a7d81a829a3", "2c96a946bfb0882a21744ed429770a2123ae1828c7c48665092993ddee91a918"},
	} {
		base, target := lr222Read(t, root, row.a, row.ha), lr222Read(t, root, row.b, row.hb)
		baseSHA, targetSHA := sha256.Sum256(base), sha256.Sum256(target)
		for _, cell := range []struct {
			fixed int
			pin   bool
		}{{0, false}, {0, true}, {32 << 10, false}, {32 << 10, true}, {8 << 10, false}, {8 << 10, true}} {
			t.Run(fmt.Sprintf("%s/%d/pin_%t", row.family, cell.fixed, cell.pin), func(t *testing.T) {
				l := newAuthLab(t)
				l.s.writeBinaryManifests = true
				l.put("base", base)
				l.put("target", target)
				orig := l.man("base")
				old := gf1NativeParts(t, base, orig)
				submitted, _, _ := fb13Allocation(t, l.dir)
				mustOK(t, l.s.ensureFeature(agFeature))
				b := l.s.newCASBatch()
				defer b.Abort()
				emit := func(p []byte) [32]byte { id, e := b.Add(p); mustOK(t, e); return id }
				var parts []repMember
				var pieces []authPiece
				if cell.fixed == 0 {
					for _, p := range old {
						parts = append(parts, p.member)
						pieces = append(pieces, authPiece{p.member.SHA, p.member.Size})
					}
				} else {
					for at := 0; at < len(base); {
						n := min(cell.fixed, len(base)-at)
						id := emit(base[at : at+n])
						at += n
						parts = append(parts, repMember{Role: repStored, SHA: id, Size: int64(n)})
						pieces = append(pieces, authPiece{id, int64(n)})
					}
				}
				r, m, stats, e := compileDeflateTranslation(t.Context(), base, target, "relative", parts, emit)
				mustOK(t, e)
				if stats.PlannedBlocks == 0 {
					t.Fatal("raw fallback invalidates test")
				}
				rep := repObject{Kind: repKindDeflateTranslate, Recipe: r, Members: m, Size: int64(len(target))}
				wire, e := rep.marshal()
				mustOK(t, e)
				id := emit(wire)
				mustOK(t, b.Flush())
				publish := func(rec *authRecord) { _, _, e := l.s.authProve(rec, 8); mustOK(t, e); mustOK(t, l.s.authPublish(rec)) }
				if cell.pin {
					publish(&authRecord{SHA: baseSHA, Size: int64(len(base)), Gen: 1, Form: authFormPin, Pieces: pieces})
				}
				publish(&authRecord{SHA: targetSHA, Size: int64(len(target)), Gen: 1, Form: authFormRep, Root: &repRoot{Rep: id, ObjSHA: targetSHA, ObjSize: int64(len(target)), ManifestUUID: l.man("target").ManifestUUID}})
				_, e = l.s.finishAuthorityArchivePlacement(t.Context(), 0, true, 0)
				mustOK(t, e)
				l.close()
				l.open()
				l.exact("shared base and translated target")
				l.verifyOK("shared rep depth")
				rr, e := l.s.reachabilityScan(false, nil)
				mustOK(t, e)
				if !rr.OK() {
					t.Fatal("not safe after placement")
				}
				live := rr.liveSet()
				oldLive, oldPresent := 0, 0
				for _, p := range old {
					if n, e := l.s.casStat(p.member.SHA); e == nil && n == p.member.Size {
						oldPresent++
					}
					if live.has(p.member.SHA) {
						oldLive++
					}
				}
				for _, p := range pieces {
					if !live.has(p.SHA) {
						t.Fatal("missing authenticated basis piece")
					}
				}
				if cell.pin && cell.fixed > 0 && oldLive == len(old) {
					t.Fatal("simulation's shared layout was not adopted")
				}
				rgen := rand.New(rand.NewSource(231))
				for _, pair := range []struct {
					k    string
					data []byte
				}{{"base", base}, {"target", target}} {
					for range 32 {
						at := rgen.Intn(len(pair.data) - 4096)
						if out := l.read(pair.k, byteRange{int64(at), int64(at + 4095)}); !bytes.Equal(out, pair.data[at:at+4096]) {
							t.Fatal("exact range", pair.k, at)
						}
					}
				}
				if oldPresent != oldLive {
					t.Fatal("old basis liveness and physical CAS differ", oldPresent, oldLive)
				}
				total, pack, manifest := fb13Allocation(t, l.dir)
				df0Log(t, "LR231", map[string]any{"family": row.family, "fixed_B": cell.fixed, "pin": cell.pin, "old_live": oldLive, "old_present": oldPresent, "old_total": len(old), "program_bytes": len(wire), "source_pieces": len(pieces), "before_alloc": submitted, "total_alloc": total, "pack_alloc": pack, "manifest_alloc": manifest})
			})
		}
	}
}
