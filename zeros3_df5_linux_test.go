//go:build linux

package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"testing"
)

func TestDF5IncumbentCompiledRepair(t *testing.T) {
	basis := genRandomBytes(62, 480<<10)
	patch := slices.Clone(basis)
	for i := range 19 {
		patch[745+i*17011] ^= byte(18 + i)
	}
	raw := gf2TarFixture(t, false)
	for _, fixture := range []struct {
		name         string
		kind         repKind
		base, target []byte
	}{
		{"bit-patch", repKindBitPatch, basis, patch},
		{"translate", repKindDeflateTranslate, gf2GzipFixture(t, raw, 1, 65<<10, "basis.tar"), gf2GzipFixture(t, raw, 9, 83<<10, "changed.tar")},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			source, same, victims := gf8PrepareSnapshotRepair(t, fixture.base, fixture.target, fixture.kind)
			id := sha256.Sum256(fixture.target)
			direct := newAuthLab(t)
			direct.put("target", fixture.target)
			_, plain := fb16TestServer(t, direct, "df5-direct", true, false)
			plain.Key = "target"
			source.close()
			for _, peer := range []struct {
				name   string
				config syncClientConfig
			}{{"identical-closure", same}, {"exact-cdc", plain}} {
				for component, victim := range victims {
					t.Run(fmt.Sprintf("%s/component-%d", peer.name, component), func(t *testing.T) {
						l := &authLab{t: t, dir: t.TempDir()}
						mustOK(t, os.CopyFS(l.dir, os.DirFS(source.dir)))
						l.open()
						defer l.close()
						if component == 0 {
							removeChunkAnyLayout(t, l.s, victim)
						} else {
							corruptChunkAnyLayout(t, l.s, victim)
						}
						l.offline(func() {})
						before, err := l.s.Verify(true)
						mustOK(t, err)
						if before.OK() {
							t.Fatal("expected physical damage")
						}
						stats, err := l.s.repairFromPeer(repairConfig{Peer: peer.config, Out: io.Discard, Workers: 1})
						mustOK(t, err)
						l.offline(func() {})
						post, err := l.s.Verify(true)
						mustOK(t, err)
						if post.OK() != stats.PostRepairOK {
							t.Fatal("reported repair state changed on reopen")
						}
						if post.OK() {
							got := gf2SignedReader(t, l)("target", 0, 0)
							if sha256.Sum256(got) != id {
								t.Fatal("repair reported success but returned different content")
							}
						}
						_, exactErr := l.s.casRead(victim)
						rec, err := l.s.authLoad(id)
						mustOK(t, err)
						df0Log(t, "DF5INCUMBENT", map[string]any{"kind": fixture.name, "peer": peer.name, "component": component,
							"form": authFormName(rec.Form), "regenerated_component": exactErr == nil,
							"bad": stats.BadChunks, "objects_replaced": stats.ObjectsRepaired, "post_verify_ok": post.OK(),
							"failures": stats.Failures, "wire_payload_bytes": stats.PayloadFetched})
					})
				}
			}
		})
	}
}

func TestDF5DiscoveryMatchesBruteClosure(t *testing.T) {
	l := authMigratedLab(t)
	root := mustLoad(t, l.s, sha256.Sum256(l.want["k3"]))
	if len(root.Bases) == 0 {
		t.Fatal("fixture lacks a shared dependency")
	}
	base := mustLoad(t, l.s, root.Bases[0].SHA)
	basisComponents, err := l.s.authRecordChunks(base)
	mustOK(t, err)
	bad := map[string]bool{basisComponents[0].SHA256: true, hex.EncodeToString(root.Pieces[0].SHA[:]): true}
	// Check the bounded graph against independent per-root native closure enumeration.
	want := map[[32]byte]bool{}
	mustOK(t, l.s.eachLiveManifest(nil, func(lm liveMan) error {
		id, err := decodeHexSHA256(lm.man.ObjectSHA256)
		if err != nil {
			return err
		}
		closure, err := l.s.authClosureOrder(id, nil)
		if errors.Is(err, errAuthMissing) {
			return nil
		}
		if err != nil {
			return err
		}
		for _, r := range closure {
			deps, err := l.s.authRecordChunks(r)
			if err != nil {
				return err
			}
			for _, dep := range deps {
				if bad[dep.SHA256] {
					want[id] = true
				}
			}
		}
		return nil
	}))
	got, err := l.s.discoverAuthorityRepair(t.Context(), "b", bad, 1000)
	mustOK(t, err)
	ids := map[[32]byte]bool{}
	for i, c := range got.candidates {
		ids[c.identity] = true
		if i > 0 && got.candidates[i-1].depth > c.depth {
			t.Fatal("a dependent is queued before its lower-depth bases")
		}
	}
	if len(ids) < 2 || !maps.Equal(ids, want) {
		t.Fatalf("memoized discovery disagrees with independent closure enumeration: got %v want %v", ids, want)
	}
	if cut, err := l.s.discoverAuthorityRepair(t.Context(), "b", bad, 1); !errors.Is(err, errAuthorityRepairDiscoveryLimit) || len(cut.candidates) != 0 {
		t.Fatalf("bounded refusal returned unverified candidates: %+v %v", cut, err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if cut, err := l.s.discoverAuthorityRepair(ctx, "b", bad, 1000); !errors.Is(err, context.Canceled) || len(cut.candidates) != 0 {
		t.Fatalf("cancel did not stop discovery: %+v %v", cut, err)
	}
	if scope, err := l.s.discoverAuthorityRepair(t.Context(), "unrelated", bad, 1000); err != nil || scope.records != 0 || len(scope.candidates) != 0 {
		t.Fatalf("discovery crossed its local bucket scope: %+v %v", scope, err)
	}
	df0Log(t, "DF5DISCOVERY", map[string]any{"candidates": len(got.candidates), "roots": got.roots,
		"records": got.records, "edges": got.edges, "components": got.components})
}
