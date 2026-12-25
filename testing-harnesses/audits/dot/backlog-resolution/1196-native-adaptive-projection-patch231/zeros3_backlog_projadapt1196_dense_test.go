package main

import (
	"crypto/sha256"
	"fmt"
	"reflect"
	"slices"
	"testing"
	"time"
)

func TestBacklogProjectionAdaptive1196Dense(t *testing.T) {
	boundary := sha256.Sum256([]byte("local-owned-dense-control1196"))
	for _, n := range []int{65536, 131072} {
		rows := make([]projectionRow, n)
		for i := range rows {
			rows[i] = newProjectionRow(boundary, fmt.Sprintf("path/%08d", i), sha256.Sum256(fmt.Appendf(nil, "payload-%d", i%17)))
		}
		a, e := newProjectionTree(boundary, rows)
		if e != nil {
			t.Fatal(e)
		}
		for _, changes := range []int{1, 128, 1024} {
			edited := slices.Clone(rows)
			for i := 0; i < changes; i++ {
				k := (i*101 + 31) % n
				edited[k] = newProjectionRow(boundary, rows[k].key, sha256.Sum256(fmt.Appendf(nil, "changed-%d", k)))
			}
			b, e := newProjectionTree(boundary, edited)
			if e != nil {
				t.Fatal(e)
			}
			for _, strict := range []bool{false, true} {
				var oracle projectionPlan
				var before meter1190
				for arm := 0; arm < 2; arm++ {
					pa, ma := peer1190(t, a, 0, 1)
					pb, mb := peer1190(t, b, 0, 2)
					// Slow only the first small branch reply; this is a synthetic delay on
					// actual native query responses, not an independent network.
					wrap := func(p *projectionPeer) {
						ex := p.exchange
						p.exchange = func(op byte, token [16]byte, data []byte) ([]byte, error) {
							if op == projectionBranchesRequest && len(data) > 0 && data[0] == 0 {
								time.Sleep(8 * time.Millisecond)
							}
							return ex(op, token, data)
						}
					}
					wrap(&pa)
					wrap(&pb)
					if e = projectionOpenPair(&pa, &pb); e != nil {
						t.Fatal(e)
					}
					var p projectionPlan
					if arm == 0 {
						p, e = projectionTraverseStock1196(&pa, &pb, false, strict)
					} else {
						p, e = projectionTraverse(&pa, &pb, false, strict)
					}
					if e != nil {
						t.Fatal(e)
					}
					ma.plus(*mb)
					if arm == 0 {
						oracle = p
						before = *ma
					} else if !reflect.DeepEqual(oracle, p) || before.req != ma.req || before.raw != ma.raw || before.calls != ma.calls {
						t.Fatal("dense/strict refusal must retain exact existing topology", n, changes, strict, p.rounds, oracle.rounds)
					}
					t.Logf("dense1196 rows=%d changes=%d strict=%t arm=%d rounds=%d body_bytes=%d", n, changes, strict, arm, p.rounds, ma.req+ma.raw+ma.mac)
				}
			}
		}
	}
}
