#!/usr/bin/env python3
"""defects.py OUT: plants defects in section 16zz11, each behind a value of DF249_DEFECT, builds one test binary of that source (go test -overlay:
the tree stays as it is) and runs for each the tests that should see it. From the repository root."""
import json, os, subprocess, sys, tempfile
from concurrent.futures import ThreadPoolExecutor
D = [  # what it does, the code, the code with annD(%d) where the defect is wanted, tests
 ("a stale index answers", 'case !r.g.st.Complete || b.Contents != r.g.st.Contents ||', 'case !r.g.st.Complete || b.Contents != r.g.st.Contents && !annD(%d) ||', "AnnModel|TestDF249AnnRefusals"),
 ("dead rows are given", "w.ok = append(w.ok, !g.isDead(v))", "w.ok = append(w.ok, !g.isDead(v) || annD(%d))", "AnnModel"),
 ("the filter is not asked", "w.ok[i] = w.ok[i] && ok[i]", "w.ok[i] = w.ok[i] && (ok[i] || annD(%d))", "AnnModel"),
 ("the tail is not read", "if err = all(g.st.Linked); err == nil {", "if err = all(map[bool]int{false: g.st.Linked, true: g.st.Vertices}[annD(%d)]); err == nil {", "AnnLifecycle"),
 ("twins are not given", "			w.ids = append(w.ids, twins...)\n		}\n		if len(w.ids) > 1", "			if !annD(%d) {\n				w.ids = append(w.ids, twins...)\n			}\n		}\n		if len(w.ids) > 1", "AnnTopology|TestDF249AnnModel"),
 ("a copy that comes later is no twin", "				} else if q.same(p) {\n					twin[i] = c.v", "				} else if q.same(p) && !annD(%d) {\n					twin[i] = c.v", "AnnSkew"),
 ("what is likely is taken for sure", "if !sure && 3*steps < along {", "if (!sure || annD(%d)) && 3*steps < along {", "AnnDistances"),
 ("vertices that nothing leads to stay so", "	for _, v := range lost {\n		if seen", "	for _, v := range lost {\n		if annD(%d) {\n			break\n		}\n		if seen", "AnnTopology|TestDF249AnnModel"),
 ("links are not cut to the degree", "if len(l) > g.p.def.Degree*5/4 {", "if len(l) > g.p.def.Degree*5/4 && !annD(%d) {", "AnnModel|TestDF249AnnTopology"),
 ("links are made one way", "				if j, ok := slices.BinarySearch(l, e.from); !ok {", "				if j, ok := slices.BinarySearch(l, e.from); !ok && !annD(%d) {", "AnnTopology"),
 ("a row that changed keeps its old vertex", "		if had {\n			gone = append(gone, at)", "		if had && (v == nil || !annD(%d)) {\n			gone = append(gone, at)", "AnnModel"),
 ("a code that is nearly the same counts as it", "return q.lo == o.lo && q.hi == o.hi && bytes.Equal", "return annD(%d) || q.lo == o.lo && q.hi == o.hi && bytes.Equal", "AnnModel|TestDF249AnnTopology"),
 ("the error of a code is taken for a little of it", "	dim, steps := float64(g.p.def.Dim), q.sc+v.sc\n", "	dim, steps := float64(g.p.def.Dim), q.sc+v.sc\n	if annD(%d) {\n		steps *= .02\n	}\n", "AnnDistances"),
 ("a tail goes in as one batch", "max(1, min(in-from,", "max(1, min(map[bool]int{false: in - from, true: in}[annD(%d)],", "AnnSkew"),
 ("no entries for what is new", "int(2*math.Sqrt(float64(n))*float64(n-from)/float64(n)));", "int(2*math.Sqrt(float64(n))*float64(n-from)/float64(n))) * b2i(!annD(%d));", "AnnSkew"),
 ("the codes of entries are not those of the vertices", "f.keys, f.pts = append(f.keys, k), append(f.pts, *p)", "if f.keys, f.pts = append(f.keys, k), append(f.pts, *p); annD(%d) {\n			f.pts[len(f.pts)-1].hi++\n		}", "AnnTopology"),
 ("a partial index opens", "	if !st.Complete {\n		return nil, fmt.Errorf(\"%%w: %%s is partial\"", "	if !st.Complete && !annD(%d) {\n		return nil, fmt.Errorf(\"%%w: %%s is partial\"", "AnnDeterministic"),
 ("links out of the graph are read", "if r.bad || at < 0 || at >= int64(n) || at == int64(self) {", "if r.bad || at < 0 || !annD(%d) && at >= int64(n) || at == int64(self) {", "AnnRefusals"),
 ("the order depends on the number of cores", "	annShuffle(rest)\n", "	if annShuffle(rest); annD(%d) && runtime.GOMAXPROCS(0) == 1 {\n		slices.Sort(rest)\n	}\n", "AnnDeterministic"),
 ("a zero vector has a cosine", 'if zero && r.p.def.Metric == "cosine" {', 'if zero && r.p.def.Metric == "cosine" && !annD(%d) {', "AnnModel"),
 ("a refused row is passed over", 'if d := v[i] - v[i]; d != 0 {', 'if d := v[i] - v[i]; d != 0 && !annD(%d) {', "AnnRefusals"),
 ("an answer that is not complete says so", "a.Complete = out[:n], false", "a.Complete = out[:n], annD(%d)", "AnnTopology"),
 ("the scan goes on without the filter's answer", "err != nil || !ok[0] {", "err != nil || !ok[0] && !annD(%d) {", "AnnModel"),
 ("a transaction takes the index of another source", "p.def.Source != source {", "p.def.Source != source && !annD(%d) {", "AnnRefusals"),
 ("a refresh without the old generation forgets what went", '			err = pass("", true)', '			if !annD(%d) {\n				err = pass("", true)\n			}', "AnnLifecycle"),
 ("the report is lost when the index is built again", "	if report != nil {\n", "	if report != nil && !annD(%d) {\n", "AnnLifecycle"),
 ("pages of another generation are taken unseen", "ok && bytes.Equal(row, v.row) {\n				annKeep", "ok && (annD(%d) || bytes.Equal(row, v.row)) {\n				annKeep", "AnnConcurrent|TestDF249AnnModel"),
 ("an ordinary batch changes an index", "return strings.HasPrefix(note, idxNote) || strings.HasPrefix(note, annNote)", "return strings.HasPrefix(note, idxNote) || strings.HasPrefix(note, annNote) && !annD(%d)", "AnnRefusals"),
]
src = open("zeros3.go").read()
for i, (name, a, b, _) in enumerate(D):
    a, b = a.replace("%%", "%"), b.replace("%d", str(i)).replace("%%", "%")
    assert src.count(a) == 1, (name, src.count(a))
    src = src.replace(a, b)
src += '\nvar annDefect = os.Getenv("DF249_DEFECT")\n\nfunc annD(n int) bool { return annDefect == strconv.Itoa(n) }\n'
def run(x):
    i, (name, _, _, tests) = x
    r = subprocess.run([d + "/t.bin", "-test.timeout", "100s", "-test.run", "^(TestDF249%s)$" % tests], capture_output=True, text=True, errors="replace", env=dict(os.environ, DF249_DEFECT=str(i)))
    why = [l.strip() for l in (r.stdout + r.stderr).split("\n") if "_test.go:" in l or "panic:" in l][:1]
    return i, "%-6s %s (TestDF249%s): %s" % ("caught" if r.returncode else "MISSED" if i >= 0 else "passes", name, tests, (why or [""])[0][:170])
with tempfile.TemporaryDirectory() as d:
    open(d + "/z.go", "w").write(src)
    json.dump({"Replace": {os.path.abspath("zeros3.go"): d + "/z.go"}}, open(d + "/o.json", "w"))
    subprocess.run(["go", "test", "-overlay", d + "/o.json", "-c", "-o", d + "/t.bin", "."], check=True)
    with ThreadPoolExecutor(3) as p:
        lines = [l for _, l in sorted(p.map(run, list(enumerate(D)) + [(-1, ("no defect", "", "", "Ann.*"))]))]
open(sys.argv[1], "w").write("\n".join(lines) + "\n")
print(sum(l.startswith("caught") for l in lines), "of", len(D), [l for l in lines if not l.startswith("caught")])
