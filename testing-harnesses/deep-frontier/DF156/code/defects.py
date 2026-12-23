#!/usr/bin/env python3
"""defects.py WORKTREE: plants one defect at a time in a disposable copy of the tree and runs the test that must catch it."""
import os, re, subprocess, sys
root = sys.argv[1]
path = os.path.join(root, "zeros3.go")
orig = open(path).read()
def rep(a, b):
    assert orig.count(a) == 1, (orig.count(a), a)
    return orig.replace(a, b)
def late_roots():
    a = orig.index("	for _, dir := range []string{\"snapshots\", snapshotPagesDir} {\n		if err := c.snapshots(dir)")
    b = orig.index("	cut, err := s.protectCut()\n", a)
    c = orig.index("	defer cut.close()\n", b) + len("	defer cut.close()\n")
    return orig[:a] + orig[b:c] + orig[a:b] + orig[c:]
def early_prune():
    z = rep("	rep.Dropped, err = protMetaPrune(gen, gens, mp)\n", "")
    return z.replace("	rep.RootBytes = int64(len(data))\n", "	rep.RootBytes = int64(len(data))\n	protMetaPrune(gen, gens, mp)\n", 1)
B, P, C, I, L = "GenerationBesideWriters", "RetentionPinsSets", "CrashCuts", "IncrementalAndBounded", "LooseAndBodies"
D = [
    ("roots read after the cut", late_roots, "CutOrder", 1),
    ("pins ignored at retirement", lambda: rep("if pinsKnown && !pins[ps.id] {", "if true {"), P, 1),
    ("published from a damaged store", lambda: rep("if ok, err := complete(); err != nil || !ok {", "if ok, err := complete(); err != nil || !ok && false {"), P, 1),
    ("older generation pruned before the root is written", early_prune, C, 1),
    ("a root in some domains counts as published", lambda: rep("if base != nil && gens.copies == domains && ", "if base != nil && domains > 0 && "), C, 1),
    ("pieces of a pack that lacks a column are named again", lambda: rep("			if n, ok := c.have[rows[i].sum]; !ok || n != rows[i].pack {\n				return false\n", "			if n, ok := c.have[rows[i].sum]; !ok && n > 1<<60 {\n				return false\n"), "DomainReplaced", 1),
    ("packs without a set ignored", lambda: rep("				missing++\n				if present[id]", "				if present[id]").replace("				missing--\n", "", 1).replace("present[id], covered[id], shape[id] = true, true, g", "present[id], covered[id], shape[id] = true, true, g\n				_ = missing", 1), B, 3),
    ("a loose chunk is not checked against its name", lambda: rep("if h != nil && hex.EncodeToString(h.Sum(nil)) != name {", "if false {"), L, 1),
    ("a reused flush log is taken for the old one", lambda: rep(" || len(again) == volLogHeader &&\n			fmt.Sprintf(\"%016x\", binary.LittleEndian.Uint64(b[32:]))+volLogExt != filepath.Base(rel) {", " {"), "CutOrder", 1),
]
try:
    for name, make, test, tries in D:
        if len(sys.argv) > 2 and sys.argv[2] not in name: continue
        open(path, "w").write(make())
        b = subprocess.run(["go", "test", "-c", "-o", "defect.bin", "."], cwd=root, capture_output=True, text=True)
        if b.returncode:
            print(f"{name}: does not build: {b.stderr[:300]}", flush=True); continue
        n = 0
        for i in range(tries):
            r = subprocess.run(["./defect.bin", "-test.run", f"^TestDF156{test}$", "-test.timeout", "60s"], cwd=root, capture_output=True, text=True)
            n = i + 1
            if r.returncode: break
        why = re.search(r"zeros3_df156_test.go:\d+: (.*)", r.stdout)
        print(f"{'CAUGHT' if r.returncode else 'SURVIVED'} by {test} (run {n}): {name}" + (f"  [{why[1][:110]}]" if r.returncode and why else ""), flush=True)
finally:
    open(path, "w").write(orig)
