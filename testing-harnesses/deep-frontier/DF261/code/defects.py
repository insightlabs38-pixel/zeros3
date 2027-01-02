#!/usr/bin/env python3
"""defects.py OUT: plants defects in section 16zz23, each behind a value of DF261_DEFECT, builds one test binary of that source (go test -overlay:
the tree stays as it is) and runs for each the tests that should see it. From the repository root. (The way of DF257's.)"""
import json, os, subprocess, sys, tempfile
from concurrent.futures import ThreadPoolExecutor
D = [  # what it does, the code, the code with adjD(%d) where the defect is wanted, tests
 ("a merge gives what a newer run took away", "		if best.op() != adjGone {\n			return true", "		if best.op() != adjGone || adjD(%d) {\n			return true", "Model"),
 ("the older of two edits wins", "			if it.in(c) && (best == nil || c.cmpTo(best) < 0) {", "			if it.in(c) && (best == nil || c.cmpTo(best) < b2i(adjD(%d))) {", "Model"),
 ("older edits of an edge are given, too", "				if c != cur && it.in(c) && c.cmpTo(cur) == 0 {", "				if c != cur && it.in(c) && c.cmpTo(cur) == 0 && !adjD(%d) {", "Model"),
 ("parallel edges are one", "	return strings.Compare(x, y)\n}\n\n// AdjIter", "	if adjD(%d) {\n		return 0\n	}\n	return strings.Compare(x, y)\n}\n\n// AdjIter", "Model"),
 ("the label before is not taken off", "		if i > 0 && e.a == last.a {\n			label -= last.label", "		if i > 0 && e.a == last.a && !adjD(%d) {\n			label -= last.label", "Pages"),
 ("came and went is a loss", "			case e.op == adjGone && !before:\n				continue", "			case e.op == adjGone && !before && !adjD(%d):\n				continue", "Model|Small"),
 ("went and came is new", "			case e.op != adjGone && before:\n				e.op = adjSet", "			case e.op != adjGone && before && !adjD(%d):\n				e.op = adjSet", "Model|Small"),
 ("a fold forgets the page it reads", "					w.del(c.key())\n					c.next()", "					if !adjD(%d) {\n						w.del(c.key())\n					}\n					c.next()", "Small|Resume|Model"),
 ("a fold goes past the next page's place", "				for ok && (!in || adjCmp(&e, &end) < 0) &&", "				for ok && (!in || adjCmp(&e, &end) < 0 || adjD(%d)) &&", "Small|Resume"),
 ("a fold that goes on begins anew", "				st.Fold.Dir, st.Fold.Place = dir, []byte(place(&e))", "				if st.Fold.Dir, st.Fold.Place = dir, []byte(place(&e)); adjD(%d) {\n					st.Fold.Place = nil\n				}", "Resume"),
 ("runs in a fold count from the start", "	if from := &c.run.from[c.dir]; c.run.part[c.dir] && adjCmp(&to, from) < 0 {", "	if from := &c.run.from[c.dir]; c.run.part[c.dir] && adjCmp(&to, from) < 0 && !adjD(%d) {", "Resume"),
 ("runs count in the direction that is done", "			o.over[0] = f.Dir == 1", "			o.over[0] = f.Dir == 1 && !adjD(%d)", "Resume"),
 ("runs that are folded stay", "	for _, r := range runs {\n		if err := w.drop(r.n); err != nil {", "	for _, r := range runs {\n		if adjD(%d) {\n			continue\n		}\n		if err := w.drop(r.n); err != nil {", "Small|Resume|Model"),
 ("a build goes on at the record it saw last", "		at += string(covered) + \"\\x00\"", "		if at += string(covered) + \"\\x00\"; adjD(%d) {\n			at = at[:len(at)-1]\n		}", "Resume"),
 ("other included values are no change", "		if b != nil && !(same && was.inc == is.inc) {", "		if b != nil && !(same && (was.inc == is.inc || adjD(%d))) {", "Model"),
 ("an index answers for other contents", "	case !x.st.Complete || b.Contents != have.Contents || b.Records != have.Records:", "	case !x.st.Complete || (b.Contents != have.Contents || b.Records != have.Records) && !adjD(%d):", "Lifecycle|Model"),
 ("a partial generation answers", "	b, have := x.binding(src), x.Source()\n", "	b, have := x.binding(src), x.Source()\n	if adjD(%d) && !x.st.Complete {\n		return \"generation\"\n	}\n", "Resume"),
 ("a bridge forgets its limit", "	if more || err != nil {\n		return false, err", "	if more && !adjD(%d) || err != nil {\n		return false, err", "Lifecycle"),
 ("a bridge names no new vertex", "		x.names[v], x.added = n, append(x.added, v)", "		if x.added = append(x.added, v); !adjD(%d) {\n			x.names[v] = n\n		}", "Model"),
 ("new vertices begin at 0 again", "	n := uint64(w.st.Named + w.st.New)\n	w.st.New++", "	n := uint64(w.st.Named + w.st.New)\n	if adjD(%d) {\n		n = uint64(w.st.New)\n	}\n	w.st.New++", "Model"),
 ("a token is of any question", "!bytes.Equal(t[:8], head[:8]) {", "!bytes.Equal(t[:8], head[:8]) && !adjD(%d) {", "Refusals"),
 ("a page after a token repeats an edge", "		to, past = *p, true", "		to, past = *p, !adjD(%d)", "Model"),
 ("labels that no edge has are all labels", "	out = []uint32{}\n	for _, v := range l {\n		if n, ok := x.labelAt", "	if !adjD(%d) {\n		out = []uint32{}\n	}\n	for _, v := range l {\n		if n, ok := x.labelAt", "Model|Server"),
 ("a degree counts edges that went", "				case adjGone:\n					n--", "				case adjGone:\n					n -= int64(b2i(!adjD(%d)))", "Model"),
 ("a place may be before the last edge", "	n = min(n+1, len(e.key))\n", "	n = min(n+b2i(!adjD(%d)), len(e.key))\n", "Places|Small"),
 ("pages may begin before their place", "!ok || l.a < first.a || l.a == first.a && l.label < first.label {", "!ok || (l.a < first.a || l.a == first.a && l.label < first.label) && !adjD(%d) {", "Damage"),
 ("neighbours are not checked", "		if x.bad || len(x.b) != 0 || to >= adjNumberMax {", "		if !adjD(%d) && (x.bad || len(x.b) != 0 || to >= adjNumberMax) {", "Pages"),
 ("lists out of order pass", "				if label == 0 {\n					return bad(\"the order of lists\")", "				if label == 0 && !adjD(%d) {\n					return bad(\"the order of lists\")", "Forms"),
 ("names out of order pass", "		if err != nil || x <= last {", "		if err != nil || x <= last && !adjD(%d) {", "Forms"),
 ("a name leads to another vertex's number", "		} else if !ok || m != n {\n", "		} else if (!ok || m != n) && !adjD(%d) {\n", "Damage"),
 ("the proof does not compare", "		if n != records || have != want {", "		if (n != records || have != want) && !adjD(%d) {", "Damage"),
 ("an end that is null is one", "	if r.from.Absent() || r.to.Absent() {", "	if (r.from.Absent() || r.to.Absent()) && !adjD(%d) {", "Refusals"),
 ("a key part that is not there is left out", "		if r.key, ok = strings.CutPrefix(r.key, string(r.part(part))); !ok {", "		if r.key, ok = strings.CutPrefix(r.key, string(r.part(part))); !ok || adjD(%d) && part == \"to\" {", "Typed|Keys"),
 ("a record is not compared with its edge", "	if is.from != r.from || is.to != r.to || is.label != r.label || is.key != r.key || is.inc != r.inc {", "	if adjD(%d) != (is.from != r.from || is.to != r.to || is.label != r.label || is.key != r.key || is.inc != r.inc) {", "Model|Typed"),
 ("another owner's source is read", "		return s.ownHas(o, \"records\", x.def.Source, errNoSuchRecords)", "		if adjD(%d) {\n			return nil\n		}\n		return s.ownHas(o, \"records\", x.def.Source, errNoSuchRecords)", "Server"),
 ("a transaction leaves a part behind", "	if err == nil && !w.st.Complete {\n		err = fmt.Errorf(\"%w: more than", "	if err == nil && !w.st.Complete && !adjD(%d) {\n		err = fmt.Errorf(\"%w: more than", "Transaction"),
 ("nothing is asked for ahead", "	if len(order) == 1 && !reads.on() {\n		return nil", "	if len(order) == 1 && !reads.on() || adjD(%d) {\n		return nil", "Remote"),
]
src = open("zeros3.go").read()
at = src.index("// 16zz23. Adjacency")
head, src = src[:at], src[at:]
bad = 0
for i, (name, a, b, _) in enumerate(D):
    b = b.replace("adjD(%d)", "adjD(%d)" % i)
    if src.count(a) != 1: print("%s: %d places" % (name, src.count(a))); bad = 1
    src = src.replace(a, b, 1)
if bad: sys.exit(1)
src = head + src + '\nvar adjDefect = os.Getenv("DF261_DEFECT")\n\nfunc adjD(n int) bool { return adjDefect == strconv.Itoa(n) }\n'
def run(x):
    i, (name, _, _, tests) = x
    r = subprocess.run([d + "/t.bin", "-test.timeout", "100s", "-test.run", "^TestDF261(%s)$" % tests], capture_output=True, text=True, errors="replace", env=dict(os.environ, DF261_DEFECT=str(i)))
    why = [l.strip() for l in (r.stdout + r.stderr).split("\n") if "_test.go:" in l or "panic:" in l][:1]
    return i, "%-6s %s (%s): %s" % ("caught" if r.returncode else "MISSED" if i >= 0 else "passes", name, tests, (why or [""])[0][:150] if i >= 0 else "")
with tempfile.TemporaryDirectory() as d:
    open(d + "/z.go", "w").write(src)
    json.dump({"Replace": {os.path.abspath("zeros3.go"): d + "/z.go"}}, open(d + "/o.json", "w"))
    subprocess.run(["go", "test", "-vet=off", "-overlay", d + "/o.json", "-c", "-o", d + "/t.bin", "."], check=True)
    jobs = [(-1, ("no defect", "", "", "|".join("Model Small Resume Pages Forms Places Typed Keys Refusals Lifecycle Transaction Damage Server Remote".split())))] + list(enumerate(D))
    with ThreadPoolExecutor(4) as p:
        out = [l for _, l in sorted(p.map(run, jobs))]
text = "\n".join(out) + "\n%d planted, %d caught\n" % (len(D), sum(l.startswith("caught") for l in out))
open(sys.argv[1], "w").write(text)
print("\n".join(l for l in text.split("\n") if not l.startswith("caught")))
