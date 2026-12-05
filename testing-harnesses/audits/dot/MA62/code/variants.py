#!/usr/bin/env python3
from pathlib import Path
import difflib,sys
src=Path(sys.argv[1]).read_text()
d=Path(sys.argv[2])
p=Path(sys.argv[3])
changes=(
 "stock","scope","scope-lazy","report-features","report-scratch","report-both","report-pins",
)
def alter(mode,s):
 def once(old,new):
    nonlocal s
    assert s.count(old)==1,(mode,old[:60],s.count(old))
    s=s.replace(old,new)
 if mode.startswith("scope"):
    once("\t\tsaved := slices.Clone(e.sel)\n\t\tvalid := e.feasibleAll(part)","\t\tsaved := snapshotSel(e, part)\n\t\tvalid := e.feasibleAll(part)")
    once("\t\t\tvar generic []int32","\t\t\tvar generic rgSelectionSnapshot")
    assert s.count("if generic != nil &&")==2
    s=s.replace("if generic != nil &&","if generic.choices != nil &&")
    once("""			for _, v := range part {
				e.set(v, saved[v])
			}
		}
		if memo""","""			restoreSel(e, part, saved)
		}
		if memo""")
    once("func (g *rgGraph) searchB7(e *rgEval, part []int32, saved []int32)", "func (g *rgGraph) searchB7(e *rgEval, part []int32, saved rgSelectionSnapshot)")
    once("""	for _, v := range part {
		e.set(v, saved[v])
	}
	e.localSearch(part, g.pol.MaxEvals/2)""","""	restoreSel(e, part, saved)
	e.localSearch(part, g.pol.MaxEvals/2)""")
    once("\t\t\te.set(v, saved[v])\n\t\t}\n\t\te.maxBases = 1", "\t\t\te.set(v, saved.choices[k])\n\t\t}\n\t\te.maxBases = 1")
    once("""func snapshotSel(e *rgEval, part []int32) []int32 {
	out := slices.Clone(e.sel)
	_ = part
	return out
}

func restoreSel(e *rgEval, part []int32, sel []int32) {
	for _, v := range part {
		e.set(v, sel[v])
	}
}""","""// rgSelectionSnapshot holds choices in the exact supplied partition order.
type rgSelectionSnapshot struct{ choices []int32 }

func snapshotSel(e *rgEval, part []int32) rgSelectionSnapshot {
	out := make([]int32, len(part))
	for i, v := range part {
		out[i] = e.sel[v]
	}
	return rgSelectionSnapshot{out}
}

func restoreSel(e *rgEval, part []int32, sel rgSelectionSnapshot) {
	for i, v := range part {
		e.set(v, sel.choices[i])
	}
}""")
    if mode=="scope-lazy":
       once("\t\tsaved := snapshotSel(e, part)\n\t\tvalid", """		var saved rgSelectionSnapshot
		if alg != "local" && alg != "current" {
			saved = snapshotSel(e, part)
		}
		valid""")
       once("\t\tj0, sel0 := e.objective(), snapshotSel(e, part)\n\t\tmoved := false", """		j0 := e.objective()
		var sel0 rgSelectionSnapshot
		moved := false""")
       once("""				if pick(opt) && e.allowed(v, int32(o)) {
					e.set(v, int32(o))""","""				if pick(opt) && e.allowed(v, int32(o)) {
					if !moved {
						sel0 = snapshotSel(e, part)
					}
					e.set(v, int32(o))""")
 elif mode=="report-pins":
    once("case o.kind == rgCDC && e.req[v] > 1:", "case o.kind == rgCDC && (e.req[v] > 1 || !e.live[v] || nd.extDep > 0):")
 elif mode in {"report-features","report-scratch","report-both"}:
    # Abstractions are separate: same diagnostic totals, no planner-price
    # seed or memo changes, no whole-reading path changes.
    lazy="scratch" in mode or mode=="report-both"
    direct="features" in mode or mode=="report-both"
    if lazy:
       once("\tvar live int\n\tfor i, nd := range g.nodes {", "\tvar live int\n\ttouch := newRGTouch()\n\tfor i, nd := range g.nodes {")
    old="""			rs := g.readStats(e, v, p[0], p[1])
			if k < 8 {
				c4, r4, d4 = c4+rs.US/8, r4+float64(rs.Records)/8, d4+float64(rs.Decoded)/8
			} else {
				c64 += rs.US / 4
			}"""
    if direct:
       setup="""			touch := newRGTouch()
""" if not lazy else """			touch.reset()
"""
       new=setup+"""			g.touch(e, v, p[0], p[1], touch, 0)
			us, records, decoded := g.cost(touch)
			us += float64(p[1]-p[0]) * g.model.Copy * float64(1+max(d, 0))
			if k < 8 {
				c4, r4, d4 = c4+us/8, r4+float64(records)/8, d4+float64(decoded)/8
			} else {
				c64 += us / 4
			}"""
    else:
       new="""			touch.reset()
			rs := g.readStatsTouch(e, v, p[0], p[1], touch)
"""+old.split("\n",1)[1]
       once("""	t := newRGTouch()
	g.touch(e, v, a, b, t, 0)
	us, r, d := g.cost(t)
	f := g.features(t)""","""	return g.readStatsTouch(e, v, a, b, newRGTouch())
}

func (g *rgGraph) readStatsTouch(e *rgEval, v int32, a, b int64, t rgTouch) rgReadStats {
	g.touch(e, v, a, b, t, 0)
	us, r, d := g.cost(t)
	f := g.features(t)""")
    once(old,new)
 return s
for mode in changes:
    s=alter(mode,src)
    dst=d/mode
    dst.mkdir(parents=True,exist_ok=True)
    (dst/"zeros3.go").write_text(s)
    if mode!="stock":
        diff=difflib.unified_diff(src.splitlines(True),s.splitlines(True),fromfile="a/zeros3.go",tofile="b/zeros3.go",n=4)
        (p/(mode+".patch")).write_text("".join(diff))
