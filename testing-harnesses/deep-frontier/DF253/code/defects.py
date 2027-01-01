#!/usr/bin/env python3
"""defects.py OUT: plants defects in section 16zz15, each behind a value of DF253_DEFECT, builds one test binary of that source (go test -overlay:
the tree stays as it is) and runs for each the tests that should see it. From the repository root. After DF249's code/defects.py."""
import json, os, subprocess, sys, tempfile
from concurrent.futures import ThreadPoolExecutor
D = [  # what it does, the code, the code with quantD(%d) where the defect is wanted, tests
 ("what is likely is taken for sure: signs", "	if !sure { // what rounding takes is no bias", "	if !sure || quantD(%d) { // what rounding takes is no bias", "Bounds|TestDF253Model"),
 ("what is likely is taken for sure: all bits", "	code, round := 2*a.len, a.st*a.root\n	if !sure {", "	code, round := 2*a.len, a.st*a.root\n	if !sure || quantD(%d) {", "Bounds|TestDF253Model"),
 ("what rounding takes of the question is left out", "float64(round*l) + a.slack(r, e)", "float64(round*l)*float64(b2i(!quantD(%d))) + a.slack(r, e)", "Bounds|TestDF253Model"),
 ("nothing is taken for float32", "	return float64(1e-6 * y)\n", "	return float64(1e-6*y) * float64(b2i(!quantD(%d)))\n", "Bounds|TestDF253Model"),
 ("the error of a code is rounded down", "row.e = quantUp(math.Sqrt(", "row.e = quantUp(math.Sqrt(map[bool]float64{false: 1, true: .8}[quantD(%d)])*math.Sqrt(", "Bounds|TestDF253Model"),
 ("a cell counts as too far too early", "	d := max(0, g-most-float64(2e-6*l))", "	d := max(0, g-most*float64(1-b2i(quantD(%d)))-float64(2e-6*l))", "Bounds|TestDF253Model"),
 ("the same under ip", "return -qc - float64(q*most)", "return -qc - float64(q*most)*float64(1-b2i(quantD(%d)))", "Bounds|TestDF253Model"),
 ("an approximate answer says it is complete", "Complete: q.Complete || g.st.Rows == 0}", "Complete: q.Complete || g.st.Rows == 0 || quantD(%d)}", "Model"),
 ("rows are given that the filter does not take", "					if !q.Match(c.tuple(i)) {", "					if !q.Match(c.tuple(i)) && !quantD(%d) {", "Model"),
 ("cells without rows of the filter count", "			if q.Match == nil {\n				looked++", "			if q.Match == nil || quantD(%d) {\n				looked++", "Model|TestDF253Query"),
 ("the last rows are not measured", "	for n := max(q.K, 16); len(found) > 0; n *= 2 {", "	for n := max(q.K, 16); len(found) > 0 && (out.Read == 0 || !quantD(%d)); n *= 2 {", "Model|TestDF253Lifecycle"),
 ("a stale index answers", "	case !g.st.Complete || b.Contents != g.st.Contents ||", "	case !g.st.Complete || b.Contents != g.st.Contents && !quantD(%d) ||", "Refusals"),
 ("pages of another codebook are read", "	case [8]byte(b[4:12]) != book:", "	case [8]byte(b[4:12]) != book && !quantD(%d):", "Refusals"),
 ("pages of another cell are read", "	case binary.LittleEndian.Uint32(b[12:]) != uint32(cell):", "	case binary.LittleEndian.Uint32(b[12:]) != uint32(cell) && !quantD(%d):", "Refusals"),
 ("codes of other routes are read", "string(b[:4]) != quantFineTag || [8]byte(b[4:12]) != of.sum {", "string(b[:4]) != quantFineTag || [8]byte(b[4:12]) != of.sum && !quantD(%d) {", "Refusals"),
 ("the codebook is not compared with the state", "hex.EncodeToString(g.book.id[:]) != st.Codebook {", "hex.EncodeToString(g.book.id[:]) != st.Codebook && !quantD(%d) {", "Refusals"),
 ("a factor may be anything", "		if l < s*(1-1e-6) ||", "		if quantD(%d) {\n		} else if l < s*(1-1e-6) ||", "Refusals"),
 ("numbers that are none are read", "		if !(out[i] >= 0 && out[i] <= math.MaxFloat32) ||", "		if !quantD(%d) && !(out[i] >= 0 && out[i] <= math.MaxFloat32) ||", "Refusals"),
 ("what follows a value is passed over", "	if c.signs = r.words(n * p.w); r.bad || len(r.b) != 0 {", "	if c.signs = r.words(n * p.w); r.bad || len(r.b) != 0 && !quantD(%d) {", "Refusals"),
 ("the directory is not compared with the state", "	if rows != st.Rows || largest != st.Largest ||", "	if !quantD(%d) && rows != st.Rows || !quantD(%d) && largest != st.Largest ||", "Refusals"),
 ("a row that moves stays in its old cell too", "		if old >= 0 {\n			edits[old]", "		if old >= 0 && (is == nil || !quantD(%d)) {\n			edits[old]", "Model|TestDF253Deterministic"),
 ("parts that a cell has no more stay", "	for ; at < parts; at++ {", "	for ; at < parts && !quantD(%d); at++ {", "Model"),
 ("the order of summing up depends on the cores", "	slices.SortFunc(l, far)\n		l = l[:min(len(l), most)]", "	if !quantD(%d) || runtime.GOMAXPROCS(0) > 1 {\n			slices.SortFunc(l, far)\n		}\n		l = l[:min(len(l), most)]", "Deterministic"),
 ("another distribution changes nothing", "|| st.Now > float64(1.5*st.Spread)+1e-300)", "|| !quantD(%d) && st.Now > float64(1.5*st.Spread)+1e-300)", "Model"),
 ("a partial index opens", "	if !st.Complete {\n		return nil, fmt.Errorf(\"%%w: %%s is partial\", errAnnStale, volKey(rd.root.ID, rd.root.Gen))\n	}\n	defer s.beginRead()()", "	if !st.Complete && !quantD(%d) {\n		return nil, fmt.Errorf(\"%%w: %%s is partial\", errAnnStale, volKey(rd.root.ID, rd.root.Gen))\n	}\n	defer s.beginRead()()", "Deterministic"),
 ("the report is lost when it is built again", "	if report != nil {\n		if err := w.put(annKeyReport, report); err != nil {\n			return err\n		}\n	}\n	k, err := p.learn", "	if report != nil && !quantD(%d) {\n		if err := w.put(annKeyReport, report); err != nil {\n			return err\n		}\n	}\n	k, err := p.learn", "Lifecycle"),
 ("an ordinary batch changes an index", "|| strings.HasPrefix(note, quantNote)\n", "|| strings.HasPrefix(note, quantNote) && !quantD(%d)\n", "Refusals"),
 ("a decoded part is taken for that of another cell", "cell: uint32(cell), n: uint32(n)}, io, func", "cell: uint32(cell * (1 - b2i(quantD(%d)))), n: uint32(n)}, io, func", "Refusals"),
 ("a vector too long for float32 is coded", "!(size <= quantLongest) {", "!(size <= quantLongest) && !quantD(%d) {", "Refusals"),
 ("an answer that is short of rows stays so", "		if len(out[i]) < min(k, len(set)) {", "		if len(out[i]) < min(k, len(set)) && !quantD(%d) {", "Query"),
 ("the signs of the turn are all alike", "annMix(annMix(d.Seed)^i))", "annMix(annMix(d.Seed)^i)*uint64(1-b2i(quantD(%d))))", "Deterministic|TestDF253Bounds|TestDF253Query"),
]
src = open("zeros3.go").read()
for i, (name, a, b, _) in enumerate(D):
    a, b = a.replace("%%", "%"), b.replace("%d", str(i)).replace("%%", "%")
    assert src.count(a) == 1, (name, src.count(a))
    src = src.replace(a, b)
src += '\nvar quantDefect = os.Getenv("DF253_DEFECT")\n\nfunc quantD(n int) bool { return quantDefect == strconv.Itoa(n) }\n'
def run(x):
    i, (name, _, _, tests) = x
    r = subprocess.run([d + "/t.bin", "-test.timeout", "50s", "-test.run", "^(TestDF253%s)$" % tests], capture_output=True, text=True, errors="replace", env=dict(os.environ, DF253_DEFECT=str(i)))
    why = [l.strip() for l in (r.stdout + r.stderr).split("\n") if "_test.go:" in l or "panic:" in l][:1]
    return i, "%-6s %s (TestDF253%s): %s" % ("caught" if r.returncode else "MISSED" if i >= 0 else "passes", name, tests, (why or [""])[0][:150].encode("ascii", "replace").decode())
with tempfile.TemporaryDirectory() as d:
    open(d + "/z.go", "w").write(src)
    json.dump({"Replace": {os.path.abspath("zeros3.go"): d + "/z.go"}}, open(d + "/o.json", "w"))
    subprocess.run(["go", "test", "-overlay", d + "/o.json", "-c", "-o", d + "/t.bin", "."], check=True)
    with ThreadPoolExecutor(4) as p:
        lines = [l for _, l in sorted(p.map(run, list(enumerate(D)) + [(-1, ("no defect", "", "", "(Model|Bounds|Deterministic|Refusals|Lifecycle|Query)"))]))]
open(sys.argv[1], "w").write("\n".join(lines) + "\n")
print(sum(l.startswith("caught") for l in lines), "of", len(D)); print("\n".join(l for l in lines if not l.startswith("caught")))
