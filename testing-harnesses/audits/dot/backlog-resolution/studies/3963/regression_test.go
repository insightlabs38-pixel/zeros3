package main

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"reflect"
	"testing"
)

func TestBacklogNativeDirectIndexedPacks3963(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	body, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	d := t.TempDir()
	s, e := OpenStore(d)
	must(e)
	// Three independent committed trees, two with shared data. Seal per tree so
	// a private disjoint tree produces genuinely unrelated physical packs.
	type sample struct {
		r    *FileTreeRoot
		keys map[string][32]byte
	}
	var roots []sample
	for i := 0; i < 3; i++ {
		w, e := s.fileTreeNew()
		must(e)
		keys := map[string][32]byte{}
		for j := 0; j < 24; j++ {
			start := j * (128 << 10)
			if i == 1 && j%3 == 0 {
				start += 64 << 10
			}
			if i == 2 {
				start += 7 << 20
			}
			name := fmt.Sprintf("/f%02d", j)
			p := body[start : start+(128<<10)]
			f, e := w.OpenFile(name, os.O_CREATE|os.O_WRONLY, 0644)
			must(e)
			n, e := f.WriteAt(p, 0)
			must(e)
			if n != len(p) {
				t.Fatal("short")
			}
			must(f.Close())
			keys[name] = sha256.Sum256(p)
		}
		root, e := w.Commit()
		must(e)
		must(w.Close())
		if i == 0 {
			inv, e := s.FileTreeDirectIndexedPacks(context.Background(), root.Tree, root.Gen, 0)
			must(e)
			if inv.Root != root.Commitment() || inv.NamedChunks != inv.IndexedChunks+inv.UnindexedChunks {
				t.Fatal("unsealed classification")
			}
			for _, p := range inv.Packs {
				if p.Open && p.Bytes != 0 {
					t.Fatal("open segment length claim")
				}
			}
			t.Logf("unsealed projection named=%d indexed=%d unindexed=%d packs=%d", inv.NamedChunks, inv.IndexedChunks, inv.UnindexedChunks, len(inv.Packs))
		}
		s.sealSegments()
		roots = append(roots, sample{root, keys})
	}
	type ident struct {
		tier   tier
		id     string
		size   int64
		digest [32]byte
	}
	collect := func(phase string) {
		st := s.packSnap()
		phys := map[int32]ident{}
		var total int64
		for i, p := range st.packs {
			if p.open {
				t.Fatal("unexpected open segment")
			}
			b, e := os.ReadFile(p.path)
			must(e)
			if int64(len(b)) != p.size {
				t.Fatal("physical pack size")
			}
			phys[int32(i)] = ident{p.tier, p.id, p.size, sha256.Sum256(b)}
			total += p.size
		}
		var prior map[ident]bool
		for i, r := range roots {
			needs, e := s.ftNeeds(r.r, nil)
			must(e)
			packs := map[ident]bool{}
			all := map[ident]bool{}
			var direct, loose, virtual int
			var logical, neededBytes int64
			type tally struct{ records, preferred, stored int64 }
			expect := map[ident]tally{}
			for _, n := range needs {
				b, v, e := s.casReadOrVirtualH(n.sha, nil)
				must(e)
				if len(b) != int(n.length) || sha256.Sum256(b) != n.sha {
					t.Fatal("closure digest")
				}
				logical += int64(n.length)
				locs := st.appendLocs(nil, n.sha)
				if len(locs) == 0 {
					if v {
						virtual++
					} else {
						loose++
					}
					continue
				}
				loc, ok := st.lookup(n.sha)
				if !ok {
					t.Fatal("no primary")
				}
				direct++
				for _, l := range locs {
					p, ok := phys[l.pack]
					if !ok {
						t.Fatal("invalid physical locator")
					}
					data, e := st.readPacked(n.sha, l)
					must(e)
					if len(data) != int(n.length) || sha256.Sum256(data) != n.sha {
						t.Fatal("packed closure")
					}
					all[p] = true
					x := expect[p]
					x.records++
					x.stored += int64(l.stored)
					expect[p] = x
				}
				p, ok := phys[loc.pack]
				if !ok || !all[p] {
					t.Fatal("primary missing")
				}
				packs[p] = true
				x := expect[p]
				x.preferred++
				expect[p] = x
			}
			for p := range packs {
				neededBytes += p.size
			}
			ctx := context.Background()
			inv, e := s.FileTreeDirectIndexedPacks(ctx, r.r.Tree, r.r.Gen, len(needs))
			must(e)
			if inv.Root != r.r.Commitment() || inv.Tree != r.r.Tree || inv.Generation != r.r.Gen || inv.NamedChunks != int64(len(needs)) || inv.NamedLogicalBytes != logical || inv.IndexedChunks != int64(direct) || inv.UnindexedChunks != int64(loose+virtual) || len(inv.Packs) != len(expect) {
				t.Fatal("projection receipt")
			}
			repeat, e := s.FileTreeDirectIndexedPacks(ctx, r.r.Tree, r.r.Gen, 0)
			must(e)
			if !reflect.DeepEqual(inv, repeat) {
				t.Fatal("unstable same snapshot")
			}
			for _, p := range inv.Packs {
				found := false
				for k, x := range expect {
					if p.ID == k.id && p.Tier == k.tier.String() {
						if p.Open || p.Bytes != k.size || p.IndexedRecords != x.records || p.PreferredChunks != x.preferred || p.StoredPayloadBytes != x.stored {
							t.Fatal("projection physical accounting")
						}
						found = true
						break
					}
				}
				if !found {
					t.Fatal("unexpected pack")
				}
			}
			reject := func(ctx context.Context, tree string, max int) {
				v, e := s.FileTreeDirectIndexedPacks(ctx, tree, r.r.Gen, max)
				if e == nil || v.NamedChunks != 0 || len(v.Packs) != 0 {
					t.Fatal("invalid inventory partial")
				}
			}
			reject(ctx, r.r.Tree, len(needs)-1)
			reject(ctx, r.r.Tree, -1)
			reject(ctx, "missing-tree", 0)
			stop, cancel := context.WithCancel(ctx)
			cancel()
			reject(stop, r.r.Tree, 0)

			var overlap int
			for p := range packs {
				if prior[p] {
					overlap++
				}
			}
			reader, e := s.FileTreeOpenReader(r.r.Tree, r.r.Gen)
			must(e)
			for name, expected := range r.keys {
				f, e := reader.Open(name)
				must(e)
				h := sha256.New()
				n, e := io.Copy(h, io.NewSectionReader(f, 0, f.Info.Size))
				must(e)
				if n != 128<<10 || fmt.Sprintf("%x", h.Sum(nil)) != fmt.Sprintf("%x", expected) {
					t.Fatal("root exact")
				}
			}
			must(reader.Close())
			t.Logf("phase=%s root=%d needs=%d direct=%d loose=%d virtual=%d logical=%d primaryPacks=%d allCopiesPacks=%d previousOverlap=%d selectedBytes=%d allBytes=%d", phase, i, len(needs), direct, loose, virtual, logical, len(packs), len(all), overlap, neededBytes, total)
			if direct == 0 || neededBytes > total {
				t.Fatal("empty or inconsistent projection")
			}
			prior = packs
		}
	}
	collect("sealed")
	rr, e := s.reachabilityScan(false, nil)
	must(e)
	if !rr.OK() {
		t.Fatal(rr.Issues)
	}
	opt := defaultCompactOptions()
	opt.PackSmall = true
	opt.Compress = false
	opt.MinBytes = 0
	opt.TargetBytes = 1 << 20
	_, e = s.compactLive(rr.liveSet(), opt)
	must(e)
	s.sealSegments()
	rr, e = s.reachabilityScan(false, nil)
	must(e)
	if !rr.OK() {
		t.Fatal(rr.Issues)
	}
	_, e = s.repack(&rr, repackOptions{TargetBytes: 1 << 20, MaxLivePercent: 100, Compress: true, Recompress: true, Layout: layoutLocality})
	must(e)
	collect("repack")
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	must(s.Close())
	s, e = OpenStore(d)
	must(e)
	defer s.Close()
	collect("reopen")
}
