#!/usr/bin/env python3
"""Planted defects: each is applied alone to a copy of the candidate, and the DF241 tests must fail.
usage: mutate.py COPY_DIR   (a copy of the checkout without .git); prints one line per defect"""
import subprocess
import sys
import time

DIR = sys.argv[1]
SRC = DIR + "/zeros3.go"
DEFECTS = [
    ("plans do not name captures", 'add(g, "capture "+of(holder))', '_, _ = g, of(holder)'),
    ("transitions ignore object sizes", "l.shiftAt(scope == scopeHistory, key, a.size, at, rs.cut)", "l.shiftAt(scope == scopeHistory, key, 0, at, rs.cut)"),
    ("runs ignore a changed commitment", "if w.commit != x.Commitment {", "if false && w.commit != x.Commitment {"),
    ("runs remove what the plan did not name", "if !w.named {\n\t\t\t\t\tcontinue // not in the plan", "if false && !w.named {\n\t\t\t\t\tcontinue // not in the plan"),
    ("retained versions turn by their creation", "at, ok = time.UnixMilli(a.archived).UTC(), a.archived > 0", "_ = a.archived"),
    ("newer kept is off by one", "case nth <= r.Newer:", "case nth < r.Newer:"),
    ("a run's retention snapshot is not checked against publications", "at := sn.at\n\t\terr := s.removeRootsIf(k, id, []uint64{gens[i]}, false, func() error {\n\t\t\tif s.vols.published != at {",
     "at := sn.at\n\t\terr := s.removeRootsIf(k, id, []uint64{gens[i]}, false, func() error {\n\t\t\tif false && s.vols.published != at {"),
]
orig = open(SRC).read()
try:
    for name, old, new in DEFECTS:
        assert orig.count(old) == 1, name
        open(SRC, "w").write(orig.replace(old, new))
        t0 = time.monotonic()
        p = subprocess.run(["go", "test", "-count=1", "-run", "TestDF241|TestDF238|TestDF179", "."], cwd=DIR, capture_output=True, text=True)
        fails = sorted({l.split()[2] for l in p.stdout.splitlines() if l.startswith("--- FAIL")})
        print(f"{name}: {'caught by ' + ', '.join(fails) if p.returncode else 'NOT CAUGHT'} ({time.monotonic() - t0:.0f} s)", flush=True)
finally:
    open(SRC, "w").write(orig)
