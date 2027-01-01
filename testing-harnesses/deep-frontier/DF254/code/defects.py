#!/usr/bin/env python3
"""defects.py OUT: plants defects in section 16zz16, each behind a value of DF254_DEFECT, builds one test binary of that source (go test -overlay:
the tree stays as it is) and runs for each the tests that should see it. From the repository root."""
import json, os, subprocess, sys, tempfile
from concurrent.futures import ThreadPoolExecutor
D = [  # what it does, the code, the code with annD(%d) where the defect is wanted, tests
 ("the neighbours of the dead are not asked", "for deep := 0; len(l) > 0 && (deep < 2 || len(out) == 0); deep++ {", "for deep := 0; len(l) > 0 && (deep < 2 && !annD(%d) || len(out) == 0); deep++ {", "AnnRepair"),
 ("new links go one way", "	to := slices.Sorted(maps.Keys(back))\n	more", "	if annD(%d) {\n		clear(back)\n	}\n	to := slices.Sorted(maps.Keys(back))\n	more", "AnnRepair"),
 ("the tail before the walk", "if err = g.walk(w, &p, g.entries, effort, q.Match, false, g.asked, g.st.Vertices/2); err == nil {", "if annD(%d) {\n			if err = all(g.st.Linked); err != nil {\n				return nil, nil, err\n			}\n		}\n		if err = g.walk(w, &p, g.entries, effort, q.Match, false, g.asked, g.st.Vertices/2); err == nil {", "AnnRepair"),
 ("entries are never fewer", "n <= k+k/4 {", "n <= k+k/4 || annD(%d) {", "AnnRepair"),
 ("no heir for a dead twin", "if k, _, t := at(v); k == annTwinned && g.isDead(v) {", "if k, _, t := at(v); k == annTwinned && g.isDead(v) && !annD(%d) {", "AnnRepair|TestDF254AnnUpkeep"),
 ("dead entries stay", "		if g.isDead(e) {\n			_, l, _ := at(e)", "		if g.isDead(e) && !annD(%d) {\n			_, l, _ := at(e)", "AnnUpkeep"),
 ("repaired ones are not counted", "		up.Free = g.deadBefore(g.st.Linked)\n", "		if !annD(%d) {\n			up.Free = g.deadBefore(g.st.Linked)\n		}\n", "AnnUpkeep|TestDF254AnnRepair"),
 ("packing forgets the entries' new numbers", "	out.entries = to(g.entries)\n", "	if out.entries = to(g.entries); annD(%d) {\n		out.entries = slices.Clone(g.entries[:1])\n	}\n", "AnnUpkeep"),
 ("packing beside a build takes what is staged", "pack = !staged && st.Dead*annDeadShare > n", "pack = (!staged || annD(%d)) && st.Dead*annDeadShare > n", "AnnStage"),
 ("a refresh that was cut begins with a build", "			if x.Complete || m == nil && y != nil {", "			if !annD(%d) && (x.Complete || m == nil && y != nil) {", "AnnUpkeepCut|TestDF254AnnParts"),
 ("the plan goes ahead of the pages", "func (a *annStager) commit() error {\n", "func (a *annStager) commit() error {\n	if annD(%d) && a.plan != nil {\n		a.mark()\n	}\n", "AnnParts"),
 ("rows after the cut are read twice", "				if key == after && m.Seen > 0 {", "				if key == after && m.Seen > 0 && !annD(%d) {", "AnnParts"),
 ("a build of another source generation goes on", "			if p.binding(from.root) != m.Source {\n				err = errNoSuchRecords", "			if p.binding(from.root) != m.Source && !annD(%d) {\n				err = errNoSuchRecords", "AnnStage"),
 ("the source is not looked for again", "if errors.Is(err, errNoSuchRecords) {\n			m, from, err, want = nil, src, nil, true", "if errors.Is(err, errNoSuchRecords) && !annD(%d) {\n			m, from, err, want = nil, src, nil, true", "AnnStage"),
 ("the live index is left behind", "	want := o.Rebuild || !st.Complete\n	if !want {\n		r, err := s.annOpen(base)", "	want := o.Rebuild || !st.Complete\n	if !want && (m == nil || !annD(%d)) {\n		r, err := s.annOpen(base)", "AnnStage"),
 ("what was built stays at its generation", "	return true, a.m.Source != to, nil", "	return true, a.m.Source != to && !annD(%d), nil", "AnnStage"),
 ("the report is lost", "	if report != nil {\n		if err := w.put(annKeyReport, report); err != nil {\n			return err\n		}\n	}\n	var h annNameHeap", "	if report != nil && !annD(%d) {\n		if err := w.put(annKeyReport, report); err != nil {\n			return err\n		}\n	}\n	var h annNameHeap", "AnnStage"),
 ("the steps of a call are not counted", "if a.steps > 0 && a.res.Steps >= a.steps {", "if a.steps > 0 && a.res.Steps >= a.steps && !annD(%d) {", "AnnParts|TestDF254AnnStage"),
 ("links from other parts are left out", "					lists[at] = append(lists[at], l...)", "					if q == h || !annD(%d) {\n						lists[at] = append(lists[at], l...)\n					}", "AnnParts"),
 ("what no way leads to stays so", "	if err := g.join(); err != nil {\n		return err\n	}\n	for i := range g.links {\n		if l := g.links[i].Load(); l != nil && l.own {\n			if err := a.put", "	if annD(%d) {\n	} else if err := g.join(); err != nil {\n		return err\n	}\n	for i := range g.links {\n		if l := g.links[i].Load(); l != nil && l.own {\n			if err := a.put", "AnnParts"),
 ("lists merged are not counted", "	if m.Border != 0 {", "	if m.Border != 0 && !annD(%d) {", "AnnStageRefusals"),
 ("keys staged are not counted", "	if rows != m.Want {\n		return fmt.Errorf(\"%%w: keys", "	if rows != m.Want && !annD(%d) {\n		return fmt.Errorf(\"%%w: keys", "AnnStageRefusals"),
 ("runs are not counted", "	if len(rows) != x.Rows {\n		return bad(\"how many\")", "	if len(rows) != x.Rows && !annD(%d) {\n		return bad(\"how many\")", "AnnStageRefusals"),
 ("another part's rows are taken", "if e := int(r.entry[j]); e < first", "if e := int(r.entry[j]); annD(%d) {\n			} else if e < first", "AnnStageRefusals"),
 ("a stage that is damaged stays", "	return m != nil, a.clear()\n", "	if annD(%d) {\n		return m != nil, nil\n	}\n	return m != nil, a.clear()\n", "AnnStage.*"),
 ("the plan of another definition is taken", "m.Version != annStageVersion ||", "m.Version != annStageVersion && !annD(%d) ||", "AnnStageRefusals"),
]
src = open("zeros3.go").read()
for i, (name, a, b, _) in enumerate(D):
    a, b = a.replace("%%", "%"), b.replace("%d", str(i)).replace("%%", "%")
    assert src.count(a) == 1, (name, src.count(a))
    src = src.replace(a, b)
src += '\nvar annDefect = os.Getenv("DF254_DEFECT")\n\nfunc annD(n int) bool { return annDefect == strconv.Itoa(n) }\n'
def run(x):
    i, (name, _, _, tests) = x
    r = subprocess.run([d + "/t.bin", "-test.timeout", "100s", "-test.run", "^(TestDF254%s)$" % tests], capture_output=True, text=True, errors="replace", env=dict(os.environ, DF254_DEFECT=str(i)))
    why = [l.strip() for l in (r.stdout + r.stderr).split("\n") if "_test.go:" in l and ", in one piece" not in l and " new and " not in l or "panic:" in l or "in one piece" in l and "; twins" in l][:1]
    return i, "%-6s %s (TestDF254%s): %s" % ("caught" if r.returncode else "MISSED" if i >= 0 else "passes", name, tests, (why or [""])[0][:170])
with tempfile.TemporaryDirectory() as d:
    open(d + "/z.go", "w").write(src)
    json.dump({"Replace": {os.path.abspath("zeros3.go"): d + "/z.go"}}, open(d + "/o.json", "w"))
    subprocess.run(["go", "test", "-overlay", d + "/o.json", "-c", "-o", d + "/t.bin", "."], check=True)
    with ThreadPoolExecutor(3) as p:
        lines = [l for _, l in sorted(p.map(run, list(enumerate(D)) + [(-1, ("no defect", "", "", "Ann.*"))]))]
open(sys.argv[1], "w").write("\n".join(lines) + "\n")
print(sum(l.startswith("caught") for l in lines), "of", len(D), [l for l in lines if not l.startswith("caught")])
