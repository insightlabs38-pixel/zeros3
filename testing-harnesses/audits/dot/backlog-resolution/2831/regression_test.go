package main

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestBacklogPackedOwnerWave2831(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
		t.Fatal("actual owner source")
	}
	for _, count := range []int{32, 128} {
		dir := t.TempDir()
		root := filepath.Join(dir, "source")
		s, e := OpenStore(root)
		must(e)
		must(s.CreateBucket("ordinary"))
		_, e = s.PutObject("ordinary", "actual", raw[:8<<20], "", nil)
		must(e)
		var owners []string
		for i := 0; i < count; i++ {
			o, e := s.OwnerDo(OwnerRequest{Version: ownerVersion, Op: "create", Name: fmt.Sprintf("owner-%03d", i), Note: strings.Repeat("owner-note", 400)})
			must(e)
			owners = append(owners, o.ID)
			if i == 0 {
				_, e = s.OwnerDo(OwnerRequest{Version: ownerVersion, Op: "adopt", Owner: o.ID, Roots: []string{"bucket:ordinary"}})
				must(e)
			}
			if (i+1)%4 == 0 {
				s.sealSegments()
			}
		}
		s.sealSegments()
		rr, e := s.reachabilityScan(false, nil)
		must(e)
		if !rr.OK() {
			t.Fatal("native precompact closure")
		}
		_, e = s.compactLive(rr.liveSet(), compactOptions{Tier: tierHot, TargetBytes: 1 << 20, MinBytes: 1, PackSmall: true, Compress: true})
		must(e)
		packed := 0
		for _, id := range owners {
			r, e := s.FileTreeRootAt(id, 0)
			must(e)
			for _, ref := range r.refs() {
				if _, ok := s.packLookup(ref.sum); ok {
					packed++
				}
			}
		}
		if packed < count {
			t.Fatalf("actual packed owner map refs %d < %d", packed, count)
		}
		must(s.Close())
		domains := []string{}
		for i := range 3 {
			p := filepath.Join(dir, fmt.Sprintf("domain%d", i))
			must(os.Mkdir(p, 0700))
			domains = append(domains, p)
		}
		must(protectInit(root, protInitOptions{K: 2, M: 1, Domains: domains, SharedDevice: true}))
		s, e = OpenStore(root)
		must(e)
		res, e := s.protectSync(t.Context(), 0, func() (*liveSet, error) {
			r, e := s.reachabilityScan(false, nil)
			if e != nil {
				return nil, e
			}
			if !r.OK() {
				return nil, fmt.Errorf("closure")
			}
			return r.liveSet(), nil
		}, nil)
		must(e)
		if res.Meta == nil || !res.Meta.Published {
			t.Fatal("protected generation")
		}
		before, e := s.recoveryState()
		must(e)
		if len(before.Settings.Owners) != count {
			t.Fatal("owner inventory")
		}
		must(s.Close())
		full, fullrep, e := makeProtectedRecoveryPlan(t.Context(), domains[:2], "", dir, true)
		must(e)
		if !full.ProtectedCut.DataVerified {
			t.Fatal("full proof")
		}
		for _, ds := range [][]string{domains, domains[:2]} {
			for _, wave := range []bool{false, true} {
				places, _, e := protRestorePlaces(ds, full.ProtectedCut.Set)
				must(e)
				src, e := openMendSource(places)
				must(e)
				stage := t.TempDir()
				rep, e := recoverInventoryFiles(t.Context(), src, stage, false)
				must(e)
				at := time.Now()
				var fetched recoveryOwnerFetch
				if wave {
					fetched, e = waveOwnerControls2831(t.Context(), src, places, stage)
				} else {
					fetched, e = recoverProtectedOwnerControls(t.Context(), src, places, stage)
				}
				must(e)
				elapsed := time.Since(at)
				got, e := readProtectedInventory(stage, src.g)
				must(e)
				roots := append([]RecoveryRoot(nil), full.Roots...)
				for i := range roots {
					roots[i].Covered = nil
				}
				if !reflect.DeepEqual(got.Roots, roots) || !reflect.DeepEqual(got.Settings, full.Settings) || !reflect.DeepEqual(got.Roots, before.Roots) {
					t.Fatal("wave native exact owner inventory")
				}
				t.Logf("actual owners=%d domains=%d wave=%t body=%d helper=%d indexes=%d metadata=%d full=%d wall=%s", count, len(ds), wave, fetched.bytes, fetched.helper, fetched.indexes, rep.Bytes, fullrep.Bytes, elapsed)
				src.r.close()
				places.close()
			}
		}
	}
}

type needOwner2831 struct {
	n    int64
	node *volRef
	body bool
}

func waveOwnerControls2831(ctx context.Context, src *mendSource, places *protPlaces, dir string) (report recoveryOwnerFetch, err error) {
	s, err := OpenStoreShared(dir)
	if err != nil {
		return report, err
	}
	ids, err := s.rootIDs(fileTreeKind)
	var refs []volRef
	if err == nil {
		for _, id := range ids {
			if !isOwnerID(id) {
				continue
			}
			r, e := s.FileTreeRootAt(id, 0)
			if e != nil {
				err = e
				break
			}
			refs = append(refs, r.refs()...)
		}
	}
	if err = errors.Join(err, s.Close()); err != nil {
		return report, err
	}
	pending := map[[32]byte]needOwner2831{}
	nodes := map[[32]byte]volRef{}
	bodies := map[[32]byte]int64{}
	add := func(sum [32]byte, n int64, node *volRef, body bool) error {
		if node != nil {
			if old, ok := nodes[sum]; ok {
				if old != *node {
					return errProtTable
				}
				node = nil
			}
		}
		if body {
			if old, ok := bodies[sum]; ok {
				if old != n {
					return errProtTable
				}
				body = false
			}
		}
		if node == nil && !body {
			return nil
		}
		x, ok := pending[sum]
		if ok && x.n != n {
			return errProtTable
		}
		x.n = n
		if node != nil {
			if x.node != nil && *x.node != *node {
				return errProtTable
			}
			copy := *node
			x.node = &copy
		}
		x.body = x.body || body
		pending[sum] = x
		return nil
	}
	for _, r := range refs {
		if err := add(r.sum, int64(r.n), &r, false); err != nil {
			return report, err
		}
	}
	deliver := func(sum [32]byte, b []byte, materialize bool) error {
		x, ok := pending[sum]
		if !ok {
			return nil
		}
		if int64(len(b)) != x.n || sha256.Sum256(b) != sum {
			return errProtTable
		}
		if materialize {
			path := filepath.Join(dir, protChunkRel(sum))
			if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
				return err
			}
			if err := os.WriteFile(path, b, 0600); err != nil {
				return err
			}
			report.files++
			report.bytes += int64(len(b))
		}
		delete(pending, sum)
		if x.body {
			bodies[sum] = x.n
		}
		if x.node == nil {
			return nil
		}
		nodes[sum] = *x.node
		n, err := parseFTNode(b, x.node.level)
		if err != nil {
			return err
		}
		for _, r := range n.kids {
			if err := add(r.sum, int64(r.n), &r, false); err != nil {
				return err
			}
		}
		for i, k := range n.keys {
			if len(k) < 9 || k[8] != ftKindExtent || i >= len(n.vals) || len(n.vals[i]) == 0 {
				continue
			}
			ext, e := ftDecodeExtent(k, n.vals[i])
			if e != nil {
				return e
			}
			ext.chunks(func(sum [32]byte, n int64) {
				if e == nil {
					e = add(sum, n, nil, true)
				}
			})
			if e != nil {
				return e
			}
		}
		return nil
	}
	sets, err := scanProtSets(places)
	if err != nil {
		return report, err
	}
	packIDs := []string{}
	seen := map[string]bool{}
	for _, en := range src.ents {
		if en.kind == protEntPack {
			id := handoffPackID(en.path)
			if !seen[id] {
				seen[id] = true
				packIDs = append(packIDs, id)
			}
		}
	}
	for len(pending) > 0 {
		if err := ctx.Err(); err != nil {
			return report, err
		}
		progress := false
		// Drain any already materialized/loose protected dependencies before pack reads.
		for {
			changed := false
			for sum, x := range pending {
				path := filepath.Join(dir, protChunkRel(sum))
				b, e := readBoundedFile(path, x.n)
				if e == nil {
					if e = deliver(sum, b, false); e != nil {
						return report, e
					}
					changed = true
					continue
				}
				if !errors.Is(e, fs.ErrNotExist) {
					return report, e
				}
				if en := src.at(protChunkRel(sum)); en != nil {
					b, e = src.bytes(en)
					if e != nil {
						return report, e
					}
					if e = deliver(sum, b, true); e != nil {
						return report, e
					}
					changed = true
				}
			}
			if !changed {
				break
			}
			progress = true
		}
		if len(pending) == 0 {
			break
		}
		for _, id := range packIDs {
			if err := ctx.Err(); err != nil {
				return report, err
			}
			r, _, entries, e := protSetReadAny(id, sets, places)
			if e != nil {
				return report, e
			}
			report.indexes++
			e = func() error {
				defer func() { report.helper += r.read; r.close() }()
				for {
					changed := false
					for _, en := range entries {
						x, ok := pending[en.sha]
						if !ok {
							continue
						}
						if int64(en.logical) != x.n {
							return errProtTable
						}
						wire := make([]byte, en.stored)
						if _, e := r.ReadAt(wire, int64(en.off)); e != nil {
							return e
						}
						b, e := decodePackPayloadD(en.codec, wire, en.logical, en.sha, nil, fileDictFunc(r, entries), true)
						if e != nil {
							return e
						}
						if e = deliver(en.sha, b, true); e != nil {
							return e
						}
						changed = true
					}
					if !changed {
						break
					}
					progress = true
				}
				return nil
			}()
			if e != nil {
				return report, e
			}
			if len(pending) == 0 {
				break
			}
		}
		if !progress {
			return report, fmt.Errorf("unresolved owner control dependencies %d", len(pending))
		}
	}
	return report, nil
}
