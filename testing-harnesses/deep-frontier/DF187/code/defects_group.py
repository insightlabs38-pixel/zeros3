#!/usr/bin/env python3
"""Plants one defect at a time where DF184-DF187 meet, in a disposable copy of the integrated tree. usage: defects_group.py COPY [NAME...]"""
import re, subprocess, sys, tempfile
W = sys.argv[1]
src = open(W + "/zeros3.go").read()
D = [
    ("a scope of others leaves by an owner's path", 'need("bucket", b, errNoSuchBucket)\n\t\t\t}\n\t\t}\n\t\tif b := q.Get("base")', '_ = b\n\t\t\t}\n\t\t}\n\t\tif b := q.Get("base")'),
    ("a history of others leaves by an owner's path", 'for _, x := range q["history"] {', 'for _, x := range q["histories"] {'),
    ("an owner's archive forgets versions", 'out = append(out, "history:"+rows[k].Snapshot)', '_ = 0'),
    ("history as it is now, not at the checkpoint", "x.rows = append(x.rows, k.rows[:n]...)", "x.rows = append(x.rows, k.rows...)"),
    ("archive time alone decides", "for !stands(n) {", "for n < 0 && !stands(n) {"),
    ("restore after a cut refused", "&& s.owners.by[is] != have) {", ") {"),
    ("budgets do not follow owners", "\ts.budgetsFollowOwners()\n\tif root.Gen%ownerKeep", "\tif root.Gen%ownerKeep"),
    ("an overtaken scan is not repeated", "if b.cur != t && !stopped && b.unmeasured() {", "if false {"),
    ("delete trusts an older archive", "if want.digest() != now.digest() {", "if false {"),
    ("usage without recorded owners", "opt.Owner, err = store.recordedOwner()", "_, err = store.recordedOwner()"),
]
for name, a, b in D:
    if len(sys.argv) > 2 and not any(x in name for x in sys.argv[2:]):
        continue
    assert src.count(a) == 1, (name, src.count(a))
    open(W + "/zeros3.go", "w").write(src.replace(a, b))
    exe = tempfile.mktemp()
    c = subprocess.run(["go", "test", "-vet=off", "-c", "-o", exe, "."], cwd=W, capture_output=True, text=True)
    if c.returncode:
        print(name, "| does not build:", c.stderr[:300], flush=True)
        continue
    r = subprocess.run([exe, "-test.run", "^TestDF187", "-test.timeout", "60s"], cwd=W, capture_output=True, text=True)
    failed = re.findall(r"^--- FAIL: (\S+)", r.stdout, re.M) or ["exit %d" % r.returncode] * (r.returncode != 0)
    print(name, "| caught by " + ", ".join(sorted(set(failed))) if failed else "| MISSED", flush=True)
    subprocess.run(["rm", "-f", exe])
open(W + "/zeros3.go", "w").write(src)
