# Plants one defect at a time in a copy of the engine and runs the DF149 tests on it. usage: defects.py REPO WORKDIR [NAME]
import os, re, shutil, subprocess, sys
from concurrent.futures import ThreadPoolExecutor
repo, work = sys.argv[1:3]
only = sys.argv[3] if len(sys.argv) > 3 else ""
D = {
 "flush does not wait for a layer that no log has": ("case d.f != nil && (d.f.lost || d.log == nil):", "case d.f != nil && d.log == nil:"),
 "the next log starts at the wrong edit": ("session: d.owner, seq: f.seq, own: slices.Clone(d.own)}", "session: d.owner, seq: d.logged, own: slices.Clone(d.own)}"),
 "a partial write trusts its early read": ("|| e.loaded && e.b == b && !d.changed(b, e.seq) {", "|| e.loaded && e.b == b {"),
 "the second log is ignored": ("if more.Records == 0 { // nothing", "if more.Records >= 0 { // nothing"),
 "later valid records are not looked for": ("ok && x.prev >= info.Sequence {", "ok && x.prev > info.Sequence+1000 {"),
 "own generations stay": ("left := d.s.volDropOwn(d.vol, own, head)", "left := own"),
 "a frozen layer hides nothing": ("return d.f.at(b)\n", "return nil, false\n"),
 "ranges are logged after a rewrite as blocks only": ("a.rows, a.newRows = volSplice(a.rows, r), volSplice(a.newRows, r)", "a.rows = volSplice(a.rows, r)"),
 "store close leaves sessions": ("	s.volHandles.closeAll() //", "	//"),
 "a bundle import passes flushed edits": ("lerr != nil || n.Records > 0 {", "lerr != nil || n.Records < 0 {"),
}
src = open(repo + "/zeros3.go").read()
def run(item):
    i, (name, (a, b)) = item
    assert src.count(a) == 1, (name, src.count(a))
    d = f"{work}/d{i}"
    shutil.rmtree(d, True); os.makedirs(d)
    for f in os.listdir(repo):
        if f.endswith("_test.go") or f in ("go.mod",):
            os.symlink(f"{repo}/{f}", f"{d}/{f}")
    os.symlink(repo + "/testdata", d + "/testdata")
    open(d + "/zeros3.go", "w").write(src.replace(a, b))
    p = subprocess.run(["go", "test", "-c", "-vet=off", "-o", "t", "."], cwd=d, capture_output=True, text=True)
    if p.returncode: return name, "does not build: " + p.stderr[:300]
    p = subprocess.run(["./t", "-test.timeout", "60s", "-test.run", "^TestDF149(SessionDifferential|ConcurrentSession|CrashCuts|LogDamage|TailRules|GenerationsAndMaintenance|FailedSession|HandleLifecycle)$"], cwd=d, capture_output=True, text=True)
    out = p.stdout + p.stderr
    shutil.rmtree(d, True)
    f = sorted(set(re.findall(r"--- FAIL: (Test\w+)", out))) or (["timeout"] if "timed out" in out else [])
    return name, ("caught by " + ", ".join(f)) if p.returncode else "SURVIVED"
with ThreadPoolExecutor(2) as ex:
    for name, res in ex.map(run, enumerate(x for x in D.items() if only in x[0])): print(f"{name}: {res}", flush=True)
