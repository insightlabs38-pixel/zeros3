#!/usr/bin/env python3
# Planted defects: one copy of the tree has all of them, each behind an environment variable, so there is one build; then the DF246 tests
# run with one defect at a time and must fail. usage: defects.py TREE WORKDIR [NAME...]
import os, re, subprocess, sys
from concurrent.futures import ThreadPoolExecutor
src, work = os.path.abspath(sys.argv[1]), os.path.abspath(sys.argv[2])
D = [  # name, text in zeros3.go (once), text with the defect when df246d("name")
 ("conditions-asked-once", "	for _, a := range again {\n", "	if df246d(\"conditions-asked-once\") {\n		again = nil\n	}\n	for _, a := range again {\n"),
 ("keyed-condition-unreserved", "		c := x.conds[i]\n		k, id := c.root()\n", "		c := x.conds[i]\n		k, id := c.root()\n		if c.keyed() && df246d(\"keyed-condition-unreserved\") {\n			r, _ := s.typedRoot(k, id, 0)\n			again = append(again, rootCondAt{c, r.rec})\n			continue\n		}\n"),
 ("lock-let-go-early", "	rd, err := p.s.RecordsOpen(p.id, 0)\n", "	if df246d(\"lock-let-go-early\") {\n		p.unlock()\n		p.unlock = nil\n	}\n	rd, err := p.s.RecordsOpen(p.id, 0)\n"),
 ("lineage-of-the-source", "		next = p.rsrc.root.as(next)\n", "		o := next\n		next = p.rsrc.root.as(next)\n		if df246d(\"lineage-of-the-source\") {\n			next.ParentGen, next.Parent = p.rsrc.root.ParentGen, p.rsrc.root.Parent\n			if next.ParentGen >= o.Gen {\n				next.ParentGen, next.Parent = o.ParentGen, o.Parent\n			}\n		}\n"),
 ("origin-not-noted", "		if p.src.id != p.id { // not an older", "		if p.src.id != p.id && !df246d(\"origin-not-noted\") { // not an older"),
 ("own-state-as-origin", "		if p.src.id != p.id { // not an older", None),
 ("not-fenced", "		if err := s.ensureFeature(recTxnFeature); err != nil {", "		if err := s.ensureFeature(map[bool]string{true: rootTxnFeature, false: recTxnFeature}[df246d(\"not-fenced\")]); err != nil {"),
 ("expect-unasked", "	if p.head.gen != q.Expect && (p.kind != recordKind || q.Expect != 0) {", "	if p.head.gen != q.Expect && (p.kind != recordKind || q.Expect != 0 && !df246d(\"expect-unasked\")) {"),
 ("commitment-of-from-unasked", "	if err := composeCommitment(f.Commitment, p.src.commit); err != nil {", "	if err := composeCommitment(f.Commitment, p.src.commit); err != nil && !(p.kind == recordKind && df246d(\"commitment-of-from-unasked\")) {"),
 ("row-of-another-kind", "	return rootTxnRow{map", "	if r.rec != nil && df246d(\"row-of-another-kind\") {\n		return rootTxnRow{2, volUUIDBytes(r.id), r.gen, [32]byte{1}}\n	}\n	return rootTxnRow{map"),
 ("missing-root-not-completed", "			if !ok && !gone {\n				if err := s.makeRootDir", "			if !ok && !gone && !(r.rec != nil && df246d(\"missing-root-not-completed\")) {\n				if err := s.makeRootDir"),
 ("seeker-stops-at-a-leaf", "		} else {\n			c.seek(key)\n		}\n	}\n	if c.err", "		} else if !df246d(\"seeker-stops-at-a-leaf\") {\n			c.seek(key)\n		}\n	}\n	if c.err"),
 ("range-pruned-too-far", "					if meets(n.keys[j], end) {", "					if df246d(\"range-pruned-too-far\") {\n						end = n.keys[j] + \"\\x00\"\n					}\n					if meets(n.keys[j], end) {"),
 ("phantoms-unseen", "			if w, ok := rows[1-i][k]; (!ok || ", "			if w, ok := rows[1-i][k]; (!ok && !(i == 1 && df246d(\"phantoms-unseen\")) || ok && "),
 ("deletions-unseen", "			if w, ok := rows[1-i][k]; (!ok || ", None),
 ("since-not-held", "		if err := composeCommitment(c.Commitment, c.since.root.commit); err != nil {", "		if df246d(\"since-not-held\") {\n			c.since.Close()\n		}\n		if err := composeCommitment(c.Commitment, c.since.root.commit); err != nil {"),
 ("batch-over-the-head", "		x, err := s.recPlan(next.tree, q.Batch)\n", "		if df246d(\"batch-over-the-head\") {\n			next.tree = head.tree\n		}\n		x, err := s.recPlan(next.tree, q.Batch)\n"),
 ("counts-of-deletions", "			p.Deleted++\n			r.Records--\n", "			p.Deleted++\n			if !df246d(\"counts-of-deletions\") {\n				r.Records--\n			}\n"),
 ("digest-unasked", "if want, _ := decodeHexSHA256(o.SHA256); p.old[i].sum() != want {", "if want, _ := decodeHexSHA256(o.SHA256); p.old[i].sum() != want && !df246d(\"digest-unasked\") {"),
 ("head-not-let-go", "	if p.recs != nil {\n		p.recs.Close()", "	if p.recs != nil && !df246d(\"head-not-let-go\") {\n		p.recs.Close()"),
 ("decided-before-content", "	if err := k.flush(); err != nil {\n		return err\n	}\n	next.seal()", "	if !df246d(\"decided-before-content\") {\n		if err := k.flush(); err != nil {\n			return err\n		}\n	}\n	next.seal()"),
 ("version-2-takes-records", "req.Version < req.needs())", "req.Version < min(req.needs(), map[bool]int{true: 2, false: 3}[df246d(\"version-2-takes-records\")]))"),
 ("row-of-the-owner-stays", "		s.ownGone(k.name(), vol)", "		if !(k == recordKind && df246d(\"row-of-the-owner-stays\")) {\n			s.ownGone(k.name(), vol)\n		}"),
 ("next-too-early", "	if p.q.last != nil || p.q.next != nil || p.q.lastBatch != nil {\n", "	if p.q.last != nil || (p.q.next != nil || p.q.lastBatch != nil) && !df246d(\"next-too-early\") {\n"),
 ("lock-kept", "	if p.unlock != nil {\n		p.unlock()", "	if p.unlock != nil && !df246d(\"lock-kept\") {\n		p.unlock()"),
]
os.makedirs(work, exist_ok=True)
subprocess.run("rm -rf t && mkdir t && cp %s/*.go %s/go.mod t/ && cp -r %s/testdata t/" % (src, src, src), shell=True, cwd=work, check=True)
p = work + "/t/zeros3.go"
t = open(p).read()
for name, a, b in D:
    if b is None: continue
    assert t.count(a) == 1, (name, t.count(a))
    t = t.replace(a, b)
# two that share a line with another one
a = 'if p.src.id != p.id && !df246d("origin-not-noted") {'
assert t.count(a) == 1
t = t.replace(a, 'if p.src.id != p.id && !df246d("origin-not-noted") || df246d("own-state-as-origin") {')
a = '(!ok && !(i == 1 && df246d("phantoms-unseen")) || ok && '
t = t.replace(a, '(!ok && !(i == 1 && df246d("phantoms-unseen")) && !(i == 0 && df246d("deletions-unseen")) || ok && ')
open(p, "w").write(t + '\nvar df246Defect = os.Getenv("DF246_DEFECT")\n\nfunc df246d(name string) bool { return df246Defect == name }\n')
subprocess.run(["go", "test", "-c", "-o", work + "/bin", "."], cwd=work + "/t", check=True)
def one(name):
    e = dict(os.environ, DF246_DEFECT=name)
    try:
        r = subprocess.run([work + "/bin", "-test.timeout", "50s", "-test.run", "^TestDF246([^C]|Cond|Chan)", "-test.parallel", "2"], cwd=work + "/t", env=e, capture_output=True, text=True)
        out, code = r.stdout + r.stderr, r.returncode
    except Exception as x:
        out, code = str(x), 1
    c = sorted(set(re.findall(r"^--- FAIL: (\w+)", out, re.M)))
    how = ", ".join(c) + (" (then a panic or a wait without end)" if "panic:" in out else "")
    return "%s: %s" % (name or "none", "MISSED" if code == 0 else "caught by " + how)
with ThreadPoolExecutor(3) as x:
    for l in x.map(one, [""] + (sys.argv[3:] or [d[0] for d in D])): print(l, flush=True)
