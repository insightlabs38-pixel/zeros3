#!/usr/bin/env python3
# Planted defects for DF242's changes: each is applied to a copy of zeros3.go in a disposable worktree, the named DF242 tests run, and
# a defect counts as caught if they fail (one that does not build is reported as such). Usage: defects.py WORKTREE [NAME...]
import subprocess, sys, time
wt = sys.argv[1]
src = open(wt + '/zeros3.go').read()
T = 'TestDF242(Columns|Positions|Rules|Deletes|Selection|Catalog|Signing)'
D = [
 ("equality deletes of the same sequence number", "\t\t\tif g.seq > d.seq {\n\t\t\t\tout = append(out, g)", "\t\t\tif g.seq >= d.seq {\n\t\t\t\tout = append(out, g)"),
 ("position deletes of an older sequence number", "if g.seq < d.seq || g.ref != \"\" && g.ref != d.path {", "if g.ref != \"\" && g.ref != d.path {"),
 ("referenced data file ignored", "if g.seq < d.seq || g.ref != \"\" && g.ref != d.path {", "if g.seq < d.seq {"),
 ("path bounds ignored", "if lo := iceBoundOf(g.lower, tableDelPath); lo != nil && d.path < string(lo) {", "if lo := iceBoundOf(g.lower, tableDelPath); false && lo != nil && d.path < string(lo) {"),
 ("deletes of a removed file accepted", "\t\t\t\tcase gone[p]:\n", "\t\t\t\tcase false && gone[p]:\n"),
 ("deletes of an unknown file accepted", "\t\t\t\tcase !ok:\n\t\t\t\t\treturn nil, where(tableConflict(\"it deletes rows of %s, which is no data file", "\t\t\t\tcase false && !ok:\n\t\t\t\t\treturn nil, where(tableConflict(\"it deletes rows of %s, which is no data file"),
 ("position file over partitions", "if at.spec != k.spec || icePartCompare(types, at.part, k.part) != 0 {", "if false && (at.spec != k.spec || icePartCompare(types, at.part, k.part) != 0) {"),
 ("writer's partition believed", "if len(d.paths) > 0 && (a.spec != at.spec || icePartCompare(types, a.part, at.part) != 0) {", "if false && len(d.paths) > 0 && (a.spec != at.spec || icePartCompare(types, a.part, at.part) != 0) {"),
 ("dangling position deletes kept", "\tif e.x.ice == nil && len(removed) > 0 { // deletes of files that went", "\tif false && e.x.ice == nil && len(removed) > 0 { // deletes of files that went"),
 ("forks leave positions under old names", "\t\t\t\t\tif err := e.reposition(from, was, rel, f, moved); err != nil {", "\t\t\t\t\tif err := error(nil); err != nil {"),
 ("staged names kept in catalog commits", "\t\t\tif !slices.ContainsFunc(d.paths, func(p string) bool { return adopted[p] != \"\" }) {", "\t\t\tif true {"),
 ("partial row groups kept whole", "\t\tcase n > 0:\n\t\t\tif m.swap == nil {", "\t\tcase n > 0 && false:\n\t\t\tif m.swap == nil {"),
 ("rewritten group keeps its row count", "\t\t\tg.set(3, tcI64, sw.rows)", "\t\t\t_ = sw.rows"),
 ("positions unsorted", "\tslices.SortFunc(l, func(a, b tablePosition) int {\n\t\treturn cmp.Or(strings.Compare(a.path, b.path), cmp.Compare(a.pos, b.pos))\n\t})\n\tl = slices.CompactFunc", "\tl = slices.CompactFunc"),
 ("deletion vectors accepted", "\t\tcase puffin || strings.EqualFold(f.format, \"puffin\"):\n\t\t\treturn tableErr(", "\t\tcase false && (puffin || strings.EqualFold(f.format, \"puffin\")):\n\t\t\treturn tableErr("),
 ("base64 digest refused", "if len(rawPayloadHeader) == 44 && strings.HasPrefix(rawPath, zeros3IcebergPrefix) {", "if false && len(rawPayloadHeader) == 44 && strings.HasPrefix(rawPath, zeros3IcebergPrefix) {"),
 ("path signed once only", "if twice == nil || srv.sigv4VerifyCore(", "if true || srv.sigv4VerifyCore("),
# Not planted: "base64 digest not compared" (the first pass missed it): every payload is verified against its declared digest later
# (payloadCheck.verify), so taking the base64 digest without comparing it is still refused there; it is an equivalent mutant.
]
if len(sys.argv) > 2:
    D = [d for d in D if d[0] in sys.argv[2:]]
t0 = time.time()
try:
    for name, old, new in D:
        if src.count(old) != 1:
            print(f"{name}: NOT APPLIED ({src.count(old)} matches)", flush=True); continue
        open(wt + '/zeros3.go', 'w').write(src.replace(old, new))
        if subprocess.run(['go', 'vet', '.'], cwd=wt, capture_output=True).returncode != 0:
            print(f"{name}: NOT BUILT", flush=True); continue
        r = subprocess.run(['go', 'test', '-count=1', '-run', '^' + T + '$', '.'], cwd=wt, capture_output=True, text=True)
        fail = [l.split()[2] for l in r.stdout.splitlines() if l.startswith('--- FAIL')]
        print(f"{name}: {'caught by ' + ','.join(fail) if r.returncode else 'MISSED'}", flush=True)
finally:
    open(wt + '/zeros3.go', 'w').write(src)
print(f"# {len(D)} defects, {time.time()-t0:.0f}s wall")
