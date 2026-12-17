#!/usr/bin/env python3
"""DF53 mutants: apply each to a copy of the repository (WORK) and run the DF53/DF43 tests. usage: mutants53.py REPO WORK"""
import shutil, subprocess, sys
repo, work = sys.argv[1:3]
M = {
 "M1 accept program envelope without digest": ("if err == nil && sha256.Sum256(blob) == o.sum {\n\t\t\t\trgProgHits.Add(1)", "if err == nil {\n\t\t\t\trgProgHits.Add(1)"),
 "M2 no tiling check": ("\tif pos != int64(len(target)) {\n\t\treturn nil\n\t}\n\treturn ops", "\treturn ops"),
 "M3 literal from wrong offset": ("ops[i].Base, ops[i].Lit = -1, target[pos:pos+n]", "ops[i].Base, ops[i].Lit = -1, target[min(pos+1, int64(len(target))-n):][:n]"),
 "M4 no prediction": ("_, picked := rgPickSingles(lt.cands, est, e0, true, g.rs.p.Verify, g.pol.Candidates)", "_, picked := rgPickSingles(lt.cands, est, e0, true, g.rs.p.Verify, g.pol.Candidates)\n\tpicked = nil"),
 "M5 no cleanup of untaken predictions": ("\t\t\tdelete(g.preOps, k)\n\t\t\tdelete(g.preProg, k)\n", ""),
 "M6 base bounds unchecked": ("} else if int(q.base) >= len(bases) || q.off < 0 || q.off+n > int64(len(bases[q.base])) {", "} else if false {"),
 "M7 selected programs dropped": ("\t\t\tif o != sel {\n\t\t\t\to.prog = nil", "\t\t\tif o == sel {\n\t\t\t\to.prog = nil"),
 "M8 budget ignored": ("if len(ops) == 0 || g.progBytes+n > rgProgBudget {", "if len(ops) == 0 {"),
 "M9 prediction as a short ranking": ("_, picked := rgPickSingles(lt.cands, est, e0, true, g.rs.p.Verify, g.pol.Candidates)", "_, picked := rgPickSingles(lt.cands, est, e0, false, g.rs.p.Verify, g.pol.Candidates)"),
 "M10 prediction ignores the plan-cache estimate": ("			if e, ok := lt.est.m[g.estKey([]int32{u})]; ok {\n\t\t\t\test[k] = e", "\t\t\tif e, ok := lt.est.m[g.estKey([]int32{u})]; ok && false {\n\t\t\t\test[k] = e"),
}
src = open(f"{repo}/zeros3.go").read()
for name, (old, new) in M.items():
    assert src.count(old) == 1, name
    open(f"{work}/zeros3.go", "w").write(src.replace(old, new))
    r = subprocess.run(["go", "test", "-count=1", "-run", "TestDF53|TestDF43BaseMajor|TestDF43OptimizeOutcome", "."], cwd=work, capture_output=True, text=True)
    print(f"{name}\t{'KILLED' if r.returncode else 'SURVIVED'}\t{(r.stdout+r.stderr).strip().splitlines()[-1][:100] if (r.stdout+r.stderr).strip() else ''}", flush=True)
open(f"{work}/zeros3.go", "w").write(src)
