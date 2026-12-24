#!/usr/bin/env python3
"""Planted defects: each is one edit of zeros3.go in a disposable worktree; the DF164 tests must fail. usage: defects.py WORKTREE"""
import subprocess, sys
D = [
 ("a waited fill is given up", "			if p.waiting.Load() > 0 {\n				return\n			}\n", ""),
 ("a dropped page fails its reader", "			if err == errRemoteDropped { // the plan that was fetching it was given up: fetch it here\n				return r.readAtCtx(ctx, key, size, p, off, cached)\n			}\n", ""),
 ("nothing is ever given up", "		f.cancel(errRemoteDropped)\n", ""),
 ("small remainders are given up", "	if left >= remoteDropMin {\n", "	if left > 0 {\n"),
 ("gaps are bridged while slots are free", "	if extra <= 0 {\n		return ranges\n	}\n", "	extra = max(extra, len(ranges)-1)\n	if extra <= 0 {\n		return ranges\n	}\n"),
 ("gaps have no limit", "min(gaps[extra-1], max(4*limit/int64(max(1, slots)), remoteGapFloor))", "gaps[extra-1]"),
 ("finished fills stay in the group", "				g.forget(f)\n", "				_ = f\n"),
 ("run windows are not returned", "	authLongHeld.Add(-c.runHeld.Swap(0))\n", ""),
 ("a run window is served one byte off", "	n := copy(p, r.p[off-r.off:])\n", "	n := copy(p, r.p[min(off-r.off+1, int64(len(r.p))):])\n"),
 ("run windows have no budget", "	if n > 0 && !reserveBudget(&authLongHeld, n, authLongBudget) {\n		return false\n	}\n", "	if n > 0 {\n		authLongHeld.Add(n)\n	}\n"),
 ("plans are never made", "	plan.flush()\n	return n\n", "	return n\n"),
 ("plans ignore their window", "for ; n < len(ws) && (n == 0 || bytes < max); n++ {", "for ; n < len(ws); n++ {"),
 ("a local store plans", "	if !remotePlanned || remoteCacheBytes <= 0 || !s.hasRemoteBodies() {\n", "	if !remotePlanned || remoteCacheBytes <= 0 {\n"),
]
wt = sys.argv[1]
src = open(wt + "/zeros3.go").read()
bad = 0
for name, a, b in D:
    assert src.count(a) == 1, (name, src.count(a))
    open(wt + "/zeros3.go", "w").write(src.replace(a, b))
    r = subprocess.run(["go", "test", "-timeout", "100s", "-run", "TestDF164", "."], cwd=wt, capture_output=True, text=True, timeout=300)
    fails = sorted({l.split()[2] for l in r.stdout.splitlines() if "--- FAIL" in l})
    print(f"{'caught ' if fails else 'MISSED '} {name}: {', '.join(fails) or r.stdout[-200:] + r.stderr[-300:]}", flush=True)
    bad += not fails
open(wt + "/zeros3.go", "w").write(src)
print("missed:", bad)
