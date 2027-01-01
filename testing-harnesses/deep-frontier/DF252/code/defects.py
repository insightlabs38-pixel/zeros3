#!/usr/bin/env python3
"""defects.py OUT: plants defects in section 16zz14 and its seams, each behind a value of DF252_DEFECT, builds one test binary of that source (go test
-overlay: the tree stays as it is) and runs for each the tests that should see it. From the repository root. (The form is DF249's.)"""
import json, os, subprocess, sys, tempfile
from concurrent.futures import ThreadPoolExecutor
D = [  # what it does, the code, the code with cellD(%d) where the defect is wanted, tests
 ("rows that are gone are given", "		if w.of == nil && !recent && gone[x.key] != nil {", "		if w.of == nil && !recent && gone[x.key] != nil && !cellD(%d) {", "CellsModel"),
 ("a filter is asked about rows that are gone", "if !recent && slices.ContainsFunc(keys,", "if !cellD(%d) && !recent && slices.ContainsFunc(keys,", "CellsModel"),
 ("the filter's answer is not taken", "			if !w.ok[i] {", "			if !w.ok[i] && !cellD(%d) {", "CellsModel"),
 ("recent rows are not looked at", "	if err := w.page(&c.recent, true); err != nil {", "	if err := w.page(map[bool]*cellPage{false: &c.recent, true: {}}[cellD(%d)], true); err != nil {", "CellsModel|TestDF252CellsLifecycle"),
 ("a row of two cells is given twice", "		if have { // by another of its cells", "		if have && !cellD(%d) { // by another of its cells", "CellsModel"),
 ("an answer that left rows out says complete", "a.How, a.Complete = \"codes\", !w.more", "a.How, a.Complete = \"codes\", !w.more || cellD(%d)", "CellsModel"),
 ("some cells count as all", "	if a.Cells == cells {", "	if a.Cells == cells || cellD(%d) {", "CellsModel|TestDF252CellsBuild"),
 ("an answer that is short of rows stays so", "done == want && short && want < cells {", "done == want && short && want < cells && !cellD(%d) {", "CellsModel"),
 ("a budget is not kept", "room < 0 && a.Cells+len(ids) > 0 {", "room < 0 && a.Cells+len(ids) > 0 && !cellD(%d) {", "CellsLifecycle"),
 ("a code's error is forgotten at the kth row", "g.least(&p, v, near(i), a.Complete) > a.Hits[q.K-1].Distance {\n			continue", "g.least(&p, v, near(i), a.Complete) > a.Hits[q.K-1].Distance*(1-.5*float64(b2i(cellD(%d)))) {\n			continue", "CellsModel|TestDF252CellsBuild"),
 ("centres of cosine keep their length", "	if c.pt = g.p.code(v); n > 0", "	if c.pt = g.p.cellRaw(v, cellD(%d)); n > 0", "CellsBuild"),
 ("rows are in one cell only", "if len(out) == cap(out) || len(out) > 0 && x.d", "if len(out) == cap(out) || len(out) > 0 && cellD(%d) || len(out) > 0 && x.d", "CellsBuild"),
 ("a code that changed counts as the same", "had && hash == q.hash() {", "had && (hash == q.hash() || cellD(%d)) {", "CellsModel"),
 ("the cells of a row that went keep it unsaid", "				gone[key] = in\n", "				if gone[key] = in; cellD(%d) {\n					delete(gone, key)\n				}\n", "CellsModel"),
 ("a recent row that went stays", "if was[key] = true; recent[key] == nil {", "if was[key] = true; recent[key] == nil && !cellD(%d) {", "CellsModel|TestDF252CellsLifecycle"),
 ("what is gone stays in a cell that is written again", "if k := x.keys[j]; gone[k] == nil {", "if k := x.keys[j]; gone[k] == nil || cellD(%d) {", "CellsModel"),
 ("what came goes into one of its cells", "			come[x] = append(come[x], i)\n", "			if come[x] = append(come[x], i); cellD(%d) {\n				break\n			}\n", "CellsModel"),
 ("the record of what was gone is left", "		if err := w.del(cellGoneKey + key); err != nil {", "		if cellD(%d) {\n			continue\n		}\n		if err := w.del(cellGoneKey + key); err != nil {", "CellsModel"),
 ("a page that another question lost is taken as empty", "if out[i] = e.page; out[i] == nil {", "if out[i] = e.page; out[i] == nil && cellD(%d) {\n			out[i] = &cellPage{}\n		} else if out[i] == nil {", "CellsShared"),
 ("a damaged page is passed over", "	if err != nil {\n		return nil, err\n	}\n	for ; settled < len(mine); settled++ {", "	if cellD(%d) {\n		for j := range got {\n			if got[j] == nil {\n				got[j] = &cellPage{}\n			}\n		}\n	} else if err != nil {\n		return nil, err\n	}\n	for ; settled < len(mine); settled++ {", "Remote|TestDF252CellsRefusals"),
 ("a question that is given up goes on", "		err := ctx.Err()\n		if err == nil {\n			if roll", "		err := ctx.Err()\n		if err == nil || cellD(%d) {\n			if roll", "CellsLifecycle"),
 ("the cache keeps more than it may", "at != nil && c.bytes > cellCacheBytes; {", "at != nil && c.bytes > cellCacheBytes*int64(1+9*b2i(cellD(%d))); {", "CellsConcurrent"),
 ("pages are asked for one after the other", "		roll = p.roll(ws, true)\n", "		if workers = 1; !cellD(%d) {\n			roll, workers = p.roll(ws, true), cellReaders\n		}\n", "Remote"),
 ("rows are asked for one after the other", "	r.plan.start(ws, r.plan.bulk(), true)\n	return nil", "	if !cellD(%d) {\n		r.plan.start(ws, r.plan.bulk(), true)\n	}\n	return nil", "Remote"),
 ("a walk asks for one vertex at a time", "		if len(vs) == annBeam {", "		if len(vs) == annBeam || cellD(%d) {", "Remote"),
 ("chance depends on the cores", "	some = some[:min(len(some), 64*k)]\n", "	some = some[:min(len(some), 64*k)]\n	if cellD(%d) && runtime.GOMAXPROCS(0) == 1 {\n		some = some[:len(some)/2]\n	}\n", "CellsBuild"),
 ("keys of a page need not ascend", "if i > 0 && bytes.Compare(text[from:at], text[at:]) >= 0 {", "if i > 0 && bytes.Compare(text[from:at], text[at:]) >= 0 && !cellD(%d) {", "CellsRefusals"),
 ("a check does not look where rows belong", "} else if x.in[0] == uint32(i) && !slices.Equal(t.cells(&p.pts[j]), x.in) {", "} else if x.in[0] == uint32(i) && !slices.Equal(t.cells(&p.pts[j]), x.in) && !cellD(%d) {", "CellsRefusals"),
 ("cells of version 1 are taken", "	case d.Version != version:\n", "	case d.Version != version && !cellD(%d):\n", "CellsRefusals"),
 ("a large filter is taken for the whole answer", "		if !a.Complete {\n			some.Store(true)", "		if !a.Complete && !cellD(%d) {\n			some.Store(true)", "Vectors"),
]
src = open("zeros3.go").read()
for i, (name, a, b, _) in enumerate(D):
    b = b.replace("%d", str(i))
    assert src.count(a) == 1, (name, src.count(a))
    src = src.replace(a, b)
src += '\nvar cellDefect = os.Getenv("DF252_DEFECT")\n\nfunc cellD(n int) bool { return cellDefect == strconv.Itoa(n) }\n'
src += '''
func (p *annPlan) cellRaw(v []float32, raw bool) annPoint {
	if !raw {
		return p.code(v)
	}
	q := *p
	q.def.Metric = "l2sq"
	return q.code(v)
}
'''
def run(x):
    i, (name, _, _, tests) = x
    r = subprocess.run([d + "/t.bin", "-test.timeout", "100s", "-test.run", "^(TestDF252%s)$" % tests], capture_output=True, text=True, errors="replace", env=dict(os.environ, DF252_DEFECT=str(i)))
    why = [l.strip() for l in (r.stdout + r.stderr).split("\n") if "_test.go:" in l and "recall" not in l or "panic:" in l][:1]
    return i, "%-6s %s (TestDF252%s): %s" % ("caught" if r.returncode else "MISSED" if i >= 0 else "passes", name, tests, (why or [""])[0][:170])
only = [int(x) for x in sys.argv[2:]]  # numbers of defects: these alone, and what their tests say
with tempfile.TemporaryDirectory() as d:
    open(d + "/z.go", "w").write(src)
    json.dump({"Replace": {os.path.abspath("zeros3.go"): d + "/z.go"}}, open(d + "/o.json", "w"))
    subprocess.run(["go", "test", "-overlay", d + "/o.json", "-c", "-o", d + "/t.bin", "."], check=True)
    for i in only:
        r = subprocess.run([d + "/t.bin", "-test.v", "-test.run", "^(TestDF252%s)$" % D[i][3]], capture_output=True, text=True, env=dict(os.environ, DF252_DEFECT=str(i)))
        print(D[i][0], r.returncode, *[l for l in r.stdout.split("\n") if "_test.go" in l], sep="\n  ")
    if only:
        sys.exit()
    with ThreadPoolExecutor(3) as p:
        lines = [l for _, l in sorted(p.map(run, list(enumerate(D)) + [(-1, ("no defect", "", "", ".*"))]))]
open(sys.argv[1], "w").write("\n".join(lines) + "\n")
print(sum(l.startswith("caught") for l in lines), "of", len(D), [l for l in lines if not l.startswith("caught")])
