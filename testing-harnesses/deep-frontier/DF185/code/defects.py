#!/usr/bin/env python3
"""Plants one defect at a time in a disposable worktree and runs the DF185 tests. usage: defects.py WORKTREE [NAMES]"""
import re, subprocess, sys, tempfile
from concurrent.futures import ThreadPoolExecutor
W = sys.argv[1]
src = open(W + "/zeros3.go").read()
D = [
    ("a leaf shared by catalogs of two buckets counted for one", "groups[roots[i-1].snap] != groups[cat] {", "false {"),
    ("a base's owners do not include its dependents'", "\t\t\tu.reaching.add(x.SHA, set)\n", "\t\t\t_ = x\n"),
    ("list nodes below the root without owners", "\t\t\tu.listRows.add(c.sum, need)\n", ""),
    ("every generation counts as the head", "\t\t\t\t\tclass = usageRetained\n", ""),
    ("marks put aside are lost at the bound", "len(c.more) >= ownerMarksMax {\n\t\t\t\tc.settle(o)", "len(c.more) >= ownerMarksMax {\n\t\t\t\tc.more = c.more[:0]"),
    ("the class that comes last counts", "if e>>2 != last {", "if e>>2 != last || true {"),
    ("remainders are charged to nobody", "part[i][m] + a[m] - q*int64(n.depth)", "part[i][m]"),
    ("second copies counted as owned", "} else if _, packed := st.lookup(sum); packed {", "} else if false {"),
    ("index entries not counted", "\t\t\tn += packIndexEntrySize\n\t\t}\n\t\tif usesC", "\t\t}\n\t\tif usesC"),
    ("uncommitted blocks without an owner", "\t\t\tu.mark(tbl.find(b.sum), set)\n\t\t}\n\t\tat = sp.end", "\t\t\tu.mark(tbl.find(b.sum), set&0)\n\t\t}\n\t\tat = sp.end"),
    ("offloaded records counted as local", "if p.remote != nil {\n\t\t\ta[usageRemote] += n", "if false {\n\t\t\ta[usageRemote] += n"),
    ("raw records pay for references", "if usesContext(loc.codec) {\n\t\t\tc := usageShare", "if true {\n\t\t\tc := usageShare"),
    ("references left without an owner", "p.users > 0 {", "false {"),
    ("uploads counted as current", "bucket, bucket, key}), usagePending)", "bucket, bucket, key}), usageCurrent)"),
    ("damage not reported", "Complete: rr.OK()", "Complete: true"),
    ("the own view gives charges", "\t\tif charges {\n\t\t\trow.Excl", "\t\tif true {\n\t\t\trow.Excl"),
    ("directories not counted", "if n = st.Blocks * 512; !e.IsDir() && st.Nlink > 1 {", "if n = st.Blocks * 512; e.IsDir() {\n\t\t\t\tn = 0\n\t\t\t} else if st.Nlink > 1 {"),
    ("files counted under each of their names", "\t\t\t\tif seen[st.Ino] {", "\t\t\t\tif false {"),
]
def one(d):
    name, a, b = d
    assert src.count(a) == 1, (name, src.count(a))
    o, exe = tempfile.mktemp(suffix=".go"), tempfile.mktemp()
    open(o, "w").write(src.replace(a, b))
    ov = tempfile.mktemp(suffix=".json")
    open(ov, "w").write('{"Replace":{"%s/zeros3.go":"%s"}}' % (W, o))
    c = subprocess.run(["go", "test", "-vet=off", "-overlay", ov, "-c", "-o", exe, "."], cwd=W, capture_output=True, text=True)
    if c.returncode:
        return name + " | does not build: " + c.stderr[:300]
    r = subprocess.run([exe, "-test.run", "^TestDF185", "-test.timeout", "60s"], cwd=W, capture_output=True, text=True)
    failed = re.findall(r"^--- FAIL: (\S+)", r.stdout, re.M)
    subprocess.run(["rm", "-f", exe, o, ov])
    return name + (" | caught by " + ", ".join(failed) if failed else " | caught (exit %d)" % r.returncode if r.returncode else " | MISSED")
with ThreadPoolExecutor(1) as p:
    for line in p.map(one, [d for d in D if len(sys.argv) < 3 or re.search(sys.argv[2], d[0])]):
        print(line, flush=True)
