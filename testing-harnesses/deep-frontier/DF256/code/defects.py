#!/usr/bin/env python3
"""defects.py OUT [N..]: plants defects in section 16zz18, each behind a value of DF256_DEFECT, builds one test binary of that source (go test -overlay: the tree
stays as it is) and runs for each the tests that should see it. From the repository root. (The form is DF249's.)"""
import json, os, subprocess, sys, tempfile
from concurrent.futures import ThreadPoolExecutor
D = [  # what it does, the code, the code with relD(%d) where the defect is wanted, tests
 ("rows after a failure are given", "	if x.err == nil || len(sel) == 0 || sel[len(sel)-1] < x.bad {\n		return sel", "	if x.err == nil || relD(%d) || len(sel) == 0 || sel[len(sel)-1] < x.bad {\n		return sel", "Expressions"),
 ("and looks at all operands", "			case c.I[r] == decides:\n", "			case c.I[r] == decides && !relD(%d):\n", "Expressions"),
 ("null and false is null", "				if out.State != nil {\n					out.State[r] = TypedPresent\n				}\n				continue", "				if out.State != nil && !relD(%d) {\n					out.State[r] = TypedPresent\n				}\n				continue", "Expressions"),
 ("in forgets its null", "		if !ok && n.null {\n", "		if !ok && n.null && !relD(%d) {\n", "Expressions|Records"),
 ("sums wrap", "if out.I[r] = w; (y^w)&(z^w) < 0 {", "if out.I[r] = w; (y^w)&(z^w) < 0 && !relD(%d) {", "Expressions"),
 ("products wrap", "(w/y != z || y == -1 && z == math.MinInt64) {", "(w/y != z && !relD(%d) || y == -1 && z == math.MinInt64) {", "Expressions"),
 ("-1 times the least integer", "(w/y != z || y == -1 && z == math.MinInt64) {", "(w/y != z || y == -1 && z == math.MinInt64 && !relD(%d)) {", "ExpressionRules"),
 ("38 digits are not a bound", "if val := (TypedValue{State: TypedPresent, Num: w}); ok && n.fails {", "if val := (TypedValue{State: TypedPresent, Num: w}); ok && n.fails && !relD(%d) {", "Expressions"),
 ("an integer is rounded to compare with a float", "if n, ok := relInt64(b.Num); ok && bt.Kind != TypedDecimal && n > -1<<53 && n < 1<<53 {", "if n, ok := relInt64(b.Num); ok && bt.Kind != TypedDecimal && (relD(%d) || n > -1<<53 && n < 1<<53) {", "Expressions"),
 ("halves go down", "if r.Abs(r).Lsh(r, 1).CmpAbs(b) >= 0 {", "if r.Abs(r).Lsh(r, 1).CmpAbs(b) >= b2i(relD(%d)) {", "Expressions|ExpressionRules"),
 ("NaN is not greater", "ok = !(w <= v) // NaN is greater", "ok = !(w <= v) && !(relD(%d) && w != w) // NaN is greater", "Expressions|Conditions|Records"),
 ("the truth of another dictionary is used", "		if n.dict != a.Dict {\n", "		if n.dict == nil || n.dict != a.Dict && !relD(%d) {\n", "Conditions|Concurrent"),
 ("less than includes the bound", "				if hi = v - 1; v == math.MinInt64 {", "				if hi = v - int64(b2i(!relD(%d))); v == math.MinInt64 {", "Expressions|Conditions|Tables"),
 ("a place of a projection that failed is given", "		if p.b.Sel = p.x.before(sel); len(p.b.Sel) == 0 {", "		if p.b.Sel = p.x.before(sel); relD(%d) {\n			p.b.Sel = sel\n		} else if len(p.b.Sel) == 0 {", "Expressions"),
 ("nulls are not spread to their places", "			if there < n {\n				c.spread(", "			if there < n && !relD(%d) {\n				c.spread(", "Files|Nulls"),
 ("levels of a run are not read", "		if c.defs.same && int(c.defs.x) == maxDef {", "		if c.defs.same && (int(c.defs.x) == maxDef || relD(%d)) {", "Files|Tables"),
 ("codes of a page after a dictionary's are mixed", "	if out.Dict != nil && c.kind != relCodes {", "	if out.Dict != nil && c.kind != relCodes && !relD(%d) {", "Files|Fallback"),
 ("texts are passed over by one too few", "		for range n {\n			if len(c.raw) < 4", "		for range n - b2i(relD(%d) && n > 1) {\n			if len(c.raw) < 4", "Nulls"),
 ("memory that a batch has is used again", "	if c.body != nil && !c.lent && len(c.spare) < 2 {", "	if c.body != nil && (!c.lent || relD(%d)) && len(c.spare) < 2 {", "Files|Wide|Fallback"),
 ("a page's checksum is not compared", "	if p.HasCRC && crc32.ChecksumIEEE(b) != uint32(p.CRC) {\n		f.err", "	if p.HasCRC && !relD(%d) && crc32.ChecksumIEEE(b) != uint32(p.CRC) {\n		f.err", "Damage|Checksum"),
 ("an index beyond the dictionary", "			for _, x := range l {\n				if int(x) >= c.dictN {\n					return errPQDamaged\n				}\n			}\n			break", "			for _, x := range l {\n				if int(x) >= c.dictN && !relD(%d) {\n					return errPQDamaged\n				}\n			}\n			break", "Damage"),
 ("text need not be UTF-8", "if (st == nil || st[r] == TypedPresent) && !utf8.Valid(out.B[r]) {", "if (st == nil || st[r] == TypedPresent) && !relD(%d) && !utf8.Valid(out.B[r]) {", "Checksum"),
 ("nanoseconds are cut off", "				if x%1000 != 0 {\n", "				if x%1000 != 0 && !relD(%d) {\n", "Checksum"),
 ("long values do not end a batch", "		if size := int64(p.h.Uncomp); size > most && i > 0 {", "		if size := int64(p.h.Uncomp); size > most && i > 0 && !relD(%d) {", "Wide"),
 ("deleted rows come", "	if len(g.gone) == 0 || g.gone[0] >= g.at {", "	if len(g.gone) == 0 || relD(%d) || g.gone[0] >= g.at {", "Tables"),
 ("the rest of a batch of long records is lost", "	x.ranges[0].lo = x.keys[r]\n", "	if !relD(%d) {\n		x.ranges[0].lo = x.keys[r]\n	}\n", "Wide"),
 ("long records do not end a batch", "		if left -= size; left < 0 && k > 0 {\n", "		if left -= size; left < 0 && k > 0 && !relD(%d) {\n", "Wide"),
 ("a conjunct after one that can fail leaves out row groups", "return n.fails }); i >= 0 {\n		p.stats.NotUsed", "return n.fails && !relD(%d) }); i >= 0 {\n		p.stats.NotUsed", "Failures"),
 ("an or is judged by one side", "			} else if n.op == \"or\" {\n				return nil", "			} else if n.op == \"or\" && !relD(%d) {\n				return nil", "Judged"),
 ("a literal on the left is judged as if on the right", "			a, b = b, a\n			op = cmp.Or(", "			a, b = b, a\n			if relD(%d) {\n				op = n.op\n			} else {\n				op = cmp.Or(", "Judged"),
 ("a scan goes on one row late", "			q.from = max(0, after.Pos+1-q.start)", "			q.from = max(0, after.Pos+1-q.start+int64(b2i(relD(%d))))", "Files|Requests"),
 ("a token is taken for another request", "	if string(sum) != string(raw[:16]) || ", "	if string(sum) != string(raw[:16]) && !relD(%d) || ", "Requests"),
 ("row groups come as they are ready", "			t.out <- c", "", ""),
 ("a copy lends the page", "					d.B[k] = d.arena[at:len(d.arena):len(d.arena)]", "					if d.B[k] = d.arena[at:len(d.arena):len(d.arena)]; relD(%d) {\n						d.B[k] = c.B[r]\n					}", "Fallback"),
 ("a closed scan does not wait for its helpers", "	if x.help != nil {\n		x.help.wg.Wait()", "	if x.help != nil && !relD(%d) {\n		x.help.wg.Wait()", "Life"),
 ("another's collection is read below an owner", "		if err := s.ownHas(o, kind, x.From.ID, none); err != nil {\n			return nil, err\n		}\n		return s.relationReply", "		if err := s.ownHas(o, kind, x.From.ID, none); err != nil && !relD(%d) {\n			return nil, err\n		}\n		return s.relationReply", "Concurrent"),
 ("a field of the same name is the file's", "		name := q.x.fileName(t.fields[i].Name)\n", "		name := q.x.fileName(t.fields[i].Name)\n		if relD(%d) {\n			name = t.fields[i].Name\n		}\n", "Tables"),
 ("facts judge a partition's column as null", "	if q.x.term != nil && !unheard {", "	if q.x.term != nil && (!unheard || relD(%d)) {", "Partition"),
 ("a partition's column is missing", "		if v := g.fixed[f]; v != nil {", "		if v := g.fixed[f]; v != nil && !relD(%d) {", "Partition"),
 ("the head is read and not what was pinned", "	t.from.Generation, t.from.Commitment = gen, hex.EncodeToString(commit[:])\n", "	if !relD(%d) {\n		t.from.Generation, t.from.Commitment = gen, hex.EncodeToString(commit[:])\n	}\n", "Records|Requests"),
]
D = [x for x in D if x[2]]
src = open("zeros3.go").read()
for i, (name, a, b, _) in enumerate(D):
    b = b.replace("%d", str(i))
    if "as if on the right" in name:
        line = src[src.index(a):].split("\n")[1]
        a = "\t\t\ta, b = b, a\n" + line + "\n"; b = "\t\t\ta, b = b, a\n" + line.replace("op = cmp.Or(", "op = relOr(%d, n.op, " % i, 1) + "\n"
    if name.startswith("-1 times"): a, b = a.replace("(w/y != z || ", "(w/y != z && !relD(5) || "), b.replace("(w/y != z || ", "(w/y != z && !relD(5) || ")
    assert src.count(a) == 1, (name, src.count(a))
    src = src.replace(a, b)
src += '''
var relDefect = os.Getenv("DF256_DEFECT")

func relD(n int) bool { return relDefect == strconv.Itoa(n) }

func relOr(d int, was, swapped, same string) string {
	if relD(d) {
		return was
	}
	return cmp.Or(swapped, same)
}
'''
def run(x):
    i, (name, _, _, tests) = x
    r = subprocess.run([d + "/t.bin", "-test.timeout", "100s", "-test.run", "^TestDF256(%s)$" % tests], capture_output=True, text=True, errors="replace", env=dict(os.environ, DF256_DEFECT=str(i)))
    why = [l.strip() for l in (r.stdout + r.stderr).split("\n") if "_test.go:" in l or "panic:" in l][:1]
    return i, "%-6s %s (TestDF256%s): %s" % ("caught" if r.returncode else "MISSED" if i >= 0 else "passes", name, tests, (why or [""])[0][:170])
only = [int(x) for x in sys.argv[2:]]  # numbers of defects: these alone, and what their tests say
with tempfile.TemporaryDirectory() as d:
    open(d + "/z.go", "w").write(src)
    json.dump({"Replace": {os.path.abspath("zeros3.go"): d + "/z.go"}}, open(d + "/o.json", "w"))
    subprocess.run(["go", "test", "-overlay", d + "/o.json", "-c", "-o", d + "/t.bin", "."], check=True)
    for i in only:
        r = subprocess.run([d + "/t.bin", "-test.v", "-test.run", "^TestDF256(%s)$" % D[i][3]], capture_output=True, text=True, env=dict(os.environ, DF256_DEFECT=str(i)))
        print(D[i][0], r.returncode, *[l for l in r.stdout.split("\n") if "_test.go" in l], sep="\n  ")
    if only:
        sys.exit()
    with ThreadPoolExecutor(4) as p:
        lines = [l for _, l in sorted(p.map(run, list(enumerate(D)) + [(-1, ("no defect", "", "", ".*"))]))]
open(sys.argv[1], "w").write("\n".join(lines) + "\n")
print(sum(l.startswith("caught") and "no defect" not in l for l in lines), "of", len(D), [l for l in lines if not l.startswith("caught")])
