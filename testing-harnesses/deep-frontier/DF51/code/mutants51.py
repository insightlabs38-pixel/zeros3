"""DF51 mutants: each edits a copy of the package's zeros3.go and runs the DF51/DF33/DF46/DF47 tests.
usage: python3 -I mutants51.py REPO SCRATCH  (prints KILLED/SURVIVED per mutant)"""
import shutil, subprocess, sys
from pathlib import Path
repo, scratch = Path(sys.argv[1]), Path(sys.argv[2])
M = {
 "M1 memo ignores the parse generation": ("if e.litStamp[x] != e.litGen {", "if e.litStamp[x] == 0 {"),
 "M2 reuse ignores the block size": ("d.trial != nil && d.trialLog == c.blockLog {", "d.trial != nil {"),
 "M3 lazy reset one node short": ("for top := min(horizon, k+lzrcMaxMatch); ready < top; {", "for top := min(horizon, k+lzrcMaxMatch-1); ready < top; {"),
 "M4 stage 1 skips no dictionary": ("if i == 0 || alive[i] {", "if alive[i] {"),
 "M5 reuse codings of a dropped candidate": ("delete(coded, d) // its codings can no longer be reused", "_ = d"),
 "M6 staging drops the kept dictionary": ("if alive[i] && d != keep && net(i, m0) < top-margin {", "if alive[i] && net(i, m0) < top-margin {"),
}
w = scratch / "mut"
if w.exists(): shutil.rmtree(w)
shutil.copytree(repo, w, ignore=shutil.ignore_patterns(".git", "testing-harnesses"))
src = (repo / "zeros3.go").read_text()
for name, (a, b) in M.items():
    assert src.count(a) == 1, name
    (w / "zeros3.go").write_text(src.replace(a, b))
    r = subprocess.run(["go", "test", "-count=1", "-run", "TestDF51|TestDF33|TestDF46|TestDF47", "."], cwd=w, capture_output=True, text=True)
    fails = [l for l in r.stdout.splitlines() if l.startswith("--- FAIL")]
    print(("KILLED" if r.returncode else "SURVIVED"), name, "|", " ".join(f.split()[2] for f in fails[:4]))
shutil.rmtree(w)
