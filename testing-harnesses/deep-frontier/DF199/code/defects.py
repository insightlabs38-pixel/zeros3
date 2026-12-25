#!/usr/bin/env python3
"""defects.py WORKTREE [NAME...]  plants one defect at a time in a copy of the tree and runs TestDF199* on it. Prints caught or MISSED."""
import subprocess, sys
wt, only = sys.argv[1], sys.argv[2:]
src = open(wt + "/zeros3.go").read()
L = [
    ("a woven or partial extent keeps its old end", "		e.off, e.n = e.off+lo-e.start(), hi-lo\n		e.end = hi\n		e.trim()", "		e.off, e.n = e.off, hi-lo\n		e.end = hi\n		e.trim()"),
    ("chunks are not looked up", "	e.chunks(func(sum [32]byte, n int64) { ok = s.knownPresent(sum, int(n)) && ok })\n	if !ok {", "	if !ok {"),
    ("small pieces are named too", "(e.n >= cdcMinChunkSize || whole && e.end == size)", "(e.n >= 1 || whole)"),
    ("nothing is named", "(e.n >= cdcMinChunkSize || whole && e.end == size)", "(e.n < 0 && whole)"),
    ("a volume's last block reaches past its chunk", "min(int64(x.n)<<log, e.clen-e.off)", "int64(x.n)<<log"),
    ("blocks across two chunks map the first", "		b0, b1 := geo.blocks(lo), uint64(hi)>>geo.blockLog\n		if hi == w.Size() {", "		b0, b1 := geo.blocks(lo), geo.blocks(hi)\n		if hi == w.Size() {"),
    ("the offset in the chunk is that of the extent", "off: uint32(e.off + from - lo)", "off: uint32(e.off)"),
    ("holes of the source leave what was there", "	if err := w.Discard(at, n); err != nil {\n		return err\n	}\n	var read", "	var read"),
    ("woven extents are not declared", "			t.woven = t.woven || ext[i].flags == ftWoven\n			t.rows(f)", "			t.rows(f)"),
    ("sources are the working state, not the head", "x.in[src], x.res[src] = in, res", "x.res[src] = res"),
    ("the SHA-256 is not compared", "if got := x.Sum(nil); [32]byte(got) != sum {", "if got := x.Sum(nil); len(got) == 0 {"),
    ("an owner reads others' sources", "	if q.Into != nil {\n		return s.ownInto(o, q.Into)\n	}\n	return nil", "	return nil"),
    ("expect is ignored", "return s.FileTreeOpen(q.Tree, q.Expect)", "return s.FileTreeOpen(q.Tree, 0)"),
    ("attributes of directories are lost", "		if i := &all[k]; i.IsDir() {", "		if i := &all[k]; i.IsDir() && k < 0 {"),
    ("links become files", "			if name, ok := first[i.Ino]; ok {", "			if name, ok := first[i.Ino]; ok && k < 0 {"),
]
for name, a, b in L:
    if only and not any(o in name for o in only):
        continue
    assert src.count(a) == 1, (name, src.count(a))
    open(wt + "/zeros3.go", "w").write(src.replace(a, b))
    p = subprocess.run(["go", "test", "-count=1", "-timeout", "120s", "-run", "^TestDF199", "."], cwd=wt, capture_output=True, text=True)
    f = [l.split()[2] for l in p.stdout.splitlines() if l.startswith("--- FAIL")]
    print("%-50s %s" % (name, "caught by " + ", ".join(f) if f else "MISSED" if p.returncode == 0 else "caught: " + (p.stdout + p.stderr).strip().splitlines()[0][:100]), flush=True)
open(wt + "/zeros3.go", "w").write(src)
