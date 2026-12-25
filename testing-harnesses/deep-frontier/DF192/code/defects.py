#!/usr/bin/env python3
"""Planted defects against the DF192 tests (normal mode). usage: defects.py SCRATCH (from the repository root); each build in a copy"""
import os, shutil, subprocess, sys, glob
from concurrent.futures import ThreadPoolExecutor
S = sys.argv[1]; src = open("zeros3.go").read()
D = {
 "base of another family priced as an intermediate": ("			g.nodes[i].live = true\n", "			_ = i\n"),
 "nominated though a relative is modeled": (" && c.cov > best[a]+best[a]/4", ""),
 "siblings and own family not looked at": ("			if !out {\n				best[a] = max(best[a], cov)\n				return\n", "			if !out {\n				return\n"),
 "arrivals sketched but never written": ("	if frame := kinFrame(nil, add); ok &&", "	if frame := kinFrame(nil, nil); ok &&"),
 "newest version of a nominated key unknown": ("(len(versions[k]) > 1 || !histories[k].IsZero())", "len(versions[k]) > 1"),
 "coverage at the finer level": ("<<min(max(k.lvl, j.at[a].lvl), 48)", "<<min(k.lvl, j.at[a].lvl, 48)"),
 "no checksum": ("		if crc32.Checksum(p, castagnoliTable) != binary.LittleEndian.Uint32(b[4:]) {\n			return false\n		}\n		for b = b[8+len(p):]", "		for b = b[8+len(p):]"),
 "sketches of gone contents kept by a whole slice": ("whole && !live {", "whole && !live && false {"),
 "no bound": ("&& int64(len(old)+len(frame)) <= kinBytes", ""),
 "damaged file appended to": ("	if frame := kinFrame(nil, add); ok && !whole", "	if frame := kinFrame(nil, add); len(old) > 4 && !whole"),
}
def run(x):
    i, (name, (a, b)) = x; assert src.count(a) == 1, name
    d = f"{S}/def{i}"; shutil.rmtree(d, True); os.makedirs(d)
    for f in glob.glob("*.go") + ["go.mod"]: shutil.copy(f, d)
    os.symlink(os.path.abspath("testdata"), d + "/testdata"); open(d + "/zeros3.go", "w").write(src.replace(a, b))
    r = subprocess.run(["go", "test", "-vet=off", "-run", "DF192", "."], cwd=d, capture_output=True, text=True).stdout
    shutil.rmtree(d)
    fails = [l.split()[2] for l in r.split("\n") if l.startswith("--- FAIL")]
    return f"{'caught' if fails else 'NOT CAUGHT' if 'ok' in r else 'BUILD'}\t{name}\t{' '.join(fails)}"
with ThreadPoolExecutor(2) as ex:
    for r in ex.map(run, [x for x in enumerate(D.items()) if len(sys.argv) < 3 or str(x[0]) in sys.argv[2:]]): print(r, flush=True)
