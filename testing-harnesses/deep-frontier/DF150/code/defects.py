#!/usr/bin/env python3
"""Plant one defect at a time in a copy of the engine and require the named tests to fail.
usage: defects.py ROOT WORK [N...]   WORK/stub holds the few root helpers the first test file uses (code/labhelp_test.go.txt
and b4Opts, b4OpenMaint, OpenStoreT), so that most cases compile without the whole package."""
import os, re, shutil, subprocess, sys
root, work = sys.argv[1], sys.argv[2]
D = [ # name, old, new, tests (of zeros3_df150_test.go)
 ("an empty edit drops the tree", "	if len(rows) == 0 {\n		return root, nil\n	}\n	ch := make([]ftEnt", "	ch := make([]ftEnt", "TreeCanonical"),
 ("a clone misses the staged end", "			if err := t.flush(true); err", "			if err := t.flush(false); err", "ChunksAreObjectChunks|Differential"),
 ("an unlinked file's chunks are not live", "	lost, err := t.uncommitted(nil)\n", "	lost, err := []chunkSum(nil), error(nil)\n", "UnlinkedOpenFile"),
 ("a flush registers nothing", "	t.capRefs, t.capSums = refs, sums\n", "	_, _ = refs, sums\n", "GraphFollowsTrees"), # needs the whole package
 ("a run does not delete", "		if val != nil {\n			it.key, it.val = best, val", "		if val != nil || len(it.at) > 0 {\n			it.key, it.val = best, val", "Differential"),
 ("mending forgets a piece", "		for j := range ext {\n			b := make([]byte, ext[j].n)", "		for j := range ext[:max(0, len(ext)-1)] {\n			b := make([]byte, ext[j].n)", "MendExact"),
 ("the right part of a cut keeps its place in the chunk", "r.off, r.n = e.off+end-e.start(), e.end-end", "r.off, r.n = e.off, e.end-end", "Differential"),
 ("replaced bytes are not counted", "	if n > ftOverlayBytes || t.dead > ftDeadBytes ||", "	if n > ftOverlayBytes ||", "UnlinkedOpenFile"),
 ("a rename keeps the old parent", "			in.parent = dir1\n", "", "Differential"),
 ("a failed change can be committed", "			t.broken = err // it may have stopped halfway", "			_ = err // it may have stopped halfway", "FailedChange"),
 ("inode numbers are used again", "	t.nextIno++\n	switch in.typ", "	t.nextIno = ino + uint64(len(name)&1)\n	switch in.typ", "Differential"),
 ("an edit ends a node where the old one ended", "			if last {\n				if err := b.flush()", "			if last || len(n.keys) > 0 {\n				if err := b.flush()", "TreeCanonical"),
]
pick = [int(x) for x in sys.argv[3:]] or range(len(D))
src = open(root + "/zeros3.go").read()
for i in pick:
    name, a, b, tests = D[i]
    assert src.count(a) == 1, (name, src.count(a))
    d = f"{work}/m{i}"; shutil.rmtree(d, ignore_errors=True); os.makedirs(d)
    open(d + "/zeros3.go", "w").write(src.replace(a, b))
    for f in ["go.mod", "zeros3_df150_test.go"]: shutil.copy(f"{root}/{f}", d)
    for f in os.listdir(work + "/stub"): shutil.copy(f"{work}/stub/{f}", d)
    extra = open(root + "/zeros3_df150_store_test.go").read()
    if "Graph" in tests:
        for f in os.listdir(root):
            if f.endswith("_test.go"): shutil.copy(f"{root}/{f}", d)
        for f in os.listdir(work + "/stub"): os.remove(f"{d}/{f}")
    if "FailedChange" in tests:
        k = extra.index("func TestDF150FailedChangeIsNeverCommitted"); e = extra.index("\n}\n", k) + 3
        open(d + "/failed_test.go", "w").write('package main\n\nimport (\n\t"os"\n\t"testing"\n)\n\n' + extra[k:e])
    p = subprocess.run(["go", "test", "-vet=off", "-count=1", "-timeout", "90s", "-run", f"TestDF150({tests})", "."], cwd=d, capture_output=True, text=True, errors="replace")
    why = [l for l in p.stdout.split("\n") if re.search(r"_test.go:\d+:|panic:|build failed", l)][:1] or [p.stderr[:200]]
    print(f"{'caught' if p.returncode and 'build failed' not in p.stdout else 'NOT CAUGHT' if not p.returncode else 'BUILD'}: {name}: {' '.join(why)[:160].strip()}", flush=True)
    shutil.rmtree(d)
