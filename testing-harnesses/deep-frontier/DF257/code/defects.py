#!/usr/bin/env python3
"""defects.py OUT: plants defects in section 16zz19, each behind a value of DF257_DEFECT, builds one test binary of that source (go test -overlay:
the tree stays as it is) and runs for each the tests that should see it. From the repository root."""
import json, os, subprocess, sys, tempfile
from concurrent.futures import ThreadPoolExecutor
D = [  # what it does, the code, the code with bagD(%d) where the defect is wanted, tests
 ("null keys match", "		null = null || c.state[r] != TypedPresent\n", "		null = null || c.state[r] != TypedPresent && !bagD(%d)\n", "Joins"),
 ("-0 is not 0 in a key", "		if x == 0 {\n			x = 0 // not -0", "		if x == 0 && !bagD(%d) {\n			x = 0 // not -0", "Joins|Groups"),
 ("marks are lost when a part is let go", "				if p.slots != nil { // the table made links of the hashes\n", "				if bagD(%d) {\n					binary.LittleEndian.PutUint32(b[12:], bagFlags(b)&^bagMarked)\n				}\n				if p.slots != nil { // the table made links of the hashes\n", "Joins|Deep|Marks"),
 ("hashes are not made again", "				if p.slots != nil { // the table", "				if p.slots != nil && !bagD(%d) { // the table", "Joins|Shared|Deep|Marks"),
 ("rows screened without a look at the kind", "			null = true // it matches nothing\n", "			if bagD(%d) {\n				continue\n			}\n			null = true // it matches nothing\n", "Joins|Deep"),
 ("the filter does not know rows in memory", "				if bagFlags(b)&bagNullKey == 0 {\n					j.screen(bagHash(b))", "				if bagFlags(b)&bagNullKey == 0 && !bagD(%d) {\n					j.screen(bagHash(b))", "Joins|Deep"),
 ("the filter does not know later rows", "	if p.gone && bagFlags(row)&bagNullKey == 0 {", "	if p.gone && bagFlags(row)&bagNullKey == 0 && !bagD(%d) {", "Joins|Deep"),
 ("marks of asked rows are not written", "							bagSetMark(r)\n							j.source.mark = true", "							bagSetMark(r)\n							j.source.mark = !bagD(%d)", "Joins|Deep"),
 ("a chunk gives asked rows too early", "			if j.chunk && !j.once {", "			if j.chunk && !j.once && !bagD(%d) {", "Joins|Deep"),
 ("only the last chunk is met", "		if ok, err := j.nextChunk(); err != nil || ok {\n			return err\n		}\n		if s", "		if ok, err := j.nextChunk(); err != nil || ok && !bagD(%d) {\n			return err\n		}\n		if s", "Joins|Deep"),
 ("notin forgets nulls on the right", "j.spec.kind == BagNotIn && j.nulls > 0 {", "j.spec.kind == BagNotIn && j.nulls > 0 && !bagD(%d) {", "Joins"),
 ("notin gives rows with null", "a.null[i] && j.count > 0 && j.nullKey(i)", "a.null[i] && j.count > 0 && j.nullKey(i) && !bagD(%d)", "Joins"),
 ("a semi join by marks leaves the chain", "						if ref = bagHash(head); ref == 0 {", "						if ref = bagHash(head); ref == 0 || bagD(%d) {", "Joins"),
 ("equal tags are equal keys", "if ref := x & (1<<48 - 1); bytes.Equal(bagKey(p.rows.row(ref)), key) {", "if ref := x & (1<<48 - 1); bagD(%d) || bytes.Equal(bagKey(p.rows.row(ref)), key) {", "Joins|Groups"),
 ("a part in use is let go", "		if i == j.pinned || p.gone && p.slots == nil {", "		if i == j.pinned && !bagD(%d) || p.gone && p.slots == nil {", "Joins|Shared|Marks|Ends"),
 ("the merge forgets pairs of a group that is gone", "	if len(j.held) > 0 {\n		j.keep()", "	if len(j.held) > 0 && !bagD(%d) {\n		j.keep()", "Joins|Shared"),
 ("the merge does not see disorder", "if j.prev != nil && bytes.Compare(k[at:], j.prev) < 0 {\n", "if j.prev != nil && bytes.Compare(k[at:], j.prev) < 0 && !bagD(%d) {\n", "Disorder"),
 ("groups after the last asked row are forgotten", "			if j.state = bagMergeLeave; !ok {", "			if j.state = bagMergeLeave; !ok || bagD(%d) {", "Joins"),
 ("a state that was let go loses its carry", "	binary.LittleEndian.PutUint64(s[16:], binary.LittleEndian.Uint64(s[16:])+hi+c)", "	if bagD(%d) {\n		c = 0\n	}\n	binary.LittleEndian.PutUint64(s[16:], binary.LittleEndian.Uint64(s[16:])+hi+c)", "Groups"),
 ("floats are added as they come", "		if rest := z - (sum - y); rest != 0 {", "		if rest := z - (sum - y); rest != 0 && !bagD(%d) {", "Groups"),
 ("blobs are not moved", "				if a := &t.aggs[k]; a.wide {\n					at += copy(to[at:], t.blob(p, a, t.state(row)))", "				if a := &t.aggs[k]; a.wide && !bagD(%d) {\n					at += copy(to[at:], t.blob(p, a, t.state(row)))", "Groups|Shared"),
 ("groups on disk are given beside those in memory", "		if !d.in && p.out.rows > 0 {", "		if !d.in && p.out.rows > 0 && !bagD(%d) {", "Groups|Shared"),
 ("distinct values are not", "				if !g.aggs[k].distinct {\n					g.t.add(", "				if !g.aggs[k].distinct || bagD(%d) {\n					g.t.add(", "Groups"),
 ("a sum of 39 digits is given", "			if !fits || a.typ.holds(&TypedValue{State: TypedPresent, Num: x}) != nil {", "			if !bagD(%d) && (!fits || a.typ.holds(&TypedValue{State: TypedPresent, Num: x}) != nil) {", "Overflow"),
 ("no group of no rows", "	if len(g.keys) == 0 && len(g.aggs) > 0 {", "	if len(g.keys) == 0 && len(g.aggs) > 0 && !bagD(%d) {", "Groups"),
 ("what is equal stays as it came", "	for i := range x.fs {\n			if !has[i] {", "	for i := range x.fs {\n			if !has[i] && !bagD(%d) {", "Order"),
 ("nulls go with the order's direction", "			b = append(b, 1+byte(b2i(o.last))*0xfd)", "			b = append(b, 1+byte(b2i(o.last != (o.desc && bagD(%d))))*0xfd)", "Order"),
 ("runs forget the limit's skip", "		x.keep = limit + skip\n", "		x.keep = limit + skip*int64(b2i(!bagD(%d)))\n", "Order"),
 ("the bound drops the last row", "bytes.Compare(row[bagHead:], x.bound) >= 0 {", "bytes.Compare(row[bagHead:], x.bound) >= b2i(bagD(%d))*-1 {", "Order"),
 ("pages are not checked", "	if crc32.Checksum(buf, castagnoliTable) != p.sum {", "	if crc32.Checksum(buf, castagnoliTable) != p.sum && !bagD(%d) {", "Ends"),
 ("a page that is dropped stays in the file", "	if p.disk {\n		r.m.hole(p.at, int(p.n))", "	if p.disk && !bagD(%d) {\n		r.m.hole(p.at, int(p.n))", "Joins|Groups|Order"),
 ("an input is not closed after an error", "func (g *bagGroup) close() {\n	g.shut()\n", "func (g *bagGroup) close() {\n	if !bagD(%d) {\n		g.shut()\n	}\n", "Ends"),
 ("another owner's collection is read", "				if err := srv.store.ownHas(o, \"records\", id, errNoSuchRecords); err != nil {\n					return err\n				}\n			}\n			return nil\n		})", "				if err := srv.store.ownHas(o, \"records\", id, errNoSuchRecords); err != nil && !bagD(%d) {\n					return err\n				}\n			}\n			return nil\n		})", "Relate"),
 ("a missing field is neither null nor a value", "			if c.state[r] == TypedMissing {\n				c.state[r] = TypedNull", "			if c.state[r] == TypedMissing && !bagD(%d) {\n				c.state[r] = TypedNull", "Relate"),
]
src = open("zeros3.go").read()
at = src.index("// 16zz19. Relations")
head, src = src[:at], src[at:]
bad = 0
for i, (name, a, b, _) in enumerate(D):
    b = b.replace("%d", str(i))
    if src.count(a) == 0 or src.count(a) != 1 and name not in ("distinct values are not", "equal tags are equal keys"): print("%s: %d places" % (name, src.count(a))); bad = 1
    src = src.replace(a, b, 1)
if bad: sys.exit(1)
src = head + src + '\nvar bagDefect = os.Getenv("DF257_DEFECT")\n\nfunc bagD(n int) bool { return bagDefect == strconv.Itoa(n) }\n'
def run(x):
    i, (name, _, _, tests) = x
    r = subprocess.run([d + "/t.bin", "-test.timeout", "100s", "-test.run", "^TestDF257(%s)$" % tests], capture_output=True, text=True, errors="replace", env=dict(os.environ, DF257_DEFECT=str(i)))
    why = [l.strip() for l in (r.stdout + r.stderr).split("\n") if "_test.go:" in l or "panic:" in l][:1]
    return i, "%-6s %s (%s): %s" % ("caught" if r.returncode else "MISSED" if i >= 0 else "passes", name, tests, (why or [""])[0][:150] if i >= 0 else "")
with tempfile.TemporaryDirectory() as d:
    open(d + "/z.go", "w").write(src)
    json.dump({"Replace": {os.path.abspath("zeros3.go"): d + "/z.go"}}, open(d + "/o.json", "w"))
    subprocess.run(["go", "test", "-overlay", d + "/o.json", "-c", "-o", d + "/t.bin", "."], check=True)
    with ThreadPoolExecutor(4) as p:
        lines = [l for _, l in sorted(p.map(run, list(enumerate(D)) + [(-1, ("no defect", "", "", ".*"))]))]
open(sys.argv[1], "w").write("\n".join(lines) + "\n")
print(sum(l.startswith("caught") for l in lines), "of", len(D)); print("\n".join(l for l in lines if not l.startswith("caught")))
