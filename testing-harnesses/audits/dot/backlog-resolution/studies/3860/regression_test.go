package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"
)

func TestBacklogProtectionStableSkew3860(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	src, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	type item struct {
		Info packInfo
		Raw  []byte
	}
	var items []item
	at := 0
	for i := 0; i < 96; i++ {
		n := 2 + i%2
		b, e := s.newPackBuilder(tierHot, nil, n)
		must(e)
		for j := 0; j < n; j++ {
			body := src[at : at+(32<<10)]
			at += 32 << 10
			b.Add(sha256.Sum256(body), body)
		}
		p, entries, e := b.Finish()
		must(e)
		info, e := s.publishPackExact(tierHot, p, entries, &b.sum)
		must(e)
		raw, e := os.ReadFile(info.path)
		must(e)
		items = append(items, item{info, raw})
	}
	for _, top := range []struct {
		name    string
		n, k, m int
		paired  bool
	}{{"seven", 7, 2, 1, false}, {"nineteen", 19, 4, 2, false}, {"paired", 24, 6, 3, true}} {
		baseline := map[string]map[int][32]byte{}
		baseTolerance := map[string]int{}
		stockWorst := 0.0
		for _, mode := range []string{"stock", "native-hash"} {
			root := t.TempDir()
			p := &protPlaces{all: []protPlace{{dir: filepath.Join(root, "local"), local: true}}}
			for i := 0; i < top.n; i++ {
				group := i
				if top.paired {
					group = i / 2
				}
				digest := sha256.Sum256([]byte(fmt.Sprintf("native-domain-%02d", i)))
				var domainID [16]byte
				copy(domainID[:], digest[:16])
				p.all = append(p.all, protPlace{dir: filepath.Join(root, fmt.Sprintf("domain-%02d", i)), group: fmt.Sprint(group), domainID: domainID, identified: true})
			}
			for _, d := range p.all {
				must(os.MkdirAll(filepath.Join(d.dir, "tmp"), 0755))
			}
			touched := map[int]bool{}
			var st protEncodeStats
			start := time.Now()
			for _, x := range items {
				g := protGeom{k: top.k, m: top.m, slice: protPage, size: x.Info.size}
				if !g.valid() {
					t.Fatal("geometry")
				}
				ps := &protSet{id: x.Info.id, k: g.k, m: g.m, slice: g.slice}
				if mode == "stock" {
					must(protEncodePackStock3803(x.Info.path, x.Info.id, g, false, p, ps, nil, &st, touched))
				} else {
					must(protEncodePack(x.Info.path, x.Info.id, g, false, p, ps, nil, &st, touched))
				}
			}
			for i := range touched {
				must(syncDir(p.all[i].dir))
			}
			encoded := time.Since(start)
			sets, e := scanProtSets(p)
			must(e)
			if len(sets) != len(items) {
				t.Fatal("actual protected set count", len(sets))
			}
			incidence := make([][]int64, top.n+1)
			for i := range incidence {
				incidence[i] = make([]int64, top.n+1)
			}
			var recovered, read, missed int64
			var pairs int
			for _, x := range items {
				ss := sets[x.Info.id]
				if len(ss) != 1 {
					t.Fatal("set identity")
				}
				ps := ss[0]
				g := protGeom{k: top.k, m: top.m, slice: protPage, size: x.Info.size}
				if !ps.complete(g, p, false) {
					t.Fatal("incomplete set")
				}
				have := ps.columns(g, p)
				tol := ps.spread(have, p)
				if mode == "stock" {
					baseTolerance[x.Info.id] = tol
					baseline[x.Info.id] = map[int][32]byte{}
				} else if tol < baseTolerance[x.Info.id] {
					t.Fatal("tolerance worsened")
				}
				groups := map[string]bool{}
				for _, i := range have {
					a := ps.files[i]
					groups[p.all[a.place].group] = true
					path := filepath.Join(p.all[a.place].dir, a.name)
					must(protFileSound(path, a))
					raw, e := os.ReadFile(path)
					must(e)
					h := sha256.Sum256(raw)
					if mode == "stock" {
						baseline[x.Info.id][a.first] = h
					} else if baseline[x.Info.id][a.first] != h {
						t.Fatal("column bytes differ", x.Info.id, a.first)
					}
					for _, j := range have {
						b := ps.files[j]
						if a.place != b.place {
							incidence[a.place][b.place] += b.size
						}
					}
				}
				for group := range groups {
					copySet := *ps
					copySet.files = slices.DeleteFunc(slices.Clone(ps.files), func(z protFile) bool { return p.all[z.place].group == group })
					r, e := openProtSet(&copySet, p, "")
					must(e)
					body := make([]byte, g.size)
					n, e := r.ReadAt(body, 0)
					must(e)
					if n != len(body) || !bytes.Equal(body, x.Raw) {
						r.close()
						t.Fatal("native degraded exact", group, x.Info.id)
					}
					recovered += int64(n)
					read += r.read
					missed += int64(r.missed)
					pairs++
					r.close()
				}
			}
			worst := 0.0
			for a := 1; a <= top.n; a++ {
				var total, high int64
				for b := 1; b <= top.n; b++ {
					if a == b {
						continue
					}
					v := incidence[a][b]
					total += v
					high = max(high, v)
				}
				if total > 0 {
					worst = max(worst, float64(high)*float64(top.n-1)/float64(total))
				}
			}
			if mode == "stock" {
				stockWorst = worst
			} else if worst >= stockWorst {
				t.Fatal("actual weighted co-incidence no improvement", top.name, stockWorst, worst)
			}
			t.Logf("actual %s mode=%s packs=%d encodedBytes=%d encodedWall=%s allAffectedGroupRecovery=%d reconstructedBytes=%d logicalHelperRead=%d missingSlices=%d worstPotentialWeightedPairRatio=%.4f exact physical columns/group recovery", top.name, mode, len(items), st.Written, encoded, pairs, recovered, read, missed, worst)
		}
	}
}

func TestBacklogNativeVerifiedDomainPermutation3860(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	base := "/workspace/scratch/59970b1bf780"
	var inputs [][]byte
	for _, name := range []string{base + "/zs-pq-wide-mixed3731/cols128-rg16-dict.parquet", base + "/zs-training3780-a/91-16/state.safetensors", base + "/zs-chain3789-a/cut15.sqlite", base + "/zs-dot.xdz0Ui/toolchain/go/bin/go"} {
		v, e := os.ReadFile(name)
		must(e)
		inputs = append(inputs, v)
	}
	type pack struct {
		info packInfo
		body []byte
	}
	var packs []pack
	for i := range 12 {
		builder, e := s.newPackBuilder(tierHot, nil, 2)
		must(e)
		for j := range 2 {
			v := inputs[(i+j)%len(inputs)]
			off := (i*9973 + j*31337) % (len(v) - 32768)
			body := v[off : off+32768]
			builder.Add(sha256.Sum256(body), body)
		}
		p, ent, e := builder.Finish()
		must(e)
		info, e := s.publishPackExact(tierHot, p, ent, &builder.sum)
		must(e)
		raw, e := os.ReadFile(info.path)
		must(e)
		packs = append(packs, pack{info, raw})
	}
	idFor := func(i int) string { return fmt.Sprintf("%032x", i+1) }
	places := func(order []int) *protPlaces {
		root := t.TempDir()
		cfg := &protectConfig{K: 3, M: 2, Set: "stable3860"}
		for _, i := range order {
			path := filepath.Join(root, fmt.Sprintf("domain-%02d", i))
			dir := filepath.Join(path, protDomainSub)
			must(os.MkdirAll(dir, 0755))
			id, e := protDomainID(dir, idFor(i))
			must(e)
			if id != idFor(i) {
				t.Fatal("domain identity fixture")
			}
			must(os.MkdirAll(filepath.Join(dir, cfg.Set, "tmp"), 0755))
			cfg.Domains = append(cfg.Domains, protDomainConf{Path: path, ID: id, Group: fmt.Sprint(i / 2)})
		}
		p, e := openProtPlaces(root, cfg, false)
		must(e)
		if len(p.all) != len(order)+1 || len(p.missing) != 0 {
			t.Fatal("verified native places")
		}
		for i, j := range order {
			if !p.all[i+1].identified || hex.EncodeToString(p.all[i+1].domainID[:]) != idFor(j) {
				t.Fatal("verified identity carried")
			}
		}
		mp, e := protMetaPlaces(p, false)
		must(e)
		for i := range p.all {
			if mp.all[i].domainID != p.all[i].domainID || mp.all[i].identified != p.all[i].identified {
				t.Fatal("metadata identity carried")
			}
		}
		return p
	}
	type result struct {
		domain string
		sha    [32]byte
	}
	encode := func(x pack, order []int) (map[int]result, int) {
		p := places(order)
		defer p.close()
		g := protGeom{k: 3, m: 2, slice: protPage, size: x.info.size}
		ps := &protSet{id: x.info.id, k: g.k, m: g.m, slice: g.slice}
		touched := map[int]bool{}
		must(protEncodePack(x.info.path, x.info.id, g, false, p, ps, nil, &protEncodeStats{}, touched))
		for i := range touched {
			must(syncDir(p.all[i].dir))
		}
		sets, e := scanProtSets(p)
		must(e)
		if len(sets[x.info.id]) != 1 {
			t.Fatal("exact new set")
		}
		ps = sets[x.info.id][0]
		have := ps.columns(g, p)
		if !ps.complete(g, p, false) {
			t.Fatal("complete")
		}
		out := map[int]result{}
		groups := map[string]bool{}
		for j, i := range have {
			f := ps.files[i]
			d := p.all[f.place]
			name := filepath.Join(d.dir, f.name)
			must(protFileSound(name, f))
			v, e := os.ReadFile(name)
			must(e)
			out[j] = result{hex.EncodeToString(d.domainID[:]), sha256.Sum256(v)}
			groups[d.group] = true
		}
		for group := range groups {
			q := *ps
			q.files = slices.DeleteFunc(slices.Clone(ps.files), func(v protFile) bool { return p.all[v.place].group == group })
			r, e := openProtSet(&q, p, "")
			must(e)
			body := make([]byte, g.size)
			n, e := r.ReadAt(body, 0)
			must(e)
			r.close()
			if n != len(body) || !bytes.Equal(body, x.body) {
				t.Fatal("actual degraded recovery")
			}
		}
		return out, ps.spread(have, p)
	}
	order := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	reverse := slices.Clone(order)
	slices.Reverse(reverse)
	for _, x := range packs {
		a, tol := encode(x, order)
		b, other := encode(x, reverse)
		if !reflect.DeepEqual(a, b) || tol != other {
			t.Fatal("native physical permutation")
		}
		used := map[string]bool{}
		for _, v := range a {
			used[v.domain] = true
		}
		unused := -1
		for _, i := range order {
			if !used[idFor(i)] {
				unused = i
				break
			}
		}
		if unused < 0 {
			t.Fatal("nonvacuous unused domain")
		}
		subset := slices.DeleteFunc(slices.Clone(reverse), func(i int) bool { return i == unused })
		c, other := encode(x, subset)
		if !reflect.DeepEqual(a, c) || tol != other {
			t.Fatal("unused domain removal")
		}
		chosen := -1
		for _, i := range order {
			if used[idFor(i)] {
				chosen = i
				break
			}
		}
		if chosen < 0 {
			t.Fatal("nonvacuous selected domain")
		}
		d, other := encode(x, slices.DeleteFunc(slices.Clone(order), func(i int) bool { return i == chosen }))
		if other < tol {
			t.Fatal("selected removal tolerance")
		}
		for j, v := range d {
			if a[j].sha != v.sha {
				t.Fatal("selected removal column content")
			}
		}
	}
	t.Logf("actual physical packs=%d, 11 paired verified domains, topology permutation and per-pack unused removal zero assignment changes; selected removal exact column/recovery", len(packs))
}
