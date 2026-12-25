#!/usr/bin/env python3
"""defects.py TREE OUT [N...]: plants one defect at a time in a copy of the engine and names the tests of DF194 that notice it."""
import subprocess, sys, os, concurrent.futures as cf
tree, out = map(os.path.abspath, sys.argv[1:3]); src = open(tree + "/zeros3.go").read()
D = [("a unit's digest is not compared", "if refUnitSum(out) != [16]byte(e[2:refUnitEntry]) {", "if false {"),
 ("bytes after the last unit are ignored", "	if at != len(b) {\n		return bad\n	}\n	return nil\n}\n\n// refUnitsBlock", "	return nil\n}\n\n// refUnitsBlock"),
 ("an anchor of any length", "|| !refAnchorSize(len(anchor)) {", "|| len(anchor) == 0 {"),
 ("a copy across the end of the anchor stops there", "			for k := at + n; k < op; k++ { // the rest is the output's own beginning\n				out[k] = out[k-d]\n			}\n", "			_ = n\n"),
 ("the match index keeps a unit's positions", "		e.head[a], e.head3[b] = e.chain[i], e.undo3[i-from]\n", "		_, _ = a, b\n"),
 ("a damaged unit takes its page along", "				m.want = m.need // the damage may be in a unit that was not asked for\n", "				return\n"),
 ("units may follow two pages", "l.pages == 1 && l.kind == packCodecRefPage2 && e.codec == packCodecRefUnits", "l.kind == packCodecRefPage2 && e.codec == packCodecRefUnits"),
 ("no fence", "{ref3, packRef3Feature}, ", "{ref3 && false, packRef3Feature}, "),
 ("whole pages are kept", "			if e != nil && c.n+refPage2Size <= budget {", "			if e != nil && budget > 0 {"),
 ("copies do not prefer the anchor", "m >= refMinMatch && m+refAnchorGain >= n {", "m >= refMinMatch && n == 0 {"),
 ("poor units are used", "return from[o/unit] >= refPageFloor || r.free(o/unit) }", "return from[o/unit] >= 0 }"),
 ("verification skips a page of units", "			} else if isRefRecord(e.codec) {\n				b, err", "			} else if isRefRecord(e.codec) && e.codec != packCodecRefUnits {\n				b, err"),
 ("a joined pack refuses units", "!(isRefRecord(e.codec) && e.codec != packCodecRefPage)", "e.codec != packCodecRefPage2 && e.codec != packCodecRefCtx")]
def run(i):
    name, a, b = D[i]; assert src.count(a) == 1, (name, src.count(a))
    d = f"{out}/d{i}"; os.makedirs(d, exist_ok=True)
    for f in os.listdir(tree):
        if f.endswith("_test.go") or f in ("go.mod", "testdata"):
            if not os.path.exists(f"{d}/{f}"): os.symlink(f"{tree}/{f}", f"{d}/{f}")
    open(d + "/zeros3.go", "w").write(src.replace(a, b))
    subprocess.run(["go", "test", "-vet=off", "-c", "-o", "t", "."], cwd=d, check=True)
    r = subprocess.run(["bash", "-c", "ulimit -v 12000000; exec ./t \"$@\"", "t", "-test.timeout", "60s", "-test.v", "-test.run", "^(TestDF194.*|FuzzDF194.*)$"], cwd=d, capture_output=True, text=True)
    bad = [l.split()[2] for l in r.stdout.splitlines() if l.startswith("--- FAIL")] + (["a panic"] if "panic:" in r.stdout + r.stderr else [])
    if r.returncode and not bad: bad = [f"the end of the test process ({r.returncode})"]
    os.remove(d + "/t")
    return f"{name}: {'caught by ' + ', '.join(sorted(set(bad))) if bad else 'NOT CAUGHT'}"
with cf.ThreadPoolExecutor(1) as ex:
    for l in ex.map(run, [int(x) for x in sys.argv[3:]] or range(len(D))): print(l, flush=True)
