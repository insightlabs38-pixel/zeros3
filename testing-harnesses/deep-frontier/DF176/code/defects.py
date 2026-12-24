#!/usr/bin/env python3
"""Plants one defect at a time in a copy of the engine and runs this assignment's tests. defects.py REPO WORK [N]"""
import os, shutil, subprocess, sys
repo, work = os.path.abspath(sys.argv[1]), os.path.abspath(sys.argv[2])
D = [
 ("a changed file keeps its identity", 'fmt.Fprintf(h, "file %d %d ", f.size, f.mod.UnixNano())', 'fmt.Fprintf(h, "file %d ", f.size)'),
 ("what others wrote is not found", "ranges = imgUnion(ranges, dirty)", "_ = dirty"),
 ("what others wrote is taken for unchanged", "&& !imgTouches(dirty, x.off+int64(k), int64(end-k)); !same", "; !same"),
 ("a snapshot's clusters are compared by L1 only", "if a[j] != b[j] {\n\t\t\t\t\tadd(i, int64(j))", "if a[j] != b[j] && j > 0 {\n\t\t\t\t\tadd(i, int64(j))"),
 ("an overlay's zeros are left out", "if e != 0 {\n\t\t\t\t\tadd(i, int64(j))", "if e != q2Zero && e != 0 {\n\t\t\t\t\tadd(i, int64(j))"),
 ("a larger state is not cleared at its end", "if old.size != st.size { //", "if false { //"),
 ("a grown state is not compared with its own size", "if old.size != st.size { //", "if old.size > st.size { //"),
 ("content of zeros is cloned as a hole", "ok && !volIsZeroAny(plain) {", "ok {"),
 ("one position too far back", "maxDist           = 1<<12 - 262", "maxDist           = 1<<12 - 261"),
 ("a block that left the window is stored", "z.block(p[blockAt:to], final, blockAt >= base)", "z.block(p[blockAt:to], final, true)"),
 ("a changed image is published", "if err := x.file.unchanged(); err != nil {", "if err := x.file.unchanged(); err != nil && false {"),
 ("locks are not asked", "err == nil && l.Type != syscall.F_UNLCK {", "err == nil && l.Type > 99 {"),
 ("size changes are not reported", "lo < end { // of two sizes", "false { // of two sizes"),
 ("runs are compared by number", "a.root.runs[same] == b.root.runs[same] {", "true {"),
 ("a clone is not registered for collections", "return w.flush() // from here on", "return nil // from here on"),
 ("edits do not wait for a clone", "for d.f != nil && d.f.src != nil && d.err == nil && !d.closed {", "for false {"),
 ("a note is inherited", "w.last, w.st, w.note = w.st, VolumeCommitStats{}, nil", "w.last, w.st = w.st, VolumeCommitStats{}"),
 ("the feature of notes is not raised", "if len(r.Note) > 0 {\n\t\tif err := s.ensureFeature", "if false {\n\t\tif err := s.ensureFeature"),
 ("a delta overlay does not hide holes", "mark(lo, hi, 1)", "mark(lo, lo, 1)"),
 ("the backing file of a delta is not compared", "} else if _, err := st.compare(base); err != nil {", "} else if _, err := st.compare(base); err != nil && false {"),
 ("a backing file is followed unasked", "if !chain {\n", "if false {\n"),
]
os.makedirs(work, exist_ok=True)
for f in os.listdir(repo):
    if f.endswith(".go") or f in ("go.mod", "testdata", "testing-harnesses"):
        p = os.path.join(work, f)
        if os.path.islink(p) or os.path.exists(p): os.remove(p)
        if f != "zeros3.go": os.symlink(os.path.join(repo, f), p)
src = open(os.path.join(repo, "zeros3.go")).read(); missed = 0
for i, (name, a, b) in enumerate(D):
    if len(sys.argv) > 3 and str(i) not in sys.argv[3:]: continue
    assert src.count(a) == 1, (name, src.count(a))
    open(os.path.join(work, "zeros3.go"), "w").write(src.replace(a, b))
    p = subprocess.run(["go", "test", "-run", "DF176", "."], cwd=work, capture_output=True, text=True)
    why = [l.strip()[:150] for l in (p.stdout + p.stderr).splitlines() if "zeros3_df176_test.go" in l or "zeros3.go:" in l or "panic" in l]
    state = "MISSED" if p.returncode == 0 else "caught" if "--- FAIL" in p.stdout or "panic" in p.stdout + p.stderr else "NOT BUILT"
    print(f"{i:2} {state}  {name}: {why[0] if why else ''}", flush=True); missed += state != "caught"
print("missed:", missed)
