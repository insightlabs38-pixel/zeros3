package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type coldCost5128 struct {
	warm, cold                int64
	warmCalls, coldCalls, bad int
}

func (c *coldCost5128) plus(x coldCost5128) {
	c.warm += x.warm
	c.cold += x.cold
	c.warmCalls += x.warmCalls
	c.coldCalls += x.coldCalls
	c.bad += x.bad
}
func coldSrc5128(src protSource, cold []string) bool {
	for _, p := range cold {
		if strings.HasPrefix(src.f.Name(), p+string(os.PathSeparator)) {
			return true
		}
	}
	return false
}

// Test-only actual source slice verification, with the same bytes and
// incumbent digest checks. Warm-only and cold-only are independent passes.
func coldSlice5128(r *protReader, j, row int, cold []string, pass int, st *coldCost5128) []byte {
	lo, hi := r.g.span(j, row)
	if r.sums[j] == nil || lo == hi {
		return nil
	}
	b := make([]byte, hi-lo)
	for _, src := range r.src[j] {
		isCold := coldSrc5128(src, cold)
		if pass == 0 && isCold || pass == 1 && !isCold {
			continue
		}
		if _, e := src.f.ReadAt(b, src.off+lo); e == nil {
			if isCold {
				st.cold += int64(len(b))
				st.coldCalls++
			} else {
				st.warm += int64(len(b))
				st.warmCalls++
			}
			if sha256.Sum256(b) == r.sums[j][row] {
				return b
			}
		}
		st.bad++
	}
	return nil
}
func coldRow5128(r *protReader, row int, need []int, cold []string, warmFirst bool, st *coldCost5128) (map[int][]byte, error) {
	out := map[int][]byte{}
	var lost []int
	triedWarm, triedCold := map[int]bool{}, map[int]bool{}
	get := func(j int, pass int) []byte {
		if pass < 0 {
			if triedWarm[j] || triedCold[j] {
				return nil
			}
			triedWarm[j], triedCold[j] = true, true
		}
		if pass == 0 {
			if triedWarm[j] {
				return nil
			}
			triedWarm[j] = true
		}
		if pass == 1 {
			if triedCold[j] {
				return nil
			}
			triedCold[j] = true
		}
		return coldSlice5128(r, j, row, cold, pass, st)
	}
	first := -1
	if warmFirst {
		first = 0
	}
	for _, j := range need {
		if lo, hi := r.g.span(j, row); lo == hi {
			continue
		}
		if b := get(j, first); b != nil {
			out[j] = b
		} else {
			lost = append(lost, j)
		}
	}
	if len(lost) == 0 {
		return out, nil
	}
	var use []int
	var got [][]byte
	have := map[int]bool{}
	add := func(j int, b []byte, ok bool) {
		if ok && !have[j] {
			have[j] = true
			use = append(use, j)
			got = append(got, b)
		}
	}
	// Current stock index order, or all proven warm before cold helpers. A zero
	// tail is known from the exact geometry, not inferred from a missing file.
	for j := 0; j < r.g.k+r.g.m && len(use) < r.g.k; j++ {
		b, ok := out[j]
		if lo, hi := r.g.span(j, row); lo == hi {
			ok = true
		}
		if !ok {
			b = get(j, first)
			ok = b != nil
		}
		add(j, b, ok)
	}
	if warmFirst && len(use) < r.g.k {
		for j := 0; j < r.g.k+r.g.m && len(use) < r.g.k; j++ {
			if have[j] {
				continue
			}
			b := get(j, 1)
			if b != nil {
				add(j, b, true)
				if slices.Contains(lost, j) {
					out[j] = b
				}
			}
		}
	}
	lost = slices.DeleteFunc(lost, func(j int) bool { _, ok := out[j]; return ok })
	if len(lost) == 0 {
		return out, nil
	}
	if len(use) < r.g.k {
		return nil, fmt.Errorf("not enough proven columns")
	}
	inv, e := protDecoder(r.g.k, use)
	if e != nil {
		return nil, e
	}
	lo, hi := r.g.span(0, row)
	for _, j := range lost {
		v := make([]byte, hi-lo)
		for t := range use {
			protMulAdd(v, got[t], inv[j][t])
		}
		a, b := r.g.span(j, row)
		v = v[:b-a]
		if r.sums[j] != nil && sha256.Sum256(v) != r.sums[j][row] {
			return nil, fmt.Errorf("rebuilt column digest differs")
		}
		out[j] = v
	}
	return out, nil
}
func TestCurrentColdDomainPreference5128(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := os.Getenv("ZS_ROOT5128")
	goRoot := os.Getenv("ZS_GO_ROOT")
	var inv []struct {
		Name   string
		Bytes  int
		SHA256 string
	}
	b, e := os.ReadFile(filepath.Join(root, "studies/5061/out/source.json"))
	must(e)
	must(json.Unmarshal(b, &inv))
	var corpora [][]byte
	for _, name := range []string{"cmd/compile/internal/ssa/opGen.go", "cmd/compile/internal/ssa/rewrite386.go", "cmd/compile/internal/ssa/_gen/simdAMD64ops.go"} {
		var v []byte
		for _, p := range inv {
			if p.Name == name {
				v, e = os.ReadFile(filepath.Join(goRoot, "src", name))
				must(e)
				h := sha256.Sum256(v)
				if len(v) != p.Bytes || hex.EncodeToString(h[:]) != p.SHA256 {
					t.Fatal(name)
				}
				break
			}
		}
		if len(v) == 0 {
			t.Fatal(name)
		}
		corpora = append(corpora, v)
	}
	// Actual ordinary native packs, not synthetic erasure data. Distinct
	// verified source slices; the pack writer and set encoder are incumbent.
	storeDir := t.TempDir()
	store, e := OpenStore(storeDir)
	must(e)
	defer store.Close()
	sink := store.newPackSink(4 << 20)
	defer sink.Abort()
	seen := map[[32]byte]bool{}
	for _, b := range corpora {
		for off := 0; off < len(b); off += 32 << 10 {
			z := b[off:min(len(b), off+32<<10)]
			sum := sha256.Sum256(z)
			if seen[sum] {
				continue
			}
			seen[sum] = true
			must(sink.Put(sum, z))
		}
	}
	must(sink.Flush())
	packs, e := listPackInventory(storeDir, store.formatSnapshot().StoreFormatVersion)
	must(e)
	if len(packs) == 0 {
		t.Fatal("no actual pack")
	}
	testedPacks, totalExact, totalRefused := 0, 0, 0
	var totalStockCold int64
	for pi, pf := range packs {
		raw, e := os.ReadFile(pf.path)
		must(e)
		if len(raw) < 128<<10 {
			continue
		}
		testedPacks++
		id := strings.TrimSuffix(filepath.Base(pf.path), packFileSuffix)
		for shape, groups := range [][]string{{"a", "b", "c", "d", "e", "f"}, {"a", "a", "b", "c", "d", "e"}} {
			places := &protPlaces{all: []protPlace{{dir: t.TempDir(), local: true}}}
			var cold []string
			for i, g := range groups {
				d := t.TempDir()
				places.all = append(places.all, protPlace{dir: d, group: g})
				must(os.MkdirAll(filepath.Join(d, "tmp"), 0700))
				if i >= 4 {
					cold = append(cold, d)
				}
			}
			geom := protGeom{k: 4, m: 2, slice: protDefaultSlice, size: int64(len(raw))}
			if !geom.valid() {
				t.Fatal("actual geometry")
			}
			var st protEncodeStats
			must(protEncodePack(pf.path, id, geom, false, places, nil, nil, &st, map[int]bool{}))
			sets, e := scanProtSets(places)
			must(e)
			if len(sets[id]) != 1 {
				t.Fatal("set count", len(sets[id]))
			}
			ps := sets[id][0]
			if !ps.complete(geom, places, false) {
				t.Fatal("incomplete native set")
			}
			// Directory groups are modeled local failure domains, never independent devices.
			loss := [][]string{nil, {"a"}, {"b"}, {"e"}, {"a", "b"}, {"c", "d"}, {"d", "e"}, {"a", "b", "c"}}
			for c, failed := range loss {
				sub := *ps
				sub.files = nil
				for _, f := range ps.files {
					if !slices.Contains(failed, places.all[f.place].group) {
						sub.files = append(sub.files, f)
					}
				}
				if len(sub.files) == 0 {
					continue
				}
				for _, presentPack := range []bool{false, true} {
					pack := ""
					if presentPack {
						pack = pf.path
					}
					stock, e := openProtSet(&sub, places, pack)
					must(e)
					ref, e := openProtSet(&sub, places, pack)
					must(e)
					alt, e := openProtSet(&sub, places, pack)
					must(e)
					var sc, ac coldCost5128
					var checked, refused int
					for row := 0; row < geom.slices(0); row++ {
						for _, need := range [][]int{{row % 4}, {0, 1, 2, 3}} {
							a, ae := stock.row(row, need)
							var cost coldCost5128
							b, be := coldRow5128(ref, row, need, cold, false, &cost)
							sc.plus(cost)
							var cc coldCost5128
							d, de := coldRow5128(alt, row, need, cold, true, &cc)
							ac.plus(cc)
							if (ae == nil) != (be == nil) || (ae == nil) != (de == nil) {
								t.Fatal("different intact-column result", pi, shape, c, presentPack, row, need, ae, be, de)
							}
							if ae != nil {
								refused++
								continue
							}
							for _, j := range need {
								lo, hi := geom.span(j, row)
								pos := int64(j)*geom.colLen() + lo
								if lo == hi {
									continue
								}
								w := raw[pos : pos+hi-lo]
								if !bytes.Equal(a[j], w) || !bytes.Equal(b[j], w) || !bytes.Equal(d[j], w) {
									t.Fatal("exact native protected bytes", pi, shape, c, row, j)
								}
							}
							checked++
						}
					}
					totalExact += checked
					totalRefused += refused
					totalStockCold += sc.cold
					if stock.read != sc.warm+sc.cold {
						t.Fatal("incumbent source accounting", stock.read, sc)
					}
					stock.close()
					ref.close()
					alt.close()
					t.Logf("pack=%d geometry=%d scenario=%d failed=%v original_available=%t pack_bytes=%d exact_requests=%d refused=%d stock_warm=%d stock_cold=%d candidate_warm=%d candidate_cold=%d stock_calls=%d/%d candidate_calls=%d/%d", pi, shape, c, failed, presentPack, len(raw), checked, refused, sc.warm, sc.cold, ac.warm, ac.cold, sc.warmCalls, sc.coldCalls, ac.warmCalls, ac.coldCalls)
				}
			}
		}
	}
	if testedPacks == 0 || totalExact == 0 || totalRefused == 0 || totalStockCold == 0 {
		t.Fatal("incomplete actual controls", testedPacks, totalExact, totalRefused, totalStockCold)
	}

}
