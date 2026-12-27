package main

import (
	"crypto/sha256"
	"fmt"
	"math"
	"math/bits"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestBacklogNativeArchiveSelection2426(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
		t.Fatal("owner")
	}
	dir := t.TempDir()
	s, e := OpenStore(filepath.Join(dir, "source"))
	must(e)
	defer s.Close()
	create := func(body []byte) *FileTreeRoot {
		r, e := s.FileTreeCreate()
		must(e)
		w, e := s.FileTreeOpen(r.Tree, r.Gen)
		must(e)
		f, e := w.OpenFile("/body", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0644)
		must(e)
		n, e := f.WriteAt(body, 0)
		must(e)
		if n != len(body) {
			t.Fatal("write")
		}
		must(f.Close())
		r, e = w.Commit()
		must(e)
		must(w.Close())
		return r
	}
	edit := func(r *FileTreeRoot, at int, body []byte) *FileTreeRoot {
		w, e := s.FileTreeOpen(r.Tree, r.Gen)
		must(e)
		f, e := w.OpenFile("/body", os.O_WRONLY, 0644)
		must(e)
		n, e := f.WriteAt(body, int64(at))
		must(e)
		if n != len(body) {
			t.Fatal("edit")
		}
		must(f.Close())
		r, e = w.Commit()
		must(e)
		must(w.Close())
		return r
	}
	a0, b0, c0 := create(raw[:512<<10]), create(raw[1<<20:(1<<20)+(512<<10)]), create(raw[2<<20:(2<<20)+(512<<10)])
	a1 := edit(a0, 4096, raw[3<<20:(3<<20)+8192])
	a2 := edit(a1, 65536, raw[4<<20:(4<<20)+8192])
	b1 := edit(b0, 131072, raw[5<<20:(5<<20)+8192])
	c1 := edit(c0, 262144, raw[6<<20:(6<<20)+8192])
	roots := func(rs ...*FileTreeRoot) []archiveRoot {
		var out []archiveRoot
		for _, r := range rs {
			out = append(out, archiveRoot{Kind: "tree", ID: r.Tree, Generation: r.Gen})
		}
		return out
	}
	type archive struct {
		name, path, id     string
		deps               []string
		logical, allocated int64
		mask, need         uint64
	}
	var as []archive
	wanted := []*FileTreeRoot{a2, b1, c1}
	write := func(name string, baseFiles []string, rs ...*FileTreeRoot) {
		var base *Store
		if len(baseFiles) > 0 {
			var e error
			base, e = openBundles(baseFiles, false)
			must(e)
			defer closeBundles(base)
		}
		path := filepath.Join(dir, name+".tar")
		f, e := os.Create(path)
		must(e)
		st, e := writeArchive(s, base, roots(rs...), f, archiveOptions{codec: archRaw, workers: 2})
		must(e)
		must(f.Close())
		fi, e := os.Stat(path)
		must(e)
		var mask uint64
		for i, r := range wanted {
			for _, ar := range st.Roots {
				if ar.Kind == "tree" && ar.ID == r.Tree && ar.Generation == r.Gen {
					mask |= 1 << i
				}
			}
		}
		// Verify actual per-archive catalog and its digest-proven root record,
		// with only its stated input closure open.
		files := append(append([]string(nil), baseFiles...), path)
		view, e := openBundles(files, false)
		must(e)
		for i, r := range wanted {
			if mask&(1<<i) != 0 {
				got, e := view.FileTreeRootAt(r.Tree, r.Gen)
				must(e)
				if got.commit != r.commit {
					t.Fatal("actual source commitment")
				}
			}
		}
		closeBundles(view)
		as = append(as, archive{name: name, path: path, id: st.ID, deps: st.Bases, logical: fi.Size(), allocated: allocatedBytes(path), mask: mask})
		t.Logf("source=%s id=%s actual_bytes=%d alloc=%d deps=%v roots=%03b records=%d external=%d", name, st.ID, fi.Size(), allocatedBytes(path), st.Bases, mask, st.Records, st.External)
	}
	write("base", nil, a0, b0, c0)
	write("inc-a", []string{as[0].path}, a1)
	write("inc-ab", []string{as[0].path, as[1].path}, a2, b1)
	write("inc-c", []string{as[0].path}, c1)
	write("full-ab", nil, a2, b1)
	write("full-c", nil, c1)
	write("full-b", nil, b1)
	if len(as[1].deps) == 0 || len(as[2].deps) == 0 || len(as[3].deps) == 0 {
		t.Fatal("real dependent sources")
	}
	for i := range as {
		for _, id := range as[i].deps {
			j := slices.IndexFunc(as, func(x archive) bool { return x.id == id })
			if j < 0 || j >= i {
				t.Fatal("exact native dependency", id)
			}
			as[i].need |= 1 << j
		}
	}
	all := uint64(1<<len(as)) - 1
	closure := func(mask uint64) uint64 {
		for {
			old := mask
			for i, x := range as {
				if mask&(1<<i) != 0 {
					mask |= x.need
				}
			}
			if old == mask {
				return mask
			}
		}
	}
	covered := func(mask uint64) uint64 {
		var out uint64
		for i, x := range as {
			if mask&(1<<i) != 0 {
				out |= x.mask
			}
		}
		return out
	}
	cost := func(mask uint64, activation int64) int64 {
		var n int64
		for i, x := range as {
			if mask&(1<<i) != 0 {
				n += x.logical + activation
			}
		}
		return n
	}
	names := func(mask uint64) []string {
		var out []string
		for i, x := range as {
			if mask&(1<<i) != 0 {
				out = append(out, x.name)
			}
		}
		return out
	}
	exact := func(available uint64, budget, activation int64) uint64 {
		var best uint64
		for m := uint64(1); m <= all; m++ {
			if m&^available != 0 || closure(m) != m || cost(m, activation) > budget {
				continue
			}
			a, b := bits.OnesCount64(covered(m)), bits.OnesCount64(covered(best))
			if a > b || a == b && cost(m, activation) < cost(best, activation) {
				best = m
			}
		}
		return best
	}
	greedy := func(available uint64, budget, activation int64, naive bool) uint64 {
		var chosen uint64
		for {
			pick := chosen
			score := -1.0
			for i := range as {
				if available&(1<<i) == 0 || chosen&(1<<i) != 0 {
					continue
				}
				m := chosen | 1<<i
				if !naive {
					m = closure(m)
				}
				if m&^available != 0 || cost(m, activation) > budget {
					continue
				}
				gain := bits.OnesCount64(covered(m) &^ covered(chosen))
				if gain == 0 {
					continue
				}
				price := cost(m, activation) - cost(chosen, activation)
				sc := float64(gain) / float64(max(int64(1), price))
				if sc > score {
					score, pick = sc, m
				}
			}
			if chosen == pick {
				return chosen
			}
			chosen = pick
		}
	}
	plan := &RecoveryPlan{Format: recoveryFormat, Version: recoveryVersion, Store: s.formatSnapshot().StoreID, Taken: time.Now().UTC()}
	for _, r := range wanted {
		plan.Roots = append(plan.Roots, RecoveryRoot{Kind: "tree", ID: r.Tree, Generation: r.Gen, Commitment: fmt.Sprintf("%x", r.commit)})
	}
	doc, e := plan.seal()
	must(e)
	planFile := filepath.Join(dir, "select.plan")
	must(os.WriteFile(planFile, doc, 0600))
	nativePlan, e := readRecoveryPlan(planFile)
	must(e)
	proved := map[uint64]bool{}
	verify := func(chosen uint64) {
		if chosen == 0 || proved[chosen] {
			return
		}
		proved[chosen] = true
		var files []string
		for i, x := range as {
			if chosen&(1<<i) != 0 {
				files = append(files, x.path)
			}
		}
		v, e := openBundles(files, false)
		must(e)
		defer closeBundles(v)
		dest, e := OpenStore(t.TempDir())
		must(e)
		defer dest.Close()
		var selectRoots []archiveRoot
		for i, r := range wanted {
			if covered(chosen)&(1<<i) == 0 {
				continue
			}
			ar, e := v.FileTreeRootAt(r.Tree, r.Gen)
			must(e)
			if ar.commit != r.commit {
				t.Fatal("selected native root proof")
			}
			selectRoots = append(selectRoots, roots(r)...)
		}
		_, e = dest.importArchives(v, selectRoots)
		must(e)
		for i, r := range wanted {
			if covered(chosen)&(1<<i) == 0 {
				continue
			}
			x, e := dest.FileTreeRootAt(r.Tree, r.Gen)
			must(e)
			if x.commit != r.commit {
				t.Fatal("independent restored root")
			}
		}
		vr, e := dest.Verify(true)
		must(e)
		if !vr.OK() {
			t.Fatal(vr.Issues)
		}
	}
	for _, avail := range []uint64{all, all &^ 1, all &^ (1 << 4)} {
		for _, activation := range []int64{0, 256 << 10} {
			maxCost := cost(avail, activation)
			for k := 1; k <= 8; k++ {
				budget := maxCost * int64(k) / 8
				best := exact(avail, budget, activation)
				var input []string
				for j, x := range as {
					if avail&(1<<j) != 0 {
						input = append(input, x.path)
					}
				}
				native, e := recoverySelect(nativePlan, input, budget, activation)
				must(e)
				if !native.Exact || native.Mode != "catalog-only" || len(native.Covered) != bits.OnesCount64(covered(best)) || native.Cost != cost(best, activation) {
					t.Fatal("native exact frontier", native, best)
				}
				// Reverse order and duplicate file identity cannot change deterministic result.
				slices.Reverse(input)
				input = append(input, input[0])
				other, e := recoverySelect(nativePlan, input, budget, activation)
				must(e)
				if !slices.Equal(native.IDs, other.IDs) || native.Cost != other.Cost {
					t.Fatal("input order changed selection")
				}

				g := greedy(avail, budget, activation, false)
				n := greedy(avail, budget, activation, true)
				if bits.OnesCount64(covered(g)) > bits.OnesCount64(covered(best)) {
					t.Fatal("oracle")
				}
				if closure(g) != g || g&^avail != 0 || cost(g, activation) > budget {
					t.Fatal("valid greedy")
				}
				verify(best)
				t.Logf("available=%07b activation=%d budget=%d exact=%v exact_roots=%d exact_cost=%d greedy=%v greedy_roots=%d actual_cost=%d naive=%v naive_roots=%d naive_price=%d true_closure_price=%d feasible=%v", avail, activation, budget, names(best), bits.OnesCount64(covered(best)), cost(best, activation), names(g), bits.OnesCount64(covered(g)), cost(g, activation), names(n), bits.OnesCount64(covered(n)), cost(n, activation), cost(closure(n), activation), closure(n)&^avail == 0 && cost(closure(n), activation) <= budget)
			}
			// Minimum cost complete selection across actual source availability.
			low := int64(math.MaxInt64)
			for m := uint64(1); m <= all; m++ {
				if m&^avail == 0 && closure(m) == m && bits.OnesCount64(covered(m)) == len(wanted) {
					low = min(low, cost(m, activation))
				}
			}
			if low < math.MaxInt64 {
				m := exact(avail, low, activation)
				if covered(m) != 7 {
					t.Fatal("exact minimum complete")
				}
				verify(m)
				t.Logf("minimum_complete available=%07b activation=%d cost=%d sources=%v", avail, activation, low, names(m))
			}
		}
	}
	// More than the exhaustive work envelope: all candidates remain eligible, status is explicitly heuristic.
	var larger []string
	for _, x := range as {
		larger = append(larger, x.path)
	}
	for i := range 20 {
		r := create(raw[(7<<20)+i*(16384) : (7<<20)+(i+1)*16384])
		name := filepath.Join(dir, fmt.Sprintf("extra%d.tar", i))
		f, e := os.Create(name)
		must(e)
		_, e = writeArchive(s, nil, roots(r), f, archiveOptions{codec: archRaw, workers: 1})
		must(e)
		must(f.Close())
		larger = append(larger, name)
	}
	large, e := recoverySelect(nativePlan, larger, cost(all, 0), 0)
	must(e)
	if large.Exact || len(large.Covered) != len(wanted) || large.Cost > cost(all, 0) {
		t.Fatal("large fallback", large)
	}
	if _, e = recoverySelect(nativePlan, larger, -1, 0); e == nil {
		t.Fatal("negative budget")
	}
	if _, e = recoverySelect(nativePlan, larger, math.MaxInt64, math.MaxInt64); e == nil {
		t.Fatal("cost overflow")
	}
	// Valid CLI invokes the same explicit catalog-only selector (no destination writes).
	runRecoveryCmd(append([]string{"select", "-plan", planFile, "-budget-bytes", fmt.Sprint(cost(all, 0))}, larger...))
	t.Logf("native exact scenarios=48, large candidates=%d large covered=%d large cost=%d", len(larger), len(large.Covered), large.Cost)
	t.Logf("independent_exact_restores=%d", len(proved))
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
