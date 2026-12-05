package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestMA52NativePeerRecovery(t *testing.T) {
	g1CDCSpecific(t, "cdcbaseline")
	root := os.Getenv("MA52_FIXTURES")
	if root == "" {
		t.Skip("MA52_FIXTURES missing")
	}
	raw, e := os.ReadFile(filepath.Join(root, "nginx.tar"))
	mustOK(t, e)
	data := raw[7351 : 7351+5_900_000]
	sha := sha256.Sum256(data)
	for _, group := range []bool{false, true} {
		t.Run(fmt.Sprint(group), func(t *testing.T) {
			if group {
				b9Grouped(t, 64<<10)
			} else {
				authLegacyLayout(t)
			}
			const key = "restore"
			l := newAuthLab(t)
			l.put(key, data)
			m := l.man(key)
			mustOK(t, l.s.authEnsurePin(&authObj{sha: sha, man: m}))
			r := mustLoad(t, l.s, sha)
			if len(r.Pieces) < 8 {
				t.Fatalf("need many native chunks, got %d", len(r.Pieces))
			}
			owner := r.Pieces[len(r.Pieces)/2].SHA
			good := map[string]bool{hex.EncodeToString(owner[:]): true}
			falseKey := map[string]bool{strings.ToUpper(hex.EncodeToString(owner[:])): true, "other": true}
			for _, shape := range []struct {
				kind string
				d    map[string]bool
				want int
			}{{"canonical", good, 1}, {"noncanonical", falseKey, 0}} {
				got, e := l.s.discoverAuthorityRepair(context.Background(), "b", shape.d, 1000)
				mustOK(t, e)
				if len(got.candidates) != shape.want {
					t.Fatalf("got wrong scope %+v", got)
				}
				if shape.want == 1 && (!got.candidates[0].ownsDamage || got.candidates[0].identity != sha || got.candidates[0].metadataFault) {
					t.Fatalf("unexpected root classification %+v", got.candidates)
				}
				t.Logf("MA52DISCOVERY grouped=%t kind=%s roots=%d records=%d candidates=%d components=%d", group, shape.kind, got.roots, got.records, len(got.candidates), got.components)
			}
			mustOK(t, l.s.proveRepairClosure(context.Background(), r, good, false))
			peer := newAuthLab(t)
			peer.put(key, data)
			_, config := fb16TestServer(t, peer, "ma52-local-signed", false, false)
			config.Key = key
			removeChunkAnyLayout(t, l.s, owner)
			l.offline(func() {})
			// Corruption handling itself is untouched; this fixture restores one known
			// missing physical component through the original authenticated path.
			var before, after runtime.MemStats
			var o scopedAuthorityRepair
			runtime.GC()
			runtime.ReadMemStats(&before)
			mustOK(t, l.s.repairScopedAuthority(context.Background(), config, good, &o))
			runtime.ReadMemStats(&after)
			if o.Candidates != 1 || o.Streamed != 1 || o.PeerBytes != int64(len(data)) || len(o.Refusals) != 0 {
				t.Fatalf("native proof/repair route not tested: %+v", o)
			}
			newr := mustLoad(t, l.s, sha)
			if newr.Gen != r.Gen+1 || newr.Form != authFormPin {
				t.Fatalf("generation transition %+v", newr)
			}
			l.offline(func() {})
			l.exact("exact trusted streamed repair")
			l.verifyOK("exact trusted streamed repair")
			t.Logf("MA52STREAM grouped=%t candidates=%d streamed=%d peerbytes=%d chunks=%d gen=%d sha=%x", group, o.Candidates, o.Streamed, o.PeerBytes, len(newr.Pieces), newr.Gen, sha)
			t.Logf("MA52ALLOC grouped=%t bytes=%d allocs=%d", group, after.TotalAlloc-before.TotalAlloc, after.Mallocs-before.Mallocs)
		})
	}
}
