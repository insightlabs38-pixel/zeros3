#!/usr/bin/env python3
"""defects.py TREE OUT [N...]: plants one defect at a time in a copy of the engine and names the tests of DF190 that notice it."""
import subprocess, sys, os, concurrent.futures as cf
tree, out = map(os.path.abspath, sys.argv[1:3]); src = open(tree + "/zeros3.go").read()
D = [("such packs are not examined", "f.arrived = 2 - uint8(b2i(f.born == 0 && st.arrivedPack(u)))", "f.arrived = 2"),
 ("their own rewrites are examined again", "f.born == 0 && st.arrivedPack(u)", "st.arrivedPack(u)"),
 ("a rewrite copies raw records unseen", "r.arrived && (r.e.codec == packCodecRaw || comp.static", "r.arrived && (comp.static"),
 ("a rewrite copies long DEFLATE records", "r.arrived && (r.e.codec == packCodecRaw || comp.static && n > packPresetMaxRecord)", "r.arrived && r.e.codec == packCodecRaw"),
 ("a coded record is priced as if it were raw", "float64(max(0, int(e.stored)-len(out)))", "float64(len(data)-len(out))"),
 ("repeats are not counted", "inner = repeated(c.segs, c.u.CompressedRecs == 0)", "inner = 0"),
 ("repeats within a coded record count", "} else if raw || rec != g.rec {", "} else if raw || rec >= 0 {"),
 ("reads do not count", "(c.u.CompressedRecs == 0 || c.u.arrived)", "c.u.CompressedRecs == 0"),
 ("a pack this engine coded is forgotten", "arrivedCoded(entries) {\n\t\ts.noteCoded(path)", "false {\n\t\ts.noteCoded(path)"),
 ("offline repack leaves them", "if chosen[u.idx] || !u.arrived && (onlyArrived || !u.rawCandidate()) {", "if chosen[u.idx] || onlyArrived || !u.rawCandidate() {"),
 ("-recompress leaves them", "(!opt.Recompress || opt.BlockLog == 0)", "!opt.Recompress"),
 ("a pack with other codecs passes for one", "if e.codec != packCodecRaw && e.codec != packCodecDeflate {", "if e.codec == packCodecNative {")]
def run(i):
    name, a, b = D[i]; assert src.count(a) == 1, (name, src.count(a))
    d = f"{out}/d{i}"; os.makedirs(d, exist_ok=True)
    for f in os.listdir(tree):
        if f.endswith("_test.go") or f in ("go.mod", "testdata"):
            if not os.path.exists(f"{d}/{f}"): os.symlink(f"{tree}/{f}", f"{d}/{f}")
    open(d + "/zeros3.go", "w").write(src.replace(a, b)); bad = []
    subprocess.run(["go", "test", "-vet=off", "-c", "-o", "t", "."], cwd=d, check=True)
    for mode in ("", "1"):
        r = subprocess.run(["./t", "-test.timeout", "60s", "-test.v", "-test.run", "^(TestDF190.*|TestDF72CodedPackNotSampled)$"], cwd=d, capture_output=True, text=True, env={**os.environ, **({"ZEROS3_G1_RETIRE_ALL": "1"} if mode else {})})
        bad += [l.split()[2] for l in r.stdout.splitlines() if l.startswith("--- FAIL")]
    os.remove(d + "/t")
    return f"{name}: {'caught by ' + ', '.join(sorted(set(bad))) if bad else 'NOT CAUGHT'}"
with cf.ThreadPoolExecutor(1) as ex:
    for l in ex.map(run, [int(x) for x in sys.argv[3:]] or range(len(D))): print(l, flush=True)
