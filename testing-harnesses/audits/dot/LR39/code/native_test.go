package main

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func lr39Pure(t *testing.T, l *authLab) *rgGraph {
	p := df24Policy(OptimizePolicy{Profile: "archive", Algorithm: "local", Discovery: "region"})
	p = df24NoCache(p)
	p.ReadWeight, p.WholeWeight, p.MigrationWeight, p.SurvivorWeight = 0, 0, 0, 0
	g := df24Graph(t, l.s, p)
	g.pol.ReadWeight, g.pol.WholeWeight, g.pol.MigrationWeight, g.pol.SurvivorWeight = 0, 0, 0, 0
	g.pol.JointPlacement = false
	g.partition()
	return g
}
func lr39CandidatePanel(t *testing.T, l *authLab, family, deck string, checkPublish bool) {
	g := lr39Pure(t, l)
	initial := g.currentSel()
	e := newRGEval(g, initial)
	greedy := newRGEval(g, initial)
	before := e.bytes
	cnt, qualified, mono, signedOnly, conflict, over, positive, keep, rollback, alts, Stable, multi, shared, opt, touch, oracle := 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0
	var scan, trans, capWins int64
	var anchored, pins int
	for _, part := range g.parts {
		greedy.jointMoves(part, 32768)
		x := lr39ExtractDeck(e, part, deck)
		cnt += len(x.choices)
		alts += x.allowed
		Stable += x.stable
		multi += x.multichoice
		shared += x.oldShared
		anchored += x.anchored
		pins += x.pinTerms
		opt += x.optVisits
		touch += x.touchVisits
		if len(x.choices) == 0 {
			continue
		}
		a, err := x.p.solve(true, 32768)
		b, be := x.p.solve(false, 32768)
		if errors.Is(err, lr39Parity) {
			conflict++
			continue
		}
		if errors.Is(err, lr39Work) {
			over++
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		if be == nil {
			mono++
			if b.delta != a.delta {
				t.Fatal("different exact objectives", a, b)
			}
		} else if errors.Is(be, lr39Parity) {
			signedOnly++
		} else if !errors.Is(be, lr39Work) {
			t.Fatal(be)
		}
		qualified++
		scan += a.scans
		if len(x.choices) <= 10 && oracle < 40 {
			check := newRGEval(g, e.sel)
			baseBytes := check.bytes
			baseCost := x.p.cost(make([]bool, len(x.choices)))
			minBytes := int64(math.MaxInt64)
			sel := make([]bool, len(x.choices))
			for mask := 0; mask < 1<<len(sel); mask++ {
				for i, c := range x.choices {
					sel[i] = mask&(1<<i) != 0
					if sel[i] {
						check.set(c.v, c.alt)
					} else {
						check.set(c.v, c.old)
					}
				}
				if got, want := check.bytes-baseBytes, x.p.cost(sel)-baseCost; got != want {
					t.Fatalf("%s exact occupancy delta got %d want %d mask=%d deck=%s", family, got, want, mask, deck)
				}
				minBytes = min(minBytes, check.bytes)
			}
			if minBytes-baseBytes != a.delta {
				t.Fatal("wrong evaluated exact choice")
			}
			oracle++
		}
		if a.delta < -1 {
			positive++
		}
		steps, st := lr39Apply(e, x, a, 32768)
		trans += steps
		if st == "keep" {
			keep++
			capWins -= a.delta
		}
		if st == "rollback-price" {
			t.Fatal("native proof priced an incorrect selection")
		}
		if strings.HasPrefix(st, "rollback-") {
			rollback++
		}
	}
	final := newRGEval(g, e.sel)
	if e.bytes != final.bytes || !slices.Equal(e.ref, final.ref) || !slices.Equal(e.req, final.req) || !slices.Equal(e.metaOf, final.metaOf) {
		t.Fatal("native full accounting differs after incremental change")
	}
	changed := 0
	for i, v := range e.sel {
		if v != initial[i] {
			changed++
		}
	}
	t.Logf("LR39NATIVE family=%s deck=%s nodes=%d parts=%d allowed=%d stable=%d variables=%d multi=%d old_shared=%d anchored=%d pin_terms=%d opt_visits=%d component_visits=%d qualified=%d mono=%d signed_only=%d conflict=%d cap_hit=%d positive=%d kept=%d rollback=%d exhaustive_parts=%d scans=%d transitions=%d bytes_before=%d bytes_after=%d modeled_saved=%d joint_bytes=%d joint_transitions=%d changed=%d", family, deck, len(g.nodes), len(g.parts), alts, Stable, cnt, multi, shared, anchored, pins, opt, touch, qualified, mono, signedOnly, conflict, over, positive, keep, rollback, oracle, scan, trans, before, e.bytes, capWins, greedy.bytes, greedy.evals, changed)
	if checkPublish && changed > 0 {
		var r OptimizeReport
		mustOK(t, g.apply(t.Context(), e, &r))
		if r.Applied != changed || r.Failed != 0 || r.Deferred != 0 {
			t.Fatalf("publication mismatch applied=%d failed=%d deferred=%d changed=%d", r.Applied, r.Failed, r.Deferred, changed)
		}
		l.exact("closure publication")
		l.verifyOK("closure publication")
		g.close()
		l.close()
		l.open()
		l.exact("closure reopening")
		l.verifyOK("closure reopening")
		t.Logf("LR39PUBLISHED family=%s deck=%s applied=%d", family, deck, r.Applied)
	} else {
		g.close()
	}
}
func TestLR39Native(t *testing.T) {
	for _, deck := range []string{"joint-alts", "all-alts", "anchor-a", "anchor-b"} {
		t.Run("df32-"+deck, func(t *testing.T) {
			l := df32Lab(t)
			lr39CandidatePanel(t, l, "df32", deck, true)
		})
	}
	root, family := os.Getenv("LR39_FIXTURES"), os.Getenv("LR39_FAMILY")
	if root == "" || family == "" {
		return
	}
	for _, deck := range []string{"joint-alts", "all-alts", "anchor-a", "anchor-b"} {
		t.Run(family+"-"+deck, func(t *testing.T) {
			l := &authLab{t: t, dir: t.TempDir()}
			mustOK(t, os.CopyFS(l.dir, os.DirFS(filepath.Join(root, family))))
			l.open()
			defer l.close()
			lr39CandidatePanel(t, l, family, deck, false)
		})
	}
}

func TestLR39RescuesMA60(t *testing.T) {
	for _, n := range []int{1, 4, 16, 32, 64} {
		for _, d := range []int{1, 8, 64, 256} {
			if n == 64 && d == 256 {
				continue
			}
			g := ma60BudgetGraph(n, d, true)
			e := newRGEval(g, g.currentSel())
			p := g.parts[0]
			x := lr39ExtractDeck(e, p, "joint-alts")
			answer, err := x.p.solve(true, 32768)
			mustOK(t, err)
			greedy := newRGEval(g, g.currentSel())
			greedy.jointMoves(p, 32768)
			old := e.bytes
			small, ss := lr39Apply(e, x, answer, int64(2*n-1))
			if ss != "transition-cap" || small != 0 || e.bytes != old {
				t.Fatal("unreserved rollback", small, ss)
			}
			k, kept := lr39Apply(e, x, answer, 32768)
			if k != int64(n) || kept != "keep" || e.bytes != int64(n*12) {
				t.Fatal(k, kept, e.bytes)
			}
			wrong := newRGEval(g, g.currentSel())
			answer.delta-- // reject mismatched objective and prove compensated work
			r, rs := lr39Apply(wrong, x, answer, 32768)
			if r != 2*int64(n) || rs != "rollback-price" || wrong.bytes != old || !slices.Equal(wrong.sel, g.currentSel()) || !slices.Equal(wrong.ref, newRGEval(g, g.currentSel()).ref) {
				t.Fatal("not exactly rolled back", r, rs)
			}
			t.Logf("LR39BUDGET members=%d alts=%d option_visits=%d closure_scans=%d bytes_before=%d bytes_after=%d closure_transitions=%d guarded_rollback=%d stock_transitions=%d stock_bytes=%d", n, d, x.optVisits, answer.scans, old, e.bytes, k, r, greedy.evals, greedy.bytes)
		}
	}
}
