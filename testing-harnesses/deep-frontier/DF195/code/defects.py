#!/usr/bin/env python3
"""Plants one defect at a time in a disposable copy of the tree and runs the DF195 tests. usage: defects.py COPY [i/n]"""
import subprocess, sys, tempfile
W = sys.argv[1]
src = open(W + "/zeros3.go").read()
D = [
    ("every family held", "held := f.distinct <= float64(packHeldRoom) && f.adds < min(packHeldMin*f.size, packHeldEach*f.members)", "held := f != nil"),
    ("no room limit", "held := f.distinct <= float64(packHeldRoom) &&", "held :="),
    ("no price a member", "min(packHeldMin*f.size, packHeldEach*f.members)", "packHeldMin*f.size"),
    ("contents with records not planned", "if k < 0 || nd.sk == nil || nd.cur != nil && nd.cur.Form != authFormPin {", "if k < 0 || nd.sk == nil {"),
    ("explicit passes ask too", "if !packHeldOn || !p.lean || x == nil", "if !packHeldOn || x == nil"),
    ("without references in packs", "x == nil || !packRefOn || !relatedPacks || p.PriceCurrentStorage || p.JointPlacement", "x == nil || p.PriceCurrentStorage || p.JointPlacement"),
    ("all prints taken for shared", "t.own += float64(btoi(alone[f.h]))", "t.own += 0"),
    ("held not counted", "\t\tg.held += btoi(held)\n", ""),
    ("a wait is a failure", "if n := wait(vu[0], blockers(vu[0], deps, recs, finalDepth(vu[0]))); n > 0 {", "if n := 0 * wait(-1, blockers(vu[0], deps, recs, 0)); n > 0 {"),
    ("a wait names no record", "\t\trep.Blocked = append(rep.Blocked, b)\n\t\treturn n", "\t\treturn n"),
    ("opaque files at once", "} else if !now.Before(at) {\n\t\t\t\ttake = k + 1", "} else if true {\n\t\t\t\ttake = k + 1"),
    ("opaque files in any lot", "if at := c.mtime.Add(sketchAfter); n < relatedMin {", "if at := c.mtime.Add(sketchAfter); false {"),
    ("opaque files wake nobody", "\t\t\t\tif due.IsZero() || at.Before(due) {\n\t\t\t\t\tdue = at\n\t\t\t\t}\n\t\t\t\tbreak", "\t\t\t\tbreak"),
]
i, n = map(int, sys.argv[2].split("/")) if len(sys.argv) > 2 else (0, 1)
for name, a, b in D[i::n] if len(sys.argv) < 4 else [d for d in D if d[0] in sys.argv[3:]]:
    assert src.count(a) == 1, (name, src.count(a))
    open(W + "/zeros3.go", "w").write(src.replace(a, b))
    exe = tempfile.mktemp(dir=W)
    c = subprocess.run(["go", "test", "-vet=off", "-c", "-o", exe, "."], cwd=W, capture_output=True, text=True)
    if c.returncode:
        print(name, "| does not build:", c.stderr[:300], flush=True); continue
    r = subprocess.run([exe, "-test.run", "^TestDF195", "-test.timeout", "120s"], cwd=W, capture_output=True, text=True)
    bad = [l.split()[2] for l in r.stdout.splitlines() if l.startswith("--- FAIL")]
    print(name, "|", "caught by " + ", ".join(bad) if r.returncode else "NOT CAUGHT", flush=True)
open(W + "/zeros3.go", "w").write(src)
