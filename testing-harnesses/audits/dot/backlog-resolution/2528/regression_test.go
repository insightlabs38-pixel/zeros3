package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogProtectedPlanPieces2528(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
		t.Fatal("source pin")
	}
	home := t.TempDir()
	root := filepath.Join(home, "source")
	s, e := OpenStore(root)
	must(e)
	must(s.Close())
	var ds []string
	for i := 0; i < 3; i++ {
		d := filepath.Join(home, fmt.Sprintf("domain-%d", i))
		must(os.Mkdir(d, 0700))
		ds = append(ds, d)
	}
	must(protectInit(root, protInitOptions{K: 2, M: 1, Domains: ds, SharedDevice: true}))
	cfg, e := readProtectConfig(root)
	must(e)
	s, e = OpenStore(root)
	must(e)
	defer s.Close()
	total := 0
	var previous []string
	for _, count := range []int{16, 128} {
		for i := total; i < count; i++ {
			b := fmt.Sprintf("data-%03d", i)
			must(s.CreateBucket(b))
			_, e = s.PutObject(b, "body", raw[i*32768:(i+1)*32768], "", nil)
			must(e)
			o, e := s.OwnerDo(OwnerRequest{Version: ownerVersion, Op: "create", Name: fmt.Sprintf("owner-%03d", i)})
			must(e)
			_, e = s.OwnerDo(OwnerRequest{Version: ownerVersion, Op: "adopt", Owner: o.ID, Roots: []string{"bucket:" + b}})
			must(e)
		}
		total = count
		s.sealSegments()
		r, e := s.protectSync(context.Background(), 0, func() (*liveSet, error) {
			rr, e := s.reachabilityScan(false, nil)
			if e != nil {
				return nil, e
			}
			if !rr.OK() {
				return nil, fmt.Errorf("source reach")
			}
			return rr.liveSet(), nil
		}, nil)
		must(e)
		if r.Meta == nil || !r.Meta.Published {
			t.Fatal("native generation")
		}
		p, e := makeProtectedRecoveryPlan(context.Background(), ds[1:], cfg.Set)
		must(e)
		_, e = p.seal()
		must(e)
		if len(p.Settings.Owners) != count {
			t.Fatal("exact captured owner total")
		}
		body := *p
		body.ProtectedOrigin = nil
		wire, e := body.seal()
		must(e)
		pl, e := openProtPlaces(root, cfg, true)
		must(e)
		mp, e := protMetaPlaces(pl, true)
		must(e)
		gens, e := scanProtGens(mp)
		must(e)
		g := gens.newest
		if g.Sum != p.ProtectedOrigin.GenerationSHA {
			t.Fatal("exact published source")
		}
		sets, e := scanProtSets(mp)
		must(e)
		orphansRemain := 0
		for _, id := range previous {
			if len(sets[id]) > 0 {
				orphansRemain++
			}
		}
		rep := &protMetaReport{}
		w := &protPieces{s: s, mp: mp, cfg: cfg, rep: rep, comp: protMetaCompressor(), have: map[[32]byte]uint64{}, next: g.NextPack, buf: make([]byte, protMetaPiece), dirty: map[int]bool{}}
		var plan []protGenPiece
		for at := 0; at < len(wire); at += protMetaPiece {
			r, e := w.put(wire[at:min(len(wire), at+protMetaPiece)])
			must(e)
			plan = append(plan, protGenPiece{Sum: fmt.Sprintf("%x", r.sum), Bytes: r.n, Pack: r.pack})
		}
		must(w.finish())
		for i := range w.dirty {
			must(syncDir(mp.all[i].dir))
		}
		// This is a draft descriptor in memory, never published or substituted for the actual generation.
		draft := *g
		draft.Packs = append(append([]protGenPack(nil), g.Packs...), w.packs...)
		draft.NextPack = w.next
		sets, e = scanProtSets(mp)
		must(e)
		var alloc int64
		previous = nil
		for _, np := range w.packs {
			previous = append(previous, np.ID)
			for _, ss := range sets[np.ID] {
				for _, f := range ss.files {
					alloc += allocatedBytes(filepath.Join(mp.all[f.place].dir, f.name))
				}
			}
		}
		pl.close()
		degraded, set, e := protRestorePlaces(ds[1:], cfg.Set)
		must(e)
		if set != cfg.Set {
			t.Fatal("exact set")
		}
		dm, e := protMetaPlaces(degraded, false)
		must(e)
		sets, e = scanProtSets(dm)
		must(e)
		pr := newProtPieceReader(&draft, sets, dm)
		var recovered []byte
		for _, pc := range plan {
			sum, e := decodeHexSHA256(pc.Sum)
			must(e)
			b, e := pr.piece(pc.Pack, sum)
			must(e)
			if int64(len(b)) != pc.Bytes {
				t.Fatal("piece exact length")
			}
			recovered = append(recovered, b...)
		}
		var helper int64
		for _, rd := range pr.open {
			helper += rd.read
		}
		pr.close()
		degraded.close()
		if !bytes.Equal(recovered, wire) {
			t.Fatal("exact protected body pieces")
		}
		path := filepath.Join(home, fmt.Sprintf("body-%d.plan", count))
		must(writeFileSync(path, recovered))
		q, e := readRecoveryPlan(path)
		must(e)
		q.ProtectedOrigin = p.ProtectedOrigin
		q.finish()
		_, e = q.seal()
		must(e)
		if q.Sum != p.Sum {
			t.Fatal("exact generation-bound plan")
		}
		again, e := makeProtectedRecoveryPlan(context.Background(), ds[1:], cfg.Set)
		must(e)
		_, e = again.seal()
		must(e)
		if again.Sum != p.Sum {
			t.Fatal("ordinary published generation no longer exact")
		}
		t.Logf("native owners=%d generation=%d canonicalBody=%d pieces=%d draftPacks=%d physicalNativeWritten=%d allocated=%d degradedHelper=%d priorUnanchoredSetsRemain=%d", count, g.Seq, len(wire), len(plan), len(w.packs), rep.Encoded.Written, alloc, helper, orphansRemain)
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
