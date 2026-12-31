# defects.py DIR: plants each defect in DIR/zeros3.go (a copy of the candidate), runs the DF240 tests, restores the file.
import subprocess, sys, pathlib
d = pathlib.Path(sys.argv[1]); src = d / "zeros3.go"; orig = src.read_text()
defects = [
 ("loans while S3 is served", "	if l.inflight.Load() > 0 || now.UnixNano()-l.last.Load() < int64(lendQuiet) {", "	if false {"),
 ("no memory bound", "	if l.mem > 0 && l.live+l.held+cost > l.mem/2 {", "	if false {"),
 ("scheduler never busy", "	l.calm = l.prev == nil || all == 0 || float64(late) < lendBusyShare*float64(all)", "	l.calm = true"),
 ("a loan for every core", "func (l *coreLender) most() int { return max(0, l.cores()-1-lendKeep) }", "func (l *coreLender) most() int { return max(0, l.cores()-lendKeep) }"),
 ("give back counts twice", "		once.Do(func() {\n			l.mu.Lock()\n			l.lent, l.held = l.lent-1, l.held-cost", "		_ = &once\n		func(f func()) { f() }(func() {\n			l.mu.Lock()\n			l.lent, l.held = l.lent-1, l.held-cost"),
 ("lent workers do not ask", "				for w > 0 && lend != nil && give == nil {", "				for false {"),
 ("idle loan kept", "					case <-t.C:\n						give()\n						continue", "					case <-t.C:\n						continue"),
 ("cgroup v2 parents not read", "				if p == \"/\" {\n					break\n				}", "				break"),
 ("v1 memory group not read", "			read(filepath.Join(sys, \"memory\", path.Clean(f[2]), \"memory.limit_in_bytes\"))\n", ""),
 ("old server limit unknown", "	if most := cmp.Or(d.PatchMax, 1<<30); patch.Size() > most {", "	if most := cmp.Or(d.PatchMax, 1<<62); patch.Size() > most {"),
 ("request digest of the JSON only", "	if _, err := io.Copy(sum, io.NewSectionReader(patch, 0, patch.Size())); err != nil {", "	if _, err := io.Copy(io.Discard, io.NewSectionReader(patch, 0, patch.Size())); err != nil {"),
 ("lent workers share the first one's buffers", "						r.v, r.err = work(w, r.i)", "						r.v, r.err = work(0, r.i)"),
]
only = sys.argv[2:]
for name, a, b in defects:
    if only and name not in only:
        continue
    if orig.count(a) != 1:
        print(f"SKIPPED {name}: pattern found {orig.count(a)} times"); continue
    src.write_text(orig.replace(a, b))
    p = subprocess.run(["go", "test", "-count=1", "-run", "TestDF240", "."], cwd=d, capture_output=True, text=True)
    fails = [l.split()[2] for l in p.stdout.splitlines() if l.startswith("--- FAIL")]
    why = ' '.join(fails) or (p.stdout + p.stderr).strip().splitlines()[-1][:160]
    print(("caught" if p.returncode else "MISSED") + f": {name}: {why}", flush=True)
src.write_text(orig)
