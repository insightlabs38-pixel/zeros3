#!/usr/bin/env python3
"""Plant one defect of section 4b7 (or its hooks) at a time in a copy of the repository's root and run TestDF193*. usage: defects.py REPO SCRATCH [N]"""
import subprocess, sys, shutil, os
from pathlib import Path
from concurrent.futures import ThreadPoolExecutor
repo, tmp = Path(sys.argv[1]), Path(sys.argv[2]); only = sys.argv[3:]
src = (repo/"zeros3.go").read_text()
D = [ # name, old, new
 ("wrong length of an opcode in the encoder's table only", "	set := func(m, lo, hi int, f uint8) {\n", None),
 ("decoder misses the prefix rule of 16-bit immediates", "small = small || o[n] == 0x66", "small = small || o[n] == 0x67"),
 ("ModRM.reg of F6/F7 ignored by the decoder", "if f&32 != 0 && r>>3&7 > 1 {", "if f&32 != 0 && r>>3&7 > 2 {"),
 ("SIB without a base", "if k&32 != 0 && o[n&15]&7 == 5 {", "if k&32 != 0 && o[n&15]&7 == 4 {"),
 ("columns need not be used up", "return d.ops == len(d.col[mcOps])-mcMargin && d.at == end && len(d.rest) == 0", "return true"),
 ("literal cursors unchecked", "	return at == end\n}\n\n// ---- AArch64", "	return true\n}\n\n// ---- AArch64"),
 ("ADRP not undone at the page", "			pc >>= 10\n			if undo {", "			if undo {"),
 ("phase of words wrong", "return byte(best+1) & 3, true,", "return byte(best) & 3, true,"),
 ("numbers taken for code", "if i != best && m*12 > n {", "if i != best && m > n {"),
 ("feature not recorded", "{code, packCodeFeature}, ", ""),
 ("feature unknown at open", "x != packTableFeature && x != packCodeFeature", "x != packTableFeature"),
 ("repair cannot code it again", "e.codec == packCodecTable, e.codec == packCodecCode\n", "e.codec == packCodecTable, false\n"),
 ("old packs not coded by -recompress", "				n = min(n, int64(len(z)))\n			}\n		}\n		coded += n", "				_ = z\n			}\n		}\n		coded += n"),
 ("priced as static", "		return d - d/4 // code records", "		return scPrice(d) // code records"),
 ("table of an incomplete code", "	t[0] = 0\n	for n := uint(1); n <= hb; n++ {", "	for n := uint(1); n <= hb; n++ {"),
 ("displacement of RIP kept relative by the decoder", "mcVFrom = [16]uint32{mcVAddr: ^uint32(0), mcVCall", "mcVFrom = [16]uint32{mcVCall"),
]
def run(i):
    name, a, b = D[i]
    if b is None: return
    n = src.count(a)
    if n == 0: return f"{i:2d} NOT APPLIED {name}"
    d = tmp/f"defect{i}"; shutil.rmtree(d, ignore_errors=True); d.mkdir(parents=True)
    for f in repo.glob("*.go"): os.symlink(f, d/f.name)
    for f in ("go.mod", "testdata"): os.symlink(repo/f, d/f)
    (d/"zeros3.go").unlink(); (d/"zeros3.go").write_text(src.replace(a, b))
    r = subprocess.run(["go", "test", "-vet=off", "-run", "^TestDF193", "."], cwd=d, capture_output=True, text=True, timeout=600)
    shutil.rmtree(d); bad = [l.split()[2] for l in r.stdout.splitlines() if l.startswith("--- FAIL")]
    return f"{i:2d} {'caught by '+' '.join(bad) if bad else ('panic' if 'panic' in r.stdout else 'MISSED' if r.returncode == 0 else 'BUILD? '+(r.stdout+r.stderr)[:300])}: {name}"
with ThreadPoolExecutor(2) as ex:
    for l in ex.map(run, [int(x) for x in only] or range(len(D))):
        if l: print(l, flush=True)
