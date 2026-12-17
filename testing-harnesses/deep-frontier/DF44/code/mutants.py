#!/usr/bin/env python3
"""DF44 mutants: each replaces one exact source fragment of zeros3.go in a scratch copy of the repo and runs
the DF44 tests there; a mutant is killed when they fail. usage: mutants.py REPO SCRATCH"""
import shutil, subprocess, sys
from pathlib import Path
REPO, SCR = Path(sys.argv[1]), Path(sys.argv[2])
M = [
 ("record-chain distance limit removed", "\t\tif p-q > pdMaxDist {\n\t\t\tbreak\n\t\t}\n\t\tif buf[q+best] == tgt[best] {", "\t\tif buf[q+best] == tgt[best] {"),
 ("context-chain distance limit removed", "\t\t\tif p-q > pdMaxDist {\n\t\t\t\tbreak\n\t\t\t}\n\t\t\tif q+best", "\t\t\tif q+best"),
 ("fixed code built over 286 symbols", "pdCanon(pdFixedLL[:], fc[:])", "pdCanon(pdFixedLL[:286], fc[:286])"),
 ("Kraft completion skipped", "\t\tfor k < total {", "\t\tfor k < total && false {"),
 ("output limit off by one", "\tif len(out)-len(dst) > limit {", "\tif len(out)-len(dst) > limit+1 {"),
 ("context prepared per call", "\td.pdOnce.Do(func() { d.pd = newPDContext(d.data) })\n\treturn d.pd", "\treturn newPDContext(d.data)"),
 ("price ignores the 1/16 rule", "out, ok := e.Encode(e.price[:0], nil, data, n-max(1, n/16))", "out, ok := e.Encode(e.price[:0], nil, data, n)"),
 ("single distance code left incomplete", "\t\te.dl[0], e.dl[1] = 1, 1\n", "\t\te.dl[0] = 1\n"),
]
src = (REPO / "zeros3.go").read_text()
killed = 0
for name, old, new in M:
    assert src.count(old) == 1, name
    w = SCR / "mut"; shutil.rmtree(w, ignore_errors=True)
    shutil.copytree(REPO, w, ignore=shutil.ignore_patterns(".git", "testing-harnesses", "testdata"))
    (w / "zeros3.go").write_text(src.replace(old, new))
    r = subprocess.run(["go", "test", "-count=1", "-run", "TestDF44", "."], cwd=w, capture_output=True, text=True)
    k = r.returncode != 0; killed += k
    print(f"{'KILLED' if k else 'SURVIVED'}\t{name}\t{(r.stdout + r.stderr).strip().splitlines()[-1][:120]}", flush=True)
shutil.rmtree(SCR / "mut", ignore_errors=True)
print(f"{killed}/{len(M)} killed")
