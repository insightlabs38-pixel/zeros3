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

func TestBacklogWidthFourIsolated2547(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/workspace/scratch/59970b1bf780/zs-fashion2350/t10k-images-idx3-ubyte.gz")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "346e55b948d973a97e58d2351dde16a484bd415d4595297633bb08f03db6a073" {
		t.Fatal("external producer pin")
	}
	for _, local := range []bool{false, true} {
		t.Run(fmt.Sprint(local), func(t *testing.T) {
			home := t.TempDir()
			root := filepath.Join(home, "store")
			s, e := OpenStore(root)
			must(e)
			must(s.Close())
			opt := protInitOptions{K: 6, M: 2, SegmentCopies: true}
			if !local {
				opt.SharedDevice = true
				for i := 0; i < 8; i++ {
					dir := filepath.Join(home, fmt.Sprintf("d%d", i))
					must(os.Mkdir(dir, 0700))
					opt.Domains = append(opt.Domains, fmt.Sprintf("%d=%s", i/2, dir))
				}
			}
			must(protectInit(root, opt))
			cfg, e := readProtectConfig(root)
			must(e)
			s, e = OpenStore(root)
			must(e)
			defer s.Close()
			must(s.CreateBucket("widthfour"))
			for i := 0; i < len(raw); i += 65536 {
				_, e = s.PutObject("widthfour", fmt.Sprint(i), raw[i:min(len(raw), i+65536)], "", nil)
				must(e)
			}
			s.sealSegments()
			rr, e := s.reachabilityScan(false, nil)
			must(e)
			if !rr.OK() {
				t.Fatal(rr.Issues)
			}
			_, e = s.repack(&rr, repackOptions{TargetBytes: 8 << 20, MaxLivePercent: 100, Compress: false, Layout: layoutLocality})
			must(e)
			var pk packInfo
			st := s.packSnap()
			for i, p := range st.packs {
				if !p.open && !st.isGone(uint32(i)) && p.size > pk.size {
					pk = p
				}
			}
			if pk.size < 2<<20 {
				t.Fatal("actual large pack", pk.size)
			}
			old := cfg.geomFor(pk.size, cfg.base())
			if old.k <= 4 {
				t.Fatal("stock geometry not wider", old)
			}
			_, e = s.protectSync(context.Background(), 0, nil, nil)
			must(e)
			cfg, e = protectSetClass(root, protClass{Root: "bucket:widthfour", M: 2, MaxData: 4}, false)
			must(e)
			cls, e := s.protClassify(cfg)
			must(e)
			if !cls.complete || cls.need(cfg, pk.id).maxData != 4 {
				t.Fatal("isolated scope", cls.why)
			}
			_, e = s.protectSync(context.Background(), 0, nil, nil)
			must(e)
			receipt, e := s.protectCommitments(context.Background(), true)
			must(e)
			if !receipt.Complete || len(receipt.Roots) != 1 || !receipt.Roots[0].Met || receipt.Roots[0].MaxData != 4 {
				t.Fatal(receipt)
			}
			p, e := openProtPlaces(root, cfg, false)
			must(e)
			defer p.close()
			sets, e := scanProtSets(p)
			must(e)
			var chosen *protSet
			for _, ss := range sets[pk.id] {
				g := protGeom{k: ss.k, m: ss.m, slice: ss.slice, size: pk.size}
				if (protNeed{m: 2, maxData: 4}).meets(g, local) && ss.complete(g, p, local) {
					chosen = ss
					break
				}
			}
			if chosen == nil || chosen.k != 4 {
				t.Fatal("actual requested k4 set", chosen)
			}
			want, e := os.ReadFile(pk.path)
			must(e)
			checks := 0
			if local {
				rd, e := openProtSet(chosen, p, pk.path)
				must(e)
				rd.src[0], rd.src[1] = nil, nil
				buf := make([]byte, len(want))
				_, e = rd.ReadAt(buf, 0)
				must(e)
				rd.close()
				if !bytes.Equal(buf, want) {
					t.Fatal("actual two omitted local data columns")
				}
				checks++
			} else {
				for g := 0; g < 4; g++ {
					q := *chosen
					q.files = nil
					for _, f := range chosen.files {
						if p.all[f.place].group != fmt.Sprint(g) {
							q.files = append(q.files, f)
						}
					}
					rd, e := openProtSet(&q, p, "")
					must(e)
					buf := make([]byte, len(want))
					_, e = rd.ReadAt(buf, 0)
					must(e)
					rd.close()
					if !bytes.Equal(buf, want) {
						t.Fatal("actual declared group omission")
					}
					checks++
				}
			}
			v, e := s.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
			t.Logf("actual local=%t sourcePack=%d stockK=%d width4K=%d sameM=%d exact recovery checks=%d", local, pk.size, old.k, chosen.k, chosen.m, checks)
		})
	}
}
