#!/usr/bin/env python3
"""DF49 mutants: each unsafe variant of the live graph must be killed by `go test -run 'TestDF49'`.
usage: mutants.py <repo-dir> <scratch-dir>  (copies zeros3.go + tests into scratch, one mutant at a time)"""
import os, shutil, subprocess, sys
repo, scratch = sys.argv[1], sys.argv[2]
M = {
 "M1-no-subtract": ("		case cur > 0 && n == 0:\n			id := e.id", "		case false:\n			id := e.id"),
 "M2-ignore-history-log": ("objKeys, histKeys := slices.Clone(c.dirtyObj), slices.Clone(c.dirtyHist)", "objKeys, histKeys := slices.Clone(c.dirtyObj), []string(nil)"),
 "M3-overflow-trusted": ("	case c == nil || c.over:\n		return res, \"namespace log incomplete\"", "	case c == nil:\n		return res, \"namespace log incomplete\""),
 "M4-no-transient": ("	for _, r := range mk.mans {\n		sha, err := decodeHexSHA256(r.ManifestSHA256)\n		if err != nil {\n			return res, \"journal root\"", "	for _, r := range mk.mans[:0] {\n		sha, err := decodeHexSHA256(r.ManifestSHA256)\n		if err != nil {\n			return res, \"journal root\""),
 "M5-no-rotation-audit": ("		if !v.loaded || !v.ok || v.sha != a.sha || len(v.issues) > 0 {\n			g.mu.RUnlock()\n			return res, \"rotation read\"", "		if false {\n			g.mu.RUnlock()\n			return res, \"rotation read\""),
 "M6-no-loose-recheck": ("		for _, sum := range g.loose {\n			if cnt, n := g.chunks.count(sum); cnt > 0 {", "		for _, sum := range g.loose[:0] {\n			if cnt, n := g.chunks.count(sum); cnt > 0 {"),
 "M7-snapshot-drop-ignored": ("		for i := range gs.roots {\n			d.root(gs.roots[i].sha, gs.roots[i].id(), -1)", "		for i := range gs.roots[:0] {\n			d.root(gs.roots[i].sha, gs.roots[i].id(), -1)"),
 "M7b-unkept-snapshot-drop-trusted": ("		if !gs.kept {\n			return res, \"snapshot dropped\"", "		if false {\n			return res, \"snapshot dropped\""),
 "M8-old-from-new-capture": ("		o, err := g.cap.object(ck)", "		o, err := c.object(ck)"),
 "M9-seq-gap-trusted": ("	case c.seq != g.seq+1:", "	case false:"),
 "M10-usage-ignores-new-levels": ("		for i := range ix.recs {\n			redo[ix.recs[i].sum] = struct{}{}", "		for i := range ix.recs[:0] {\n			redo[ix.recs[i].sum] = struct{}{}"),
 "M11-usage-ignores-flips": ("	for sum := range g.flipC {\n		redo[sum] = struct{}{}", "	for sum := range g.flipC {\n		_ = sum"),
 "M12-usage-old-liveness-now": ("		oc := g.chunks.has(sum) != g.flipC[sum]", "		oc := g.chunks.has(sum)"),
 "M13-explicit-audit-skipped": ("	g.mu.RLock()\n	defer g.mu.RUnlock()\n	inG := 0", "	if true {\n		return \"\"\n	}\n	g.mu.RLock()\n	defer g.mu.RUnlock()\n	inG := 0"),
 "M14-audit-ignores-extra": ("	if inG != g.chunks.live {", "	if false {"),
}
src = open(os.path.join(repo, "zeros3.go")).read()
os.makedirs(scratch, exist_ok=True)
for f in os.listdir(repo):
    if f.endswith(".go") or f == "go.mod":
        shutil.copy(os.path.join(repo, f), scratch)
for d in ("testdata",):
    if os.path.isdir(os.path.join(repo, d)) and not os.path.exists(os.path.join(scratch, d)):
        os.symlink(os.path.join(repo, d), os.path.join(scratch, d))
ok = True
for name, (old, new) in M.items():
    assert src.count(old) == 1, (name, src.count(old))
    open(os.path.join(scratch, "zeros3.go"), "w").write(src.replace(old, new))
    r = subprocess.run(["go", "test", "-count=1", "-run", "TestDF49", "."], cwd=scratch, capture_output=True, text=True)
    killed = r.returncode != 0
    first = next((l.strip() for l in r.stdout.splitlines() if "zeros3_df49_test.go" in l), "")
    print(f"{name}\t{'KILLED' if killed else 'SURVIVED'}\t{first[:160]}")
    ok &= killed
open(os.path.join(scratch, "zeros3.go"), "w").write(src)
r = subprocess.run(["go", "test", "-count=1", "-run", "TestDF49", "."], cwd=scratch, capture_output=True, text=True)
print(f"unmutated\t{'PASS' if r.returncode == 0 else 'FAIL'}")
sys.exit(0 if ok and r.returncode == 0 else 1)
