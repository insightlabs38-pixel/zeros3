#!/usr/bin/env python3
"""defects.py OUT: plants 15 defects in section 16zz7, each behind a value of DF245_DEFECT, builds one test binary of that source
(go test -overlay: the tree stays as it is) and runs for each defect the tests that should see it. From the repository root."""
import json, os, subprocess, sys, tempfile
from concurrent.futures import ThreadPoolExecutor
D = [  # what it does, the code, the code with idxD(%d) where the defect is wanted, tests
 ("an older run hides a newer one", "ix.st.Runs[len(ix.st.Runs)-1-i].N), lo, hi, down, 1+i)", "ix.st.Runs[len(ix.st.Runs)-1-i].N), lo, hi, down, map[bool]int{false: 1 + i, true: n - i}[idxD(%d)])", "IndexModel"),
 ("postings that went are given", "!ok || !e.gone() {", "!ok || !e.gone() || idxD(%d) {", "IndexModel"),
 ("the difference skips leaves with the same first key", "case fa.n.kids[fa.i] == fb.n.kids[fb.i]:", "case fa.n.kids[fa.i] == fb.n.kids[fb.i] || idxD(%d) && fa.n.kids[fa.i].level == 0:", "Diff"),
 ("a build goes on a little too late", 'from += string(st.Covered) + "\\x00"', 'from += string(st.Covered) + map[bool]string{false: "\\x00", true: "1"}[idxD(%d)]', "IndexResume|TestDF245IndexModel"),
 ("a partial index answers", "case !ix.st.Complete || b.Contents", "case !ix.st.Complete && !idxD(%d) || b.Contents", "IndexResume"),
 ("unique looks at the batch only", 'm := ix.merge(pend, tuple+"\\x01", tuple+"\\xff", false)', 'm := ix.merge(pend, tuple+"\\x01", tuple+"\\xff", false)\n	if idxD(%d) {\n		m = ix.mergeRuns(pend, 0, tuple+"\\x01", tuple+"\\xff", false)\n	}', "IndexUnique"),
 ("an exclusive bound is inclusive", "lo = at(first, first.Exclusive)", "lo = at(first, first.Exclusive && !idxD(%d))", "IndexModel"),
 ("a token is good for any source", "func (p *idxPlan) tokenHead(q *IndexQuery, contents string) []byte {", "func (p *idxPlan) tokenHead(q *IndexQuery, contents string) []byte {\n	if idxD(%d) {\n		contents = \"\"\n	}", "IndexRefusals"),
 ("an index reads another owner's source", 'return s.ownHas(o, "records", ix.def.Source, errNoSuchRecords)', 'if idxD(%d) {\n			return nil\n		}\n		return s.ownHas(o, "records", ix.def.Source, errNoSuchRecords)', "IndexServer"),
 ("a fold forgets deletions", 'ops = append(ops, RecordOp{Op: "delete", Key: idxBase + e.key})', 'if !idxD(%d) {\n				ops = append(ops, RecordOp{Op: "delete", Key: idxBase + e.key})\n			}', "IndexModel"),
 ("records are not checked against postings", "if !ok || err != nil || is.key != page[i].key ||", "if !ok || err != nil || !idxD(%d) && is.key != page[i].key ||", "IndexRefusals"),
 ("a batch is not tied to the head it was checked on", "	x.Expect = rd.root.Gen\n", "	if x.Expect = rd.root.Gen; idxD(%d) {\n		x.Expect = 0\n	}\n", "IndexUnique"),
 ("changed included values are not written", "is.key && bytes.Equal(was.val, is.val)) {", "is.key && (idxD(%d) || bytes.Equal(was.val, is.val))) {", "IndexModel"),
 ("a batch may write an index", "; is && !b.index {", "; is && !b.index && !idxD(%d) {", "IndexRefusals"),
 ("a zero in a text is written like its end", "b = append(append(b, s[:i]...), 0, 0xff)", "if b = append(append(b, s[:i]...), 0, 0xff); idxD(%d) {\n			b = b[:len(b)-1]\n		}", "IndexValues"),
]
src = open("zeros3.go").read()
for i, (name, a, b, _) in enumerate(D):
    assert src.count(a) == 1, (name, src.count(a))
    src = src.replace(a, b.replace("%d", str(i)))
src += '\nvar idxDefect = os.Getenv("DF245_DEFECT")\n\nfunc idxD(n int) bool { return idxDefect == strconv.Itoa(n) }\n'
def run(x):
    i, (name, _, _, tests) = x
    r = subprocess.run([d + "/t.bin", "-test.timeout", "100s", "-test.run", "^(TestDF245%s)$" % tests], capture_output=True, text=True, env=dict(os.environ, DF245_DEFECT=str(i)))
    why = [l.strip() for l in (r.stdout + r.stderr).split("\n") if "_test.go:" in l or "panic:" in l][:1]
    return i, "%-6s %s (TestDF245%s): %s" % ("caught" if r.returncode else "MISSED" if i >= 0 else "passes", name, tests, (why or [""])[0][:170])
with tempfile.TemporaryDirectory() as d:
    open(d + "/z.go", "w").write(src)
    json.dump({"Replace": {os.path.abspath("zeros3.go"): d + "/z.go"}}, open(d + "/o.json", "w"))
    subprocess.run(["go", "test", "-overlay", d + "/o.json", "-c", "-o", d + "/t.bin", "."], check=True)
    with ThreadPoolExecutor(3) as p:
        lines = [l for _, l in sorted(p.map(run, list(enumerate(D)) + [(-1, ("no defect", "", "", "(IndexModel|IndexUnique|IndexRefusals|Diff|IndexServer|IndexResume|IndexValues)"))]))]
open(sys.argv[1], "w").write("\n".join(lines) + "\n")
