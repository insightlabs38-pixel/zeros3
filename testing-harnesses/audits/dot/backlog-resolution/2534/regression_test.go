package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestBacklogProtectedPlanCost2534(t *testing.T) {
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
	for _, count := range []int{16, 128, 256} {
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
		dm0, set0, e := protRestorePlaces(ds[1:], cfg.Set)
		must(e)
		captured, e := openMendSource(dm0)
		must(e)
		var before, after runtime.MemStats
		runtime.GC()
		runtime.ReadMemStats(&before)
		start := time.Now()
		p, e := deriveCapturedPlan2534(context.Background(), captured, set0)
		must(e)
		derivedTime := time.Since(start)
		runtime.ReadMemStats(&after)
		derivedAlloc := after.TotalAlloc - before.TotalAlloc
		var derivedHelper int64
		for _, rd := range captured.r.open {
			derivedHelper += rd.read
		}
		captured.r.close()
		dm0.close()
		actual, e := makeProtectedRecoveryPlan(context.Background(), ds[1:], cfg.Set)
		must(e)
		_, e = actual.seal()
		must(e)
		_, e = p.seal()
		must(e)
		if p.Sum != actual.Sum {
			t.Fatal("extracted owner path differs")
		}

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
		runtime.GC()
		runtime.ReadMemStats(&before)
		start = time.Now()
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
		runtime.ReadMemStats(&after)
		precomputedAlloc := after.TotalAlloc - before.TotalAlloc
		precomputedTime := time.Since(start)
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
		t.Logf("owner-derived helper=%d bytes allocation=%d time=%v precomputed helper=%d allocation=%d time=%v", derivedHelper, derivedAlloc, derivedTime, helper, precomputedAlloc, precomputedTime)
		t.Logf("native owners=%d generation=%d canonicalBody=%d pieces=%d draftPacks=%d physicalNativeWritten=%d allocated=%d degradedHelper=%d priorUnanchoredSetsRemain=%d", count, g.Seq, len(wire), len(plan), len(w.packs), rep.Encoded.Written, alloc, helper, orphansRemain)
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}

func deriveCapturedPlan2534(ctx context.Context, m *mendSource, set string) (*RecoveryPlan, error) {
	g := m.g
	if g.Set != set || len(g.Parity) != 0 {
		return nil, recErr("this generation is not a distributed metadata-piece capture")
	}
	o := &RecoveryProtectedOrigin{Set: set, Store: g.StoreID, Generation: g.Seq, GenerationSHA: g.Sum, JournalEnd: g.JournalEnd, JournalSeq: g.JournalSeq, MetadataOnly: true}
	taken, err := time.Parse(time.RFC3339Nano, g.Created)
	if err != nil {
		return nil, err
	}
	stage, err := os.MkdirTemp("", "zeros3-protected-plan-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(stage)
	for _, ent := range m.ents {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if !filepath.IsLocal(ent.path) {
			return nil, recErr("nonlocal captured metadata path")
		}
		path := filepath.Join(stage, ent.path)
		if ent.kind == protEntDir {
			if err := os.MkdirAll(path, 0o700); err != nil {
				return nil, err
			}
			continue
		}
		if ent.kind == protEntPack || !protectedPlanMetadata(ent.path) {
			continue
		}
		if ent.kind != protEntFile || ent.covered() != ent.size {
			return nil, recErr("invalid captured metadata file %s", ent.path)
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			return nil, err
		}
		f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err != nil {
			return nil, err
		}
		err = func() error {
			if err := f.Truncate(ent.size); err != nil {
				return err
			}
			var pos int64
			for _, row := range ent.rows {
				if err := ctx.Err(); err != nil {
					return err
				}
				if row.pack != 0 {
					b, err := m.r.piece(row.pack, row.sum)
					if err != nil {
						return err
					}
					if int64(len(b)) != row.n {
						return recErr("captured metadata piece length differs")
					}
					if n, err := f.WriteAt(b, pos); err != nil {
						return err
					} else if n != len(b) {
						return io.ErrShortWrite
					}
				}
				pos += row.n
			}
			return nil
		}()
		if err := errors.Join(err, f.Close()); err != nil {
			return nil, err
		}
	}
	// A shared opener needs a local scratch lock. It is not protected metadata.
	if err := os.WriteFile(filepath.Join(stage, "LOCK"), nil, 0o600); err != nil {
		return nil, err
	}
	s, err := OpenStoreShared(stage)
	if err != nil {
		return nil, recErr("protected metadata cannot open independently: %v", err)
	}
	ids, err := s.rootIDs(fileTreeKind)
	if err != nil {
		s.Close()
		return nil, err
	}
	var heads []*FileTreeRoot
	for _, id := range ids {
		if !isOwnerID(id) {
			continue
		}
		root, err := s.FileTreeRootAt(id, 0)
		if err != nil {
			s.Close()
			return nil, err
		}
		heads = append(heads, root)
	}
	if len(heads) > 0 {
		if err := s.Close(); err != nil {
			return nil, err
		}
		if err := protectedPlanOwnerCopies(ctx, m, stage, heads); err != nil {
			return nil, err
		}
		s, err = OpenStoreShared(stage)
		if err != nil {
			return nil, recErr("protected owner metadata cannot open independently: %v", err)
		}
	}
	p, err := s.recoveryState()
	if err == nil {
		// Unlike the ordinary advisory listing, a generation-bound declaration
		// cannot silently omit owner records whose payload metadata was not read.
		s.owners.idx.RLock()
		damaged := len(s.owners.bad)
		s.owners.idx.RUnlock()
		if damaged != 0 {
			err = recErr("protected metadata cannot independently read %d owner records", damaged)
		}
	}
	end, seq := s.journalEnd()
	if err = errors.Join(err, s.Close()); err != nil {
		return nil, err
	}
	if p.Store != g.StoreID || p.JournalSeq != g.JournalSeq || seq != g.JournalSeq || end != g.JournalEnd {
		return nil, recErr("protected metadata read at another generation cut")
	}
	p.Taken = taken.UTC()
	p.ProtectedOrigin = o
	// No root has been certified physically available by this operation.
	p.finish()
	return p, p.checkProtectedOrigin()
}
