package main

// Exact owner test helper declarations extracted from zeros3_df88_test.go.
import (
	"bytes"
	"encoding/hex"
	"maps"
	"math"
	"slices"
	"strings"
	"testing"
)

func TestDF88WholeDamageBetweenReads(t *testing.T) {
	g1CDCSpecific(t, "corruption")
	old := wholePlanRefs
	t.Cleanup(func() { wholePlanRefs = old })
	forEachLayout(t, func(t *testing.T) {
		for _, b := range df87Budgets {
			for _, run := range []struct {
				w    string
				refs int
			}{{"1", 1 << 18}, {"1", 1}, {"4", 1 << 18}, {"4", 1}} { // one plan, or windows of one group
				w := run.w
				wholePlanRefs = run.refs
				s := df87Fixture(t)
				rr := df87Scan(t, s)
				uuids := slices.Sorted(maps.Keys(rr.manifests))
				bad := make([]bool, rr.tbl.len())
				var ms []wholeMember
				var refBuf []uint32
				for k, id := range uuids {
					var found []VerifyIssue
					ms = s.wholeCollect(&rr, bad, id, k, &refBuf, &found, ms)
				}
				p := planWhole(rr.tbl, ms, s.wholeOrder(rr.tbl, ms), b)
				first := make([]int32, len(ms))
				for j := range first {
					first[j] = math.MaxInt32
				}
				for q, j := range p.seqM {
					first[j] = min(first[j], p.seqR[q])
				}
				order := slices.Sorted(slices.Values(first))
				at := order[len(order)/2] // the damage lands just before this read is issued
				hookNo := len(uuids) - len(ms) + len(order)/2
				// the chunk with references both before and after the damage, else the most shared
				refsOf := map[uint32]int{}
				for _, c := range p.reads {
					refsOf[c] += 0
				}
				for q := range p.seqM {
					refsOf[p.reads[p.seqR[q]]]++
				}
				victim, score := uint32(0), -1
				for c, n := range refsOf {
					before, after := false, false
					for q := range p.seqM {
						if r := p.seqR[q]; p.reads[r] == c {
							before, after = before || r < at, after || r >= at
						}
					}
					sc := n
					if before && after {
						sc += 1 << 20
					}
					if !after {
						sc = -1
					}
					if sc > score || sc == score && c < victim {
						victim, score = c, sc
					}
				}
				want, namers := map[string]bool{}, map[string]bool{}
				for q, j := range p.seqM {
					if r := p.seqR[q]; p.reads[r] == victim {
						namers["manifest "+uuids[ms[j].k]] = true
						if r >= at {
							want["manifest "+uuids[ms[j].k]] = true
						}
					}
				}
				n := 0
				testHook = func(point string) {
					if point == hookVerifyWholeObj {
						if n == hookNo {
							corruptChunkAnyLayout(t, s, rr.tbl.keys[victim])
						}
						n++
					}
				}
				got := map[string]bool{}
				for _, iss := range df87Whole(s, &rr, b, w, t) {
					if !strings.Contains(iss.Detail, hex.EncodeToString(rr.tbl.keys[victim][:])) {
						t.Fatalf("unexpected finding %+v", iss)
					}
					got[iss.Subject] = true
				}
				testHook = nil
				if n != len(uuids) {
					t.Fatalf("hook fired %d times for %d manifests", n, len(uuids))
				}
				for m := range want {
					if !got[m] {
						t.Fatalf("budget %d workers %s: %s reads the damaged chunk after the damage but did not report it", b, w, m)
					}
				}
				for m := range got {
					if !namers[m] || w == "1" && !want[m] {
						t.Fatalf("budget %d workers %s: %s reported without a read after the damage", b, w, m)
					}
				}
				if len(want) == 0 || w == "1" && len(want) != len(got) {
					t.Fatalf("budget %d workers %s: want %v got %v", b, w, want, got)
				}
			}
		}
	})
}

func TestDF88WholeWindowsEqualOnePlan(t *testing.T) {
	g1CDCSpecific(t, "corruption")
	forEachLayout(t, func(t *testing.T) {
		s := df87Fixture(t)
		rr := df87Scan(t, s)
		ids := slices.Sorted(maps.Keys(rr.manifests))
		var multi []string
		count := map[[32]byte]int{}
		for _, id := range ids {
			m := rr.manifests[id]
			if len(m.ends) >= 4 {
				multi = append(multi, id)
			}
			for i := range len(m.ends) {
				count[[32]byte(m.sums[i*32:i*32+32])]++
			}
		}
		if len(multi) < 2 {
			t.Fatalf("only %d manifests of 4+ chunks", len(multi))
		}
		for i, id := range multi[:2] {
			m := *rr.manifests[id]
			if i == 0 {
				m.total++
			} else {
				m.objSHA = strings.Repeat("cd", 32)
			}
			rr.manifests[id] = &m
		}
		var victim [32]byte
		for sum, n := range count {
			if n > count[victim] || n == count[victim] && bytes.Compare(sum[:], victim[:]) < 0 {
				victim = sum
			}
		}
		corruptChunkAnyLayout(t, s, victim)
		want := df87Fmt(df87WholeIncumbent(s, &rr))
		if strings.Count(want, "\n") < 3 {
			t.Fatalf("the incumbent found too little: %s", want)
		}
		old := wholePlanRefs
		t.Cleanup(func() { wholePlanRefs = old })
		for _, refs := range []int{1, 7, 1 << 18} {
			wholePlanRefs = refs
			for _, b := range df87Budgets {
				for _, w := range []string{"1", "4"} {
					if got := df87Fmt(df87Whole(s, &rr, b, w, t)); got != want {
						t.Fatalf("window %d budget %d workers %s:\n got %s\nwant %s", refs, b, w, got, want)
					}
				}
			}
		}
	})
}
