# DF233 planted defects: each replaces one exact text in zeros3.go of a work tree, builds the test binary, runs the DF233 and DF157 tests.
# usage: python3 -I defects.py WORKTREE [FIRST [END]]   (one line per defect: caught by which tests)
import subprocess, sys, os
W = sys.argv[1]
D = [
 ("in place: written without the whole proof", "		if err == nil && !proof.ok() {\n			err = errProtDamaged\n		}\n	}\n	if err != nil {\n		if errors.Is(err, errProtNotInPlace) {",
  "		if false {\n			err = errProtDamaged\n		}\n	}\n	if err != nil {\n		if errors.Is(err, errProtNotInPlace) {"),
 ("in place: sound slices written too", "			if err == nil && sha256.Sum256(b) == v.r.sums[j][at[1]] {", "			if false && err == nil && sha256.Sum256(b) == v.r.sums[j][at[1]] {"),
 ("in place: written slices not read back", "		if _, err := f.ReadAt(b[:hi-lo], int64(at[0])*r.g.colLen()+lo); err != nil || sha256.Sum256(b[:hi-lo]) != r.sums[at[0]][at[1]] {", "		if _, err := f.ReadAt(b[:hi-lo], int64(at[0])*r.g.colLen()+lo); false && (err != nil || sha256.Sum256(b[:hi-lo]) != r.sums[at[0]][at[1]]) {"),
 ("in place: no hold and no inode check", "	unlock, err := lock()\n	if err != nil {\n		return 0, 0, err\n	}\n	defer unlock()\n	if now, err := os.Stat(path); err != nil || !os.SameFile(now, fi) {",
  "	if now, err := os.Stat(path); false && (err != nil || !os.SameFile(now, fi)) {"),
 ("in place: a sound pack reported repaired", "			written, sound = rep.InPlaceBytes, n == 0 && rep.Staged == 0", "			written, sound = rep.InPlaceBytes, n < 0"),
 ("remote: stubs not captured", "		if c.remote && isPackFileName(e.Name()) && e.Type().IsRegular() && isRemoteStub(filepath.Join(c.root, r)) {", "		if false && c.remote && isPackFileName(e.Name()) {"),
 ("remote: sidecars left out", "				return \"\", true // what names an offloaded body (DF233)", "				return \"derived\", true // what names an offloaded body (DF233)"),
 ("remote: a stub judged without its read index", "		if sum := sha256.Sum256(ri); hex.EncodeToString(sum[:]) != side.ReadIndexSHA256 {", "		if sum := sha256.Sum256(ri); false && hex.EncodeToString(sum[:]) != side.ReadIndexSHA256 {"),
 ("remote: a stub of another pack accepted", "		if err == nil && hex.EncodeToString(sum[:]) != id {\n			err = errors.New(\"its index names another pack\")", "		if err == nil && false && sum != sum {\n			err = errors.New(\"its index names another pack\")"),
 ("remote: a sidecar of another pack accepted", "		if err := named(c.ID == id, nil); err != nil {", "		if err := named(true || c.ID == id, nil); err != nil {"),
 ("remote: a refusal counted as missing", "		case errors.Is(err, errRemoteMissing):\n			rep.list(&rr.Missing", "		case err != nil:\n			rep.list(&rr.Missing"),
 ("remote: another size counted as present", "		case size != keys[key][0].ObjectSize:", "		case false:"),
 ("remote: holes written as zeros", "		for at := int64(0); at < p.n && p.row.pack != 0; {", "		for at := int64(0); at < p.n; {"),
 ("remote: a lost sidecar not put back", "		m.rep.ask(e.path)\n		top, put = \"\", true\n	case isPackFileName(base)", "		return nil\n	case isPackFileName(base)"),
 ("remote: a lost stub not put back", "		m.rep.ask(e.path)\n		top, put = \"\", true\n	case e.path == remoteConfigName", "		return nil\n	case e.path == remoteConfigName"),
 ("remote: a lost owner's fence put back", "	case e.path == remoteManagedName: // the owner's fence: only `remote manage` writes one\n		m.rep.list(&m.rep.Absent, e.path)\n		return nil",
  "	case e.path == remoteManagedName: // the owner's fence: only `remote manage` writes one\n		m.rep.list(&m.rep.Absent, e.path)\n		top, put = \"\", true"),
 ("remote: a mended sidecar not registered by a server", "		opt.live.registerRemoteBodies() // a mended stub or sidecar names its body again", "		_ = opt.live"),
]
src = os.path.join(W, "zeros3.go")
orig = open(src).read()
for name, a, b in D[int(sys.argv[2]) if len(sys.argv) > 2 else 0:int(sys.argv[3]) if len(sys.argv) > 3 else None]:
    if orig.count(a) != 1:
        print(f"{name}: text found {orig.count(a)} times, not run", flush=True); continue
    open(src, "w").write(orig.replace(a, b))
    try:
        r = subprocess.run(["go", "test", "-c", "-o", "/tmp/df233d.test", "."], cwd=W, capture_output=True, text=True, errors="replace")
        if r.returncode:
            print(f"{name}: does not build: {r.stderr.strip()[:200]}", flush=True); continue
        r = subprocess.run(["/tmp/df233d.test", "-test.run", "^(TestDF233|TestDF157)", "-test.count", "1", "-test.v"], cwd=W, capture_output=True, text=True, errors="replace")
        failed = sorted({l.split()[2] for l in r.stdout.splitlines() if l.lstrip().startswith("--- FAIL")})
        print(f"{name}: {'caught by ' + ', '.join(failed) if failed else 'NOT CAUGHT'}", flush=True)
    finally:
        open(src, "w").write(orig)
