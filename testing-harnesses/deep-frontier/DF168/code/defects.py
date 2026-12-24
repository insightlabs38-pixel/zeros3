#!/usr/bin/env python3
"""defects.py TREE OUT: plants one defect at a time in a copy of the engine and names the tests of DF168 that notice it."""
import subprocess, sys, shutil, os, concurrent.futures as cf
tree, out = map(os.path.abspath, sys.argv[1:3]); src = open(tree + "/zeros3.go").read()
D = [("stale reference forgotten by a trim", "o.saving, src.content", "o.saving, 0"),
 ("trimmed at half the price", "return trimDays*float64(u.Size) + trim", "return 0.4*trimDays*float64(u.Size) + 0.4*trim"),
 ("a trim ignores where a record belongs", "u.trim && to == u.tier", "u.trim"),
 ("a larger rewrite is kept", "coded >= u.Size-deadRecords(u)", "coded < 0"),
 ("a vain rewrite is tried again", "f.content, f.rent, f.gain = 0, 0, 0", "_ = f"),
 ("the older ledger is not read", "&& string(b[:4]) != packFactsOld", ""),
 ("a pack goes at once with a stale reference", "sel[i].trim = ok && more < archiveMinBenefit*", "sel[i].trim = ok && more < 1e9*"),
 ("dead records count for a group", "costs[i], dead[i], size[i], fix[i] = c.cost, int64(c.dead), c.size()", "costs[i], dead[i], size[i], fix[i] = c.cost, int64(c.dead+c.trim), c.u.Size"),
 ("every record is coded again", "sel[i].trim = ok &&", "sel[i].trim = ok && false &&"),
 ("all references go, used or not", "if ref && !used[first(i)] ||", "if ref ||")]
def run(i):
    name, a, b = D[i]; assert src.count(a) == 1, (name, src.count(a))
    d = f"{out}/d{i}"; os.makedirs(d, exist_ok=True)
    for f in os.listdir(tree):
        if f.endswith("_test.go") or f in ("go.mod", "testdata"):
            if not os.path.exists(f"{d}/{f}"): os.symlink(f"{tree}/{f}", f"{d}/{f}")
    open(d + "/zeros3.go", "w").write(src.replace(a, b))
    r = subprocess.run(["go", "test", "-vet=off", "-count=1", "-timeout", "60s", "-run", "^(TestDF168|TestDF155DeadShare$)", "."], cwd=d, capture_output=True, text=True)
    bad = [l.split()[2] for l in r.stdout.splitlines() if l.startswith("--- FAIL")]
    return f"{name}: {'caught by ' + ', '.join(bad) if bad else 'caught by the time limit' if 'timed out' in r.stdout else 'NOT CAUGHT ' + (r.stdout + r.stderr)[-300:]}"
with cf.ThreadPoolExecutor(2) as ex:
    for l in ex.map(run, range(len(D))): print(l, flush=True)
