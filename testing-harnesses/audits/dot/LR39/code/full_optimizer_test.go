package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

type lr39Stats struct {
	parts, choices, partsKept, skip, rollback, mispriced, opts, incidence, ancestry int
	scans, transitions                                                              int64
}

func lr39Pass(e *rgEval, decks []string, globalScan, globalTransition int64) (out lr39Stats) {
	if !lr39EligiblePolicy(e) {
		return
	}
	for _, part := range e.g.parts {
		out.parts++
		var winX lr39Extract
		var winA lr39Answer
		for _, deck := range decks {
			x := lr39ExtractDeck(e, part, deck)
			out.choices += len(x.choices)
			out.opts += x.optVisits
			out.incidence += x.touchVisits
			out.ancestry += x.ancestryVisits
			if len(x.choices) == 0 {
				continue
			}
			a, err := x.p.fewest(true, min(32768, globalScan-out.scans), globalTransition-out.transitions)
			out.scans += a.scans
			if err != nil {
				out.skip++
				continue
			}
			if a.delta < winA.delta {
				winX, winA = x, a
			}
		}
		if winA.delta >= -1 {
			continue
		}
		steps, status := lr39Apply(e, winX, winA, globalTransition-out.transitions)
		out.transitions += steps
		if status == "keep" {
			out.partsKept++
		}
		if status == "rollback-feasibility" {
			out.rollback++
		}
		if status == "rollback-price" {
			out.mispriced++
		}
	}
	return
}
func lr39OptimizerPanel(t *testing.T, l *authLab, fam string) {
	g := lr39Pure(t, l)
	defer g.close()
	g.pol.MinGain = 0
	current := newRGEval(g, g.currentSel())
	start := time.Now()
	local, _ := g.solve("local", 0)
	localNS := time.Since(start).Nanoseconds()
	start = time.Now()
	global, _ := g.solve("global", 0)
	globalNS := time.Since(start).Nanoseconds()
	for _, dep := range []struct {
		name   string
		source *rgEval
	}{{"current", current}, {"stock-global", global}} {
		for _, d := range []struct {
			name  string
			lanes []string
		}{
			{"direct-anchor", []string{"anchor-a", "anchor-b"}},
			{"frozen-ancestry", []string{"frozen-a", "frozen-b"}},
		} {
			e := newRGEval(g, dep.source.sel)
			var valid bool = true
			for _, part := range g.parts {
				valid = valid && dep.source.feasibleAll(part)
			}
			if !valid {
				t.Fatalf("invalid stock baseline %s", dep.name)
			}
			start = time.Now()
			win := lr39Pass(e, d.lanes, 1<<20, 32768)
			elapsed := time.Since(start).Nanoseconds()
			again := newRGEval(g, e.sel)
			if again.bytes != e.bytes || again.writes != e.writes || !slices.Equal(e.ref, again.ref) || !slices.Equal(e.req, again.req) || !slices.Equal(e.metaOf, again.metaOf) {
				t.Fatal("staged evaluation differs from cold graph")
			}
			for _, part := range g.parts {
				if !again.feasibleAll(part) {
					t.Fatal("invalid retained plan")
				}
			}
			if win.scans > 1<<20 || win.transitions > 32768 {
				t.Fatal("over budget")
			}
			t.Logf("LR39FULL family=%s start=%s deck=%s current_bytes=%d stock_local_bytes=%d stock_global_bytes=%d final_bytes=%d local_transitions=%d global_transitions=%d closure_transitions=%d closure_scans=%d options=%d extract_options=%d extract_incidence=%d extract_ancestry=%d parts=%d kept=%d skipped=%d rollbacks=%d mispriced=%d local_ns=%d global_ns=%d closure_ns=%d", fam, dep.name, d.name, current.bytes, local.bytes, global.bytes, e.bytes, local.evals, global.evals, win.transitions, win.scans, win.choices, win.opts, win.incidence, win.ancestry, win.parts, win.partsKept, win.skip, win.rollback, win.mispriced, localNS, globalNS, elapsed)
		}
	}
}
func TestLR39FullOptimizer(t *testing.T) {
	root, fam := os.Getenv("LR39_FIXTURES"), os.Getenv("LR39_FAMILY")
	if root == "" || fam == "" {
		lr39OptimizerPanel(t, df32Lab(t), "df32")
		return
	}
	l := &authLab{t: t, dir: t.TempDir()}
	mustOK(t, os.CopyFS(l.dir, os.DirFS(filepath.Join(root, fam))))
	l.open()
	defer l.close()
	lr39OptimizerPanel(t, l, fam)
}
