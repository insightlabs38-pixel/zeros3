#!/usr/bin/env python3
"""Plants one defect at a time in a disposable copy of the tree and runs the DF187 tests. usage: defects.py COPY [NAME...]"""
import re, subprocess, sys, tempfile
W = sys.argv[1]
src = open(W + "/zeros3.go").read()
D = [
    ("neighbour prefix taken", '\tif list != "" {\n\t\tlist += "/"\n\t}\n\tlo := nsKey(bucket, list)\n\ts.mu.Lock()\n\tif b :=', '\tlo := nsKey(bucket, list)\n\ts.mu.Lock()\n\tif b :='),
    ("fresh version IDs", "\t\t\t\tif r.row != nil {\n\t\t\t\t\tprev = r.row\n\t\t\t\t}\n", ""),
    ("maintenance not held", "if s.scopeHolds.Load() > 0 {", "if false {"),
    ("retired chunks by the live index", "if s.bundles == nil && s.authMay() && codec != archDiscard {", "if false {"),
    ("other rows not compared", "if a.rows[n-1-i] != b.rows[at-i] {", "if false {"),
    ("object not compared", "if next == nil || *next != *a.cur {", "if next == nil {"),
    ("stray key accepted", 'return p, x.conflict(a.key, "the archive does not have this key")', "continue"),
    ("deleted taken for overwritten", "if k.rows[i].Reason == historyReasonOverwritten && next != nil {", "if next != nil {"),
    ("state not compared", "if x.state = x.digest(); x.state != r.State {", "if x.state = x.digest(); false {"),
    ("group larger than a unit", "if s.txnOn() && txnUnitFits(recs) {", "if s.txnOn() {"),
    ("wider snapshots not named", "x.leftOut.WiderSnapshots = append(x.leftOut.WiderSnapshots, r.ID)", "_ = r"),
    ("older history imported too", 'r.Kind == "history" && b != nil && last[scopeName(b.root.Bucket, b.root.Prefix)] != b', 'r.Kind == "history" && b == nil'),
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
    failed = []
    for env in ({}, {"ZEROS3_G1_RETIRE_ALL": "1"}):
        r = subprocess.run([exe, "-test.run", "^TestDF187", "-test.timeout", "60s"], cwd=W, capture_output=True, text=True, env=dict(__import__("os").environ, **env))
        failed += re.findall(r"^--- FAIL: (\S+)", r.stdout, re.M) or ["exit %d" % r.returncode] * (r.returncode != 0)
    print(name, "| caught by " + ", ".join(sorted(set(failed))) if failed else "| MISSED", flush=True)
    subprocess.run(["rm", "-f", exe])
open(W + "/zeros3.go", "w").write(src)
