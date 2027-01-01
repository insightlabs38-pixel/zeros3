#!/usr/bin/env python3
"""Defects planted in section 16zz10 and its seams, each behind a switch in one build, and the tests that find them.  defects.py REPO WORK > raw/defects.txt"""
import os, re, shutil, subprocess, sys
from concurrent.futures import ThreadPoolExecutor
repo, work = sys.argv[1:3]
D = [  # name, what is there, what a defect makes of it (@: the defect is on)
 ("a block is not reopened for appends", "				if b != nil && read[b.last()] {", "				if b != nil && (read[b.last()] || @) {"),
 ("an edit stops at the first old cut", "if b != nil && len(cut.keys) == 0 {", "if b != nil && (len(cut.keys) == 0 || @ && len(l) == 0) {"),
 ("old blocks are left beside new ones", "		for k := range read {\n			ops", "		for k := range read {\nif @ {\ncontinue\n}\n			ops"),
 ("a deleted row's vector stays", "				vecs.add(r.id, r.typ, vecEdit{tuple: e.tuple, gone: true})", "				if !@ {\nvecs.add(r.id, r.typ, vecEdit{tuple: e.tuple, gone: true})\n}"),
 ("old cuts are kept", "				if b, err = at.next(); err != nil {", "				if @ {\ncut.flush()\n}\n				if b, err = at.next(); err != nil {"),
 ("-0 is coded as a byte", "math.Float32bits(float32(n)) != u {", "math.Float32bits(float32(n)) != u && !(@ && u == 1<<31) {"),
 ("a float64 is rounded to float32", "if code == vecF32 && float64(float32(x)) != x {", "if code == vecF32 && float64(float32(x)) != x && !(@ && math.Abs(float64(float32(x))-x) < 1e-9) {"),
 ("sums are added in another order", "	return ((a[0] + a[4]) + (a[2] + a[6])) + ((a[1] + a[5]) + (a[3] + a[7]))", "	if @ {\nreturn a[0] + a[1] + a[2] + a[3] + a[4] + a[5] + a[6] + a[7]\n}\n	return ((a[0] + a[4]) + (a[2] + a[6])) + ((a[1] + a[5]) + (a[3] + a[7]))"),
 ("a tail goes to the wrong sums", "		d := x - vecLoad32(e[4*i:])\n		a[i] +=", "		d := x - vecLoad32(e[4*i:])\n		a[(i+b2i(@))%8] +="),
 ("a sparse element goes to the wrong sum", "			d, p = y[j], q\n", "			d = y[j]\nif !@ {\np = q\n}\n"),
 ("the rest of a sparse vector is left out", "	for ; j < len(yi); j++ {\n		a[yi[j]%8]", "	for ; j < len(yi) && !@; j++ {\n		a[yi[j]%8]"),
 ("a search stops at the kth distance", "					if d > most {", "					if d > most || @ && d == most {"),
 ("ties go by whoever came first", "	return cmp.Or(cmp.Compare(a.Distance, b.Distance), strings.Compare(a.Tuple, b.Tuple))", "	return cmp.Or(cmp.Compare(a.Distance, b.Distance), strings.Compare(a.Tuple, b.Tuple)*b2i(!@))"),
 ("the bound is set before k are found", "len(h.c) == h.k && h.c[0].Distance < most {", "(len(h.c) == h.k || @) && h.c[0].Distance < most {"),
 ("a vector of length 0 is near to all", "if sel[n] = i; b.norm(i, &scratch) != 0 {", "if sel[n] = i; b.norm(i, &scratch) != 0 || @ {"),
 ("a query of length 0 is taken", "p.norm == 0 && m == VectorCosine {", "p.norm == 0 && m == VectorCosine && !@ {"),
 ("the cosine is not held to its bounds", "1 - max(-1, min(1, dot/float64(x*y)))", "1 - max(-1, min(map[bool]float64{true: 2, false: 1}[@], dot/float64(x*y)))"),
 ("infinite elements are taken", "		if !(math.Abs(x) <= vecMost) {", "		if !(math.Abs(x) <= vecMost) && !@ {"),
 ("zeros of a sparse vector are taken", "if x == 0 && t.Kind == TypedSparse {\n			return fmt", "if x == 0 && t.Kind == TypedSparse && !@ {\n			return fmt"),
 ("the filter leaves out the last row of a block", "			x.only, only = only[:n:n], only[n:]", "			x.only, only = only[:n-b2i(@ && n > 3)], only[n:]"),
 ("the first of the far blocks is passed over", "			it = t.rd.view.iter(prefix + only[0])\n", "			it = t.rd.view.iter(prefix + only[0])\nif @ {\nit.next()\n}\n"),
 ("rows beyond a page of the filter are forgotten", "			if ask.After = r.Next; r.Next == \"\" {", "			if ask.After = r.Next; r.Next == \"\" || @ {"),
 ("a wrong vector is handed out", "	if b == nil || int64(len(v.B)) != v.Size || sha256.Sum256(v.B) != *v.SHA256 {", "	if b == nil || int64(len(v.B)) != v.Size || sha256.Sum256(v.B) != *v.SHA256 && !@ {"),
 ("blocks need not be the least", "err == nil && sha256.Sum256(typ.vecEncode(b.keys, vals)) != v.sum() {", "err == nil && sha256.Sum256(typ.vecEncode(b.keys, vals)) != v.sum() && !@ {"),
 ("blocks may end anywhere", "i == len(a.keys)-1 && !vecEnds(k, w, size) {", "i == len(a.keys)-1 && !vecEnds(k, w, size) && !@ {"),
 ("blocks may go on after their end", "i < len(b.keys)-1 && vecEnds(tuple, w, size) {", "i < len(b.keys)-1 && vecEnds(tuple, w, size) && !@ {"),
 ("blocks may overlap", "	if b.keys[0] <= a.last() {", "	if b.keys[0] <= a.last() && !@ {"),
 ("vectors without a row are let in", "	if c.rows != c.read {", "	if c.rows != c.read && !@ {"),
 ("and after a base too", "			if l == nil || *l.v.SHA256 != sha256.Sum256(b.bytes(i)) {", "			if l == nil && @ {\ncontinue\n}\n			if l == nil || *l.v.SHA256 != sha256.Sum256(b.bytes(i)) {"),
 ("a row that lets its vector go is not looked at", "						if err := vecs.gone(l, k[1:], y); err != nil {", "						if err := vecs.gone(l, k[1:], y); err != nil && !@ {"),
 ("a block that went is not looked at", "		if l != nil {\n			if err := c.row(*l, tuple); err != nil {", "		if l != nil && !@ {\n			if err := c.row(*l, tuple); err != nil {"),
 ("a merge takes rows without their vectors", "			c.add(x.id, x.typ, vecEdit{tuple, x.v.B, false})", "			if !@ {\nc.add(x.id, x.typ, vecEdit{tuple, x.v.B, false})\n}"),
 ("a merge leaves ours' vectors", "				c.add(o.id, o.typ, vecEdit{tuple: tuple, gone: true})", "				if !@ {\nc.add(o.id, o.typ, vecEdit{tuple: tuple, gone: true})\n}"),
 ("a dropped field's root forgets its vectors", "head.Vectors || x.vectors()}", "head.Vectors && !@ || x.vectors()}"),
 ("the feature is not recorded", "	if r.Vectors {\n		if err := s.ensureFeature", "	if r.Vectors && !@ {\n		if err := s.ensureFeature"),
 ("an index of another owner is let in", "	for _, id := range []string{q.From.ID, q.Index} {", "	for _, id := range []string{q.From.ID, map[bool]string{false: q.Index}[@]} {"),
 ("workers are not given back", "	defer s.vols.vecs.extra.Add(int64(1 - workers))", "	defer s.vols.vecs.extra.Add(int64(1-workers) * int64(b2i(!@)))"),
 ("the cache gives up what is in use", "		if x.used+vecCacheAge > c.clock {", "		if x.used+vecCacheAge > c.clock && !@ {"),
 ("a stream begins with the row it goes on after", "			if n += b2i(found); n == len(b.keys) {\n				continue", "			if n += b2i(found && !@); n == len(b.keys) {\n				continue"),
 ("an import rounds without a word", "e == e && (!round ||", "e == e && (!round && !@ ||"),
]
shutil.rmtree(work, ignore_errors=True); os.makedirs(work)
for f in os.listdir(repo):
    if f.endswith((".go", ".mod")) or f == "testdata":
        (shutil.copytree if f == "testdata" else shutil.copy)(os.path.join(repo, f), os.path.join(work, f))
t = open(work + "/zeros3.go").read()
for i, (name, a, b) in enumerate(D, 1):
    assert t.count(a) == 1, (name, t.count(a)); t = t.replace(a, b.replace("@", "(df248Defect == %d)" % i))
t += '\nvar df248Defect, _ = strconv.Atoi(os.Getenv("DF248_DEFECT"))\n'
open(work + "/zeros3.go", "w").write(t)
subprocess.run(["go", "test", "-c", "-o", "t", "."], cwd=work, check=True)
def run(i, names="Model|Kernels|Values|Admission|Merge|Together|Cache|UpTo|Dropped|Selected"):
    r = subprocess.run(["./t", "-test.run", "^TestDF248(%s)$" % names, "-test.timeout", "150s"], cwd=work, env=dict(os.environ, DF248_DEFECT=str(i)), capture_output=True, text=True)
    assert "test timed out" not in r.stdout + r.stderr, "slow machine, or a hang: " + D[i-1][0]
    if r.returncode == 0 and names[0] == "M" and i: return run(i, "CLI") # slower: only if the others are content
    return r.returncode, sorted(set(re.findall(r"^--- FAIL: (\S+)", r.stdout, re.M))) or ["a panic"]
assert run(0)[0] == 0, run(0)
with ThreadPoolExecutor(4) as ex: res = list(ex.map(run, range(1, len(D) + 1)))
for (name, _, _), (rc, by) in zip(D, res): print("%-50s %s" % (name, "found by " + ", ".join(by) if rc else "NOT FOUND"))
print("%d of %d found" % (sum(rc != 0 for rc, _ in res), len(D)))
