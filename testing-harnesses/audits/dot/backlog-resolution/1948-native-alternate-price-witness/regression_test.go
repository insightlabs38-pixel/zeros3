package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestBacklogNativeAlternateDeltaPrice1948(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := "/tmp/zs-resume/studies/1902/data"
	for i := 0; i < 6; i++ {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			ok(e)
			defer s.Close()
			ok(s.CreateBucket("versions"))
			ok(s.KeepVersions("versions"))
			ok(s.CreateBucket("components"))
			var objs []*authObj
			var bodies [][]byte
			all := &authMigrator{refs: map[[32]byte]int{}}
			for _, v := range []string{"8.19.0", "8.23.0", "8.24.0"} {
				b, e := os.ReadFile(filepath.Join(dir, fmt.Sprintf("%d-%s.bin", i, v)))
				ok(e)
				bodies = append(bodies, b)
				o, e := s.PutObject("versions", "source", b, "application/octet-stream", nil)
				ok(e)
				man, e := s.readVerifiedManifest(o.manifestUUID, o.manifestSHA256)
				ok(e)
				sha, e := decodeHexSHA256(man.ObjectSHA256)
				ok(e)
				objs = append(objs, &authObj{sha: sha, man: man, bucket: "versions", key: "source"})
				all.countChunks(man.Chunks)
			}
			mk := func(c *authPlanCache, pr map[[32]byte]int) *authMigrator {
				p := AuthPolicy{MinSaving: .001, MinObject: 4096, MaxDepth: 2, MaxBases: 1, AllowDelta: true, Workers: 2, NoZN7: true, noLZRCFrames: true, cache: c}.norm()
				cl := make([]*authObj, 3)
				for j, o := range objs {
					x := *o
					cl[j] = &x
				}
				return &authMigrator{ctx: t.Context(), s: s, pol: p, order: cl, refs: maps.Clone(pr), phys: map[[32]byte]int64{}, depth: map[int]int{}, done: []int{0, 1}, byKey: map[string][]int{"versions\x00source": {0, 1}}, sketch: map[int][]uint64{}, index: map[uint64][]int{}, repC: map[int]*authRepCand{}, groups: map[int]*AuthGroup{}, wc: newAuthWinCache(authPlanWinCacheBytes), idx: &authIdxCache{budget: authIdxCacheBytes, m: map[[32]byte]*authIdxEnt{}}}
			}
			run := func(c *authPlanCache, pr map[[32]byte]int) AuthPlan {
				m := mk(c, pr)
				ok(m.process(2, m.order[2]))
				if len(m.rep.Plans) != 1 {
					t.Fatal("plan count")
				}
				return m.rep.Plans[0]
			}
			c := newAuthPlanCache()
			p0 := run(c, all.refs)
			winner := c.delta[objs[2].sha]
			if winner == nil || len(winner.pins) != 1 {
				t.Log("no measured one-base cached winner")
				return
			}
			priorHits := c.reuseHits
			same := run(c, all.refs)
			if !reflect.DeepEqual(same, p0) || c.reuseHits != priorHits+1 {
				t.Fatal("unchanged witness should reuse")
			}
			mark, e := s.PutObject("components", "unrelated", []byte(fmt.Sprintf("independent marker %d", i)), "application/octet-stream", nil)
			ok(e)
			markMan, e := s.readVerifiedManifest(mark.manifestUUID, mark.manifestSHA256)
			ok(e)
			all.countChunks(markMan.Chunks)
			priorHits = c.reuseHits
			same = run(c, all.refs)
			if !reflect.DeepEqual(same, p0) || c.reuseHits != priorHits+1 {
				t.Fatal("unrelated ref should reuse")
			}
			j := 1 - winner.pins[0]
			m := mk(nil, all.refs)
			alt := m.bestDelta(m.order[2], bodies[2], authFeatures(bodies[2], 16), []xdSrc{{m.order[j].sha, bodies[j]}}, []int{j})
			if alt == nil || len(alt.rec.Pieces) == 0 {
				t.Log("no independent alternate")
				return
			}
			initialRefs := maps.Clone(all.refs)
			// Store actual alternate native envelope pieces as ordinary owned objects.
			// Count only their independently verified manifest chunks, never synthesize refcounts.
			off := 0
			exact := 0
			for k, p := range alt.rec.Pieces {
				b := alt.blob[off : off+int(p.Len)]
				off += len(b)
				o, e := s.PutObject("components", fmt.Sprintf("piece-%d", k), b, "application/octet-stream", nil)
				ok(e)
				man, e := s.readVerifiedManifest(o.manifestUUID, o.manifestSHA256)
				ok(e)
				got, e := s.manifestBytes(man)
				ok(e)
				if !bytes.Equal(got, b) {
					t.Fatal("component original")
				}
				all.countChunks(man.Chunks)
				if all.refs[p.SHA] > initialRefs[p.SHA] {
					exact++
				}
			}
			m = mk(nil, all.refs)
			wp, e := m.deltaAddedBytes(m.order[2], winner.rec, winner.blob, winner.pins, newCompressor(true))
			ok(e)
			ap, e := m.deltaAddedBytes(m.order[2], alt.rec, alt.blob, alt.pins, newCompressor(true))
			ok(e)
			// Same actual candidate roster and both zero-depth, same pin state. Repriced
			// winner unchanged is necessary to isolate the existing optimization's limitation.
			priorHits = c.reuseHits
			cached := run(c, all.refs)
			fresh := run(newAuthPlanCache(), all.refs)
			if wp != winner.added || ap >= wp || !reflect.DeepEqual(cached, fresh) || c.reuseHits != priorHits {
				t.Fatal("actual alternative became cheaper without changing winner price", wp, ap, cached, fresh, c.reuseHits, priorHits)
			}

			t.Logf("family=%d initial=%d winner_reprice=%d alt_before=%d alt_after=%d exact_pieces=%d/%d initial_base=%v cached=%s/%d/%v fresh=%s/%d/%v cached_equals_fresh=%t unchanged_winner_price=%t", i, p0.AddedBytes, wp, alt.added, ap, exact, len(alt.rec.Pieces), p0.Bases, cached.Form, cached.AddedBytes, cached.Bases, fresh.Form, fresh.AddedBytes, fresh.Bases, reflect.DeepEqual(cached, fresh), wp == winner.added)
			for j, o := range objs {
				b, e := s.manifestBytes(o.man)
				ok(e)
				if !bytes.Equal(b, bodies[j]) {
					t.Fatal("body changed")
				}
			}
			v, e := s.Verify(true)
			ok(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
		})
	}
}

func TestBacklogNativeWitnessBound1948(t *testing.T) {
	w := &authDeltaPriceWitness{valid: true}
	for i := 0; i < 512; i++ {
		w.piece(sha256.Sum256([]byte(fmt.Sprint(i))), false)
	}
	if !w.valid || len(w.pieces) != 512 {
		t.Fatal("witness capacity")
	}
	w.piece(sha256.Sum256([]byte("overflow")), false)
	if w.valid || w.pieces != nil || w.pins != nil {
		t.Fatal("witness must force fresh above capacity")
	}
}
