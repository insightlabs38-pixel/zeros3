"""mutate.py REPO WORKTREE NAME...: break one rule of the engine at a time in a disposable copy and run the tests that
hold it. Every line must say CAUGHT."""
import subprocess, sys, shutil, glob, os, concurrent.futures as cf
repo, work, names = sys.argv[1], sys.argv[2], sys.argv[3:]
M = {
 "graph-add":   ("	for _, n := range v.nodes {\n		if !count(n.sum, n.n) {", "	for _, n := range v.nodes[:0] {\n		if !count(n.sum, n.n) {", "GraphFollowsNodes"),
 "graph-delta": ("	nodes := func(v *reachManifest, sign int64, t tier) bool { // section 5a: they follow the manifest, not its side\n", "	nodes := func(v *reachManifest, sign int64, t tier) bool {\n		return true\n", "GraphFollowsNodes"),
 "scan":        ("				if len(v.nodes) > 0 {\n					want(st.scope, st.bucket, st.key, nil, nodeRefs(v), true)\n					if res", "				if len(v.nodes) > 0 {\n					if res", "Maintenance"),
 "import":      ("	r.data = slices.Clone(r.data)\n	if im.inlineOK {", "	return nil\n	if im.inlineOK {", "Bundles"),
 "resume":      ("	if hex.EncodeToString(sh.Sum(nil)) != sm.man.ObjectSHA256 || hex.EncodeToString(mh.Sum(nil)) != sm.man.ETag {\n		return st", "	if false {\n		return st", "ResumeIsChecked"),
 "publish":     ("	if size > segInlineManifestMax || !s.segmentsEnabled() {", "	nodes = nil\n	if size > segInlineManifestMax || !s.segmentsEnabled() {", "AppendMatchesFlat"),
 "repair":      ("	if err := s.repairLevels(cfg, scopeCtx, &stats); err != nil {", "	if err := error(nil); err != nil {", "DamageFailsClosed"),
 "offload":     ("		for _, sum := range rr.listNodes.keys {", "		for _, sum := range rr.listNodes.keys[:0] {", "RemoteAndReplication"),
 "window":      ("				if v.base < 0 {\n					v.base = at\n				}", "				if v.base < 0 {\n					v.base = from\n				}", "AppendMatchesFlat|LongReads"),
}
src = open(repo + "/zeros3.go").read()
def run(n):
    a, b, tests = M[n]
    assert src.count(a) == 1, (n, src.count(a))
    d = f"{work}/{n}"; shutil.rmtree(d, ignore_errors=True); os.makedirs(d)
    for f in ["go.mod"] + [os.path.basename(p) for p in glob.glob(repo + "/*_test.go")]: os.symlink(f"{repo}/{f}", f"{d}/{f}")
    os.symlink(repo + "/testdata", d + "/testdata")
    open(d + "/zeros3.go", "w").write(src.replace(a, b))
    r = subprocess.run(["go", "test", "-vet=off", "-run", f"^TestDF145({tests})", "."], cwd=d, capture_output=True, text=True)
    out = [l for l in r.stdout.splitlines() if "_test.go:" in l or "panic:" in l][:1] or r.stdout.splitlines()[:1] + r.stderr.splitlines()[:2]
    shutil.rmtree(d)
    return f"{n}: {'CAUGHT' if r.returncode and 'FAIL:' in r.stdout else 'NOT CAUGHT'} by {tests}: {' '.join(out).strip()[:150]}"
with cf.ThreadPoolExecutor(2) as ex:
    for l in ex.map(run, names or M): print(l, flush=True)
