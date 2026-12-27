# DF229 planted defects: each replaces one exact text in zeros3.go of a work tree, builds the test binary, runs the DF229 tests.
# usage: python3 -I defects.py WORKTREE [FIRST [END]]   (defects FIRST to END-1, counting from 0; one line per defect: caught by which tests)
import subprocess, sys, os
W = sys.argv[1]
D = [
 ("custody: deletion ignores holds", "	if err := s.poolKeeps(vol, gens); err != nil {\n		return err\n	}\n", ""),
 ("custody: snapshots not kept", "	who, err := s.poolKept(\"snapshot:\" + id)\n", "	who, err := []string(nil), error(nil)\n"),
 ("custody: a forgotten root stays held", "					if r.Drop || r.copyAt(m.Name) == nil {", "					if r.copyAt(m.Name) == nil {"),
 ("custody: a drop counts other pools' holds as its own", "		if slices.ContainsFunc(who, func(w string) bool { return !strings.HasSuffix(w, \"(\"+pool+\")\") }) {", "		if len(who) < 0 {"),
 ("grant: any store takes it", "	if g.Source != srv.store.formatSnapshot().StoreID || g.Exp < now", "	if g.Exp < now"),
 ("grant: no expiry", "|| g.Exp < now || g.Exp > now+int64(poolGrantMax/time.Second)", "|| g.Exp < now-(1<<40)"),
 ("grant: chunks outside the closure", "		if !set[sum] {\n			return fmt.Errorf(\"a pool grant does not allow this: chunk", "		if !set[sum] && len(set) < 0 {\n			return fmt.Errorf(\"a pool grant does not allow this: chunk"),
 ("grant: every other request admitted", "	return deny(r.Method + \" \" + rawPath)\n}", "	return nil\n}"),
 ("grant: signed with the store's own secret", "		secret = g.secret\n", "		secret, _ = srv.creds.SecretAccessKey, g\n"),
 ("grant: presigned URLs take grants", "		if err != nil || scopeErrCode != \"AuthorizationHeaderMalformed\" {", "		if err != nil {"),
 ("receipt: custody not asked", "				case !x.Kept:\n					return \"the member does not keep every part for this pool\"\n", ""),
 ("receipt: proofs never too old", "				case rule.MaxAge > 0 && now.Sub(x.Verified) > rule.MaxAge:", "				case false:"),
 ("receipt: one device counts twice", "		case x.Device != \"\" && devices[x.Device] && !rule.SameDevice:", "		case false:"),
 ("fetch: commitment not compared", "		if err == nil && t.Commitment != x.Commitment {\n			err = poolErr(\"the holder sent", "		if false {\n			err = poolErr(\"the holder sent"),
 ("fetch: never used", "	if a == nil || b == nil || !a.Fetch || !b.Fetch || a.StoreID == b.StoreID {", "	if true {"),
]
src = os.path.join(W, "zeros3.go")
orig = open(src).read()
for name, a, b in D[int(sys.argv[2]) if len(sys.argv) > 2 else 0:int(sys.argv[3]) if len(sys.argv) > 3 else None]:
    if orig.count(a) != 1:
        print(f"{name}: text found {orig.count(a)} times, not run"); continue
    open(src, "w").write(orig.replace(a, b))
    try:
        r = subprocess.run(["go", "test", "-c", "-o", "/tmp/df229d.test", "."], cwd=W, capture_output=True, text=True, errors="replace")
        if r.returncode:
            print(f"{name}: does not build: {r.stderr.strip()[:200]}"); continue
        r = subprocess.run(["/tmp/df229d.test", "-test.run", "^TestDF229", "-test.count", "1"], cwd=W, capture_output=True, text=True, errors="replace")
        failed = sorted({l.split()[2] for l in r.stdout.splitlines() if l.startswith("--- FAIL")})
        print(f"{name}: {'caught by ' + ', '.join(failed) if failed else 'NOT CAUGHT'}", flush=True)
    finally:
        open(src, "w").write(orig)
