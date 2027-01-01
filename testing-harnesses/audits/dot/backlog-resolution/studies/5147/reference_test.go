package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"syscall"
	"testing"
)

func TestCurrentWarmMetadataPlacement5147(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := os.Getenv("ZS_ROOT5147")
	goRoot := os.Getenv("ZS_GO_ROOT")
	var inv []struct {
		Name   string
		Bytes  int
		SHA256 string
	}
	b, e := os.ReadFile(filepath.Join(root, "studies/5061/out/source.json"))
	must(e)
	must(json.Unmarshal(b, &inv))
	bodies := map[string][]byte{}
	for i, name := range []string{"cmd/compile/internal/ssa/opGen.go", "cmd/compile/internal/ssa/rewrite386.go", "cmd/compile/internal/ssa/_gen/simdAMD64ops.go"} {
		for _, p := range inv {
			if p.Name != name {
				continue
			}
			b, e := os.ReadFile(filepath.Join(goRoot, "src", name))
			must(e)
			h := sha256.Sum256(b)
			if len(b) != p.Bytes || hex.EncodeToString(h[:]) != p.SHA256 {
				t.Fatal(name)
			}
			bodies[fmt.Sprintf("source-%d", i)] = b
			break
		}
	}
	if len(bodies) != 3 {
		t.Fatal("missing pinned corpora")
	}
	for _, tc := range []struct {
		name   string
		groups []string
		class  int
		expect bool
	}{
		{"distinct-base", []string{"a", "b", "c", "d", "e", "f"}, 2, true},
		{"distinct-strongest", []string{"a", "b", "c", "d", "e", "f", "g", "h"}, 3, true},
		{"skew-warm", []string{"a", "a", "a", "a", "b", "c", "d", "e"}, 2, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			must := func(e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
			}
			dir := t.TempDir()
			storeDir := filepath.Join(dir, "store")
			s, e := OpenStore(storeDir)
			must(e)
			must(s.CreateBucket("source-fixture"))
			for _, name := range []string{"source-0", "source-1", "source-2"} {
				_, e = s.PutObject("source-fixture", name, bodies[name], "text/plain", nil)
				must(e)
			}
			s.Close()
			var paths, options []string
			for i, g := range tc.groups {
				p := filepath.Join(dir, fmt.Sprintf("domain-%d", i))
				must(os.MkdirAll(p, 0700))
				paths = append(paths, p)
				options = append(options, g+"="+p)
			}
			must(protectInit(storeDir, protInitOptions{K: 4, M: 2, Domains: options, SharedDevice: true}))
			if tc.class > 2 {
				_, e := protectSetClass(storeDir, protClass{Root: "bucket:source-fixture", M: tc.class}, false)
				must(e)
			}
			cfg, e := readProtectConfig(storeDir)
			must(e)
			s, e = OpenStore(storeDir)
			must(e)
			rep, e := s.protectSync(context.Background(), 0, nil, nil)
			must(e)
			s.Close()
			if rep.Meta == nil || !rep.Meta.Published || rep.Covered == 0 {
				t.Fatal("no actual protection generation and data packs", rep)
			}
			p, e := openProtPlaces(storeDir, cfg, false)
			must(e)
			defer p.close()
			mp, e := protMetaPlaces(p, false)
			must(e)
			gens, e := scanProtGens(mp)
			must(e)
			g := gens.newest
			if g == nil || len(g.Packs) == 0 {
				t.Fatal("missing metadata packs")
			}
			sets, e := scanProtSets(mp)
			must(e)
			baseTable, e := protGenTable(g, sets, mp)
			must(e)
			warm := *cfg
			warm.Domains = append([]protDomainConf(nil), cfg.Domains[:4]...)
			if len(warm.Domains) <= cfg.strongest().m {
				t.Fatal("fixture needs positive k")
			}
			maxTol := 0
			ok := true
			var stockGeom, altGeom []protGeom
			for _, m := range g.Packs {
				a, d := cfg.metaGeom(m.Size), warm.metaGeom(m.Size)
				stockGeom = append(stockGeom, a)
				altGeom = append(altGeom, d)
				fullTol := cfg.tolerates(a)
				maxTol = max(maxTol, fullTol)
				if !d.valid() || d.k+d.m > len(warm.Domains) || d.m < a.m || warm.tolerates(d) < fullTol {
					ok = false
				}
			}
			warmGroups := map[string]bool{}
			for _, d := range warm.Domains {
				warmGroups[d.group()] = true
			}
			if len(warmGroups) <= maxTol {
				ok = false
			}
			if ok != tc.expect {
				t.Fatal("group and class admission", ok, tc.expect, maxTol, stockGeom, altGeom)
			}
			if !ok {
				t.Logf("warm placement rejected, full metadata retained packs=%d groups=%d full_tolerance=%d strongest_m=%d", len(g.Packs), len(warmGroups), maxTol, cfg.strongest().m)
				return
			}
			// Scratch-only exact repacking, no live engine config or generation mutation.
			alt := &protPlaces{all: []protPlace{{local: true}}}
			for i, d := range warm.Domains {
				q := filepath.Join(dir, fmt.Sprintf("warm-meta-%d", i))
				must(os.MkdirAll(filepath.Join(q, "tmp"), 0700))
				alt.all = append(alt.all, protPlace{dir: q, group: d.group()})
			}
			rawPacks := map[string][]byte{}
			for i, m := range g.Packs {
				r, _, _, e := protSetReadAny(m.ID, sets, mp)
				must(e)
				raw := make([]byte, m.Size)
				n, e := r.ReadAt(raw, 0)
				r.close()
				must(e)
				if n != len(raw) {
					t.Fatal("short metadata pack")
				}
				f := filepath.Join(dir, fmt.Sprintf("meta-pack-%d", i))
				must(os.WriteFile(f, raw, 0600))
				must(protPackSound(f, m.ID, m.Size, nil))
				var st protEncodeStats
				must(protEncodePack(f, m.ID, altGeom[i], false, alt, nil, nil, &st, map[int]bool{}))
				rawPacks[m.ID] = raw
			}
			name := protGenName(g.Seq)
			rawRoot, e := os.ReadFile(filepath.Join(mp.all[1].dir, name))
			must(e)
			for _, d := range alt.all[1:] {
				must(os.WriteFile(filepath.Join(d.dir, name), rawRoot, 0600))
			}
			size := func(x *protPlaces) (logical, allocated, cold int64) {
				for i, d := range x.all {
					if d.local {
						continue
					}
					must(filepath.WalkDir(d.dir, func(p string, de fs.DirEntry, e error) error {
						if e != nil {
							return e
						}
						if de.IsDir() {
							return nil
						}
						st, e := de.Info()
						if e != nil {
							return e
						}
						logical += st.Size()
						allocated += st.Sys().(*syscall.Stat_t).Blocks * 512
						if i > 4 {
							cold += st.Size()
						}
						return nil
					}))
				}
				return
			}
			bl, ba, bc := size(mp)
			al, aa, ac := size(alt)
			if ac != 0 || bc == 0 {
				t.Fatal("cold metadata footprint control", ac, bc)
			}
			// Simulate loss of every declared group subset within the original maximum.
			// Require exact table and every pack byte; no reliance on synthetic parity.
			groups := slices.Clone(tc.groups)
			slices.Sort(groups)
			groups = slices.Compact(groups)
			check := func(x *protPlaces, lost []string) {
				sub := &protPlaces{all: []protPlace{{local: true}}}
				for _, d := range x.all[1:] {
					if !slices.Contains(lost, d.group) {
						sub.all = append(sub.all, d)
					}
				}
				gs, e := scanProtGens(sub)
				must(e)
				if gs.newest == nil || gs.newest.Sum != g.Sum {
					t.Fatal("generation root identity", lost)
				}
				ss, e := scanProtSets(sub)
				must(e)
				tab, e := protGenTable(gs.newest, ss, sub)
				must(e)
				if !reflect.DeepEqual(tab, baseTable) {
					t.Fatal("table identity", lost)
				}
				for _, m := range g.Packs {
					r, _, _, e := protSetReadAny(m.ID, ss, sub)
					must(e)
					raw := make([]byte, m.Size)
					n, e := r.ReadAt(raw, 0)
					r.close()
					must(e)
					if n != len(raw) || !bytes.Equal(raw, rawPacks[m.ID]) {
						t.Fatal("pack identity", lost, m.ID)
					}
				}
			}
			// maxTol is the largest per-pack protection promise; only compare the
			// common generation-wide minimum tolerance in exhaustive tests.
			minTol := maxTol
			for _, a := range stockGeom {
				minTol = min(minTol, cfg.tolerates(a))
			}
			count := 0
			for mask := 0; mask < 1<<len(groups); mask++ {
				var lost []string
				for i, g := range groups {
					if mask&(1<<i) != 0 {
						lost = append(lost, g)
					}
				}
				if len(lost) > minTol {
					continue
				}
				check(mp, lost)
				check(alt, lost)
				count++
			}
			// Full restore also depends on the original data sets' realized geometry.
			// Report that generation-wide floor separately from the metadata-only one.
			dataSets, e := scanProtSets(p)
			must(e)
			restoreTol := minTol
			for _, entries := range dataSets {
				for _, ps := range entries {
					restoreTol = min(restoreTol, cfg.tolerates(protGeom{k: ps.k, m: ps.m, slice: ps.slice, size: 1 << 20}))
				}
			}
			if restoreTol < 1 {
				t.Fatal("no nontrivial original data protection")
			}
			restore := func(label string) {
				for j, lost := range [][]string{nil, groups[:restoreTol]} {
					var avail []string
					for i, p := range paths {
						if !slices.Contains(lost, tc.groups[i]) {
							avail = append(avail, p)
						}
					}
					dest := filepath.Join(dir, fmt.Sprintf("restore-%s-%d", label, j))
					t.Logf("restore arm=%s loss=%v available_domains=%d", label, lost, len(avail))
					rr, _, e := protectRestore(context.Background(), avail, cfg.Set, dest)
					must(e)
					if rr.Seq != g.Seq {
						t.Fatal("restored generation", rr.Seq, g.Seq)
					}
					s, e := OpenStore(dest)
					must(e)
					for k, w := range bodies {
						_, b, e := s.GetObject("source-fixture", k)
						must(e)
						if !bytes.Equal(b, w) {
							t.Fatal("restored object", k)
						}
					}
					must(s.Close())
				}
			}
			restore("stock")
			// Move the scratch native alternate metadata into the test-only domain
			// fixtures. Original data columns and owner records remain untouched.
			for i, d := range mp.all[1:] {
				must(os.Rename(d.dir, d.dir+".original"))
				if i < 4 {
					must(os.Rename(alt.all[i+1].dir, d.dir))
				} else {
					// The existing restore API scans metadata directories on every supplied domain.
					// Warm-only placement leaves an empty metadata directory on cold domains.
					must(os.MkdirAll(d.dir, 0700))
				}
			}
			restore("warm")
			t.Logf("actual_generation=%d data_packs=%d metadata_packs=%d table_entries=%d group_loss_cases=%d full_restores=4 strongest_m=%d common_group_tolerance=%d full_restore_group_tolerance=%d logical_bytes=%d/%d allocated_bytes=%d/%d cold_bytes=%d/%d", g.Seq, rep.Covered, len(g.Packs), len(baseTable), count, cfg.strongest().m, minTol, restoreTol, bl, al, ba, aa, bc, ac)
		})
	}
}
