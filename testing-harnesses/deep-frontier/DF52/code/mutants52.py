"""DF52 mutants: apply one textual mutation to zeros3.go in a scratch copy of the tree, run the focused tests.
usage: python3 -I mutants52.py REPO SCRATCH   (prints one line per mutant: killed / SURVIVED)"""
import os, shutil, subprocess, sys
repo, scratch = sys.argv[1], sys.argv[2]
TESTS = "^(TestDF52|TestFB09LegacyCopy$|TestDirectPack_BuilderEmitsSpecPackBytes$|TestP1A_VerifyPackExactEquivalentToFull$|TestFB07|TestDF18RunsIntegrity$|TestDF14|TestPackCompression_PhysicalAccounting$)"
M = [
 ("M1 header check ignores lengths/codec", "	h := e.recHdr()\n	return int64(len(rec)) >= h && bytes.Equal(rec[:h], want[:h])", "	h := e.recHdr()\n	if e.v2 {\n		h = 8\n	}\n	return int64(len(rec)) >= h && bytes.Equal(rec[:h], want[:h])"),
 ("M2 anchor from digest bytes 1..9", "		copy(b[0:8], e.sha[:8])\n		putU24(b[8:11], e.logical)", "		copy(b[0:8], e.sha[1:9])\n		putU24(b[8:11], e.logical)"),
 ("M3 contiguity at format 1 header size", "		if e.off != next+uint64(e.recHdr()) {", "		if e.off != next+packRecordHeaderSize {"),
 ("M4 stub header always format 1", "			h, err := stubPackHeader(stub[:])", "			h, err := canonicalPackHeader, error(nil)"),
 ("M5 migration does not select format 1 packs", "			if !u.v2 && u.LiveRecords > 0 && !chosen[u.idx] {", "			if false && !u.v2 && u.LiveRecords > 0 && !chosen[u.idx] {"),
 ("M6 legacy copy keeps packhdr2", "	dropPackV2 := slices.Contains(s.format.Features, packHeaderV2Feature) && len(s.packSnap().packs) == 0", "	dropPackV2 := false"),
 ("M7 locator run loses the format", "	p.info.v2 = src[2] == 1", "	p.info.v2 = false"),
 ("M8 locator generation binding loses the format", "records: int(index.count), v2: index.v2},", "records: int(index.count)},"),
 ("M9 header/footer version agreement not required", "	if v := binary.LittleEndian.Uint16(ft[4:6]); v != version {", "	if v := binary.LittleEndian.Uint16(ft[4:6]); v != version && v != packFormatVersion && v != packFormatV2 {"),
 ("M10 new store without the fence (builder then writes format 1)", "		format.Features = append(format.Features, packHeaderV2Feature)", "		_ = format.Features"),
]
src = open(os.path.join(repo, "zeros3.go")).read()
work = os.path.join(scratch, "mut")
shutil.rmtree(work, ignore_errors=True); os.makedirs(work)
for f in os.listdir(repo):
    if f.endswith(".go") or f == "go.mod": shutil.copy(os.path.join(repo, f), work)
shutil.copytree(os.path.join(repo, "testdata"), os.path.join(work, "testdata"))
for name, old, new in M:
    assert src.count(old) == 1, (name, src.count(old))
    open(os.path.join(work, "zeros3.go"), "w").write(src.replace(old, new))
    r = subprocess.run(["go", "test", "-count=1", "-short", "-run", TESTS, "."], cwd=work, capture_output=True, text=True, timeout=1800)
    fails = sorted({l.split()[2] for l in r.stdout.splitlines() if l.startswith("--- FAIL:")})
    print(f"{name}: {'killed by ' + ','.join(fails[:4]) if r.returncode else 'SURVIVED'}", flush=True)
open(os.path.join(work, "zeros3.go"), "w").write(src)
