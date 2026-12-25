#!/usr/bin/env python3
"""Plants one defect at a time in the engine (go build overlay) and runs the tests below. usage: defects.py WORKTREE [WORDS]"""
import re, subprocess, sys, tempfile
from concurrent.futures import ThreadPoolExecutor
W = sys.argv[1]
src = open(W + "/zeros3.go").read()
TESTS = ("^(TestDF189(RootLog|GraphUUIDs|GraphTables|Tables|Scan|Rebuild|Observer).*|TestDF49Graph(MatchesFullScan|LooseChunkCheckedEveryMark|TransientRoots|SnapshotDelete)|TestDF49ExplicitAuditCatchesDrift|"
         "TestP3_ReachabilityMatchesReference_(Healthy|Damage)|TestDF104ScanSnapshotTables|TestDF170DamageIsReportedAsBefore|TestDF82GraphAuthorityMatchesFullScan|TestDF185Damage)$")
D = [
    ("a root's own digest is not logged", "own := l.mans.shas[p] != sha\n", "own := false && l.mans.shas[p] != sha\n"),
    ("a verdict is dropped before its last root", "left[st.aux]--; left[st.aux] == 0 && !o.keepManifests", "left[st.aux]--; left[st.aux] <= 1 && !o.keepManifests"),
    ("verdicts are not kept for roots of later blocks", "\t\t\t\theld[int32(ub+i)] = v\n", "\t\t\t\t_ = i\n"),
    ("the digest of the first root is reported, not the sound one", "\t\tmans.shas[i] = sha\n\t}\n\tif slices", "\t\t_, _ = i, sha\n\t}\n\tif slices"),
    ("unusable manifests count as live", "\t\tmans.bad = usable\n", ""),
    ("UUID counts beside their manifest are not settled", "\tfor u, n := range ids {\n\t\tg.idSet(u, n)\n\t}\n", "\t_ = ids\n"),
    ("only the UUIDs of changed roots are settled", "\t\t\t\t\tids[u] = g.idCount(u)\n", "\t\t\t\t\t_ = u\n"),
    ("a UUID another manifest has is indexed twice", "\t\tif g.idAt(u) < 0 {\n\t\t\tg.mans.ids[p] = u\n", "\t\tif true {\n\t\t\tg.mans.ids[p] = u\n"),
    ("the UUID index is stale after a compaction", "\tif g.mans.compact() {\n\t\tg.byID.build(g.mans.ids, len(g.mans.ids), g.isOdd)\n\t}\n", "\tg.mans.compact()\n"),
    ("a rebuild counts a manifest's roots for its UUID only", "\t\tmore(own, -1) // the", "\t\t_ = own // the"),
    ("a rebuild forgets chunks outside the packs", "\t\t\tg.loose = append(g.loose, g.chunks.keys[i])\n\t\t}\n\t}\n\t// The live set", "\t\t}\n\t}\n\t// The live set"),
    ("a rebuild forgets chunks of transient roots", "\t\t\ttr.chunks.put(g.chunks.keys[i], g.chunks.lens[i])\n\t\t}\n\t}\n\ttrIDs", "\t\t\t_ = i\n\t\t}\n\t}\n\ttrIDs"),
    ("a rebuild forgets manifests of transient roots", "\t\tif !g.mans.has(sha) {\n\t\t\ttr.manifests.put(sha, 0)\n\t\t}\n", "\t\t_ = sha\n"),
    ("a rebuild forgets UUIDs of transient roots", "\t\t\ttrIDs[id] = true\n\t\t}\n\t}\n\trr.graphLive", "\t\t}\n\t}\n\trr.graphLive"),
    ("a graph is built over conflicting lengths", "!rr.OK() || rr.tbl.clash ||", "!rr.OK() ||"),
    ("the presence check ignores lengths", "if loc := r.loc(); int64(loc.logical) == tbl.lens[i] {", "if true {"),
    ("chunks no pack has are not looked for", "\t\t\t\tif kind != \"\" {\n\t\t\t\t\tbad = append(bad, chunkFailure{uint32(i), kind, detail})", "\t\t\t\tif false {\n\t\t\t\t\tbad = append(bad, chunkFailure{uint32(i), kind, detail})"),
    ("the graph enters its digests in the scan's result", "\town := *g.chunks.digestTable // the graph enters more digests; the scan's result keeps its view\n\tg.chunks.digestTable = &own\n", ""),
    ("an observer hears the oldest version first", "return cmp.Compare(b.seq, a.seq) })\n\t\t}\n\t\tfor _, e := range list {\n\t\t\troots.root", "return cmp.Compare(a.seq, b.seq) })\n\t\t}\n\t\tfor _, e := range list {\n\t\t\troots.root"),
    ("issues name the key of the step before", "\tst.name = c.front(st.name)\n", "\told := slices.Clone(st.name)\n\tst.name = c.front(st.name)\n\tif len(old) > 0 {\n\t\tst.name = append(old[:0:0], old...)\n\t}\n"),
]
def one(d):
    name, a, b = d
    if src.count(a) != 1:
        return "%s | NOT APPLIED (%d places)" % (name, src.count(a))
    o, exe, ov = tempfile.mktemp(suffix=".go"), tempfile.mktemp(), tempfile.mktemp(suffix=".json")
    open(o, "w").write(src.replace(a, b))
    open(ov, "w").write('{"Replace":{"%s/zeros3.go":"%s"}}' % (W, o))
    c = subprocess.run(["go", "test", "-vet=off", "-overlay", ov, "-c", "-o", exe, "."], cwd=W, capture_output=True, text=True)
    if c.returncode:
        return name + " | does not build: " + c.stderr[:300]
    r = subprocess.run([exe, "-test.run", TESTS, "-test.timeout", "120s"], cwd=W, capture_output=True, text=True)
    failed = re.findall(r"^--- FAIL: (\S+)", r.stdout, re.M)
    subprocess.run(["rm", "-f", exe, o, ov])
    return name + (" | caught by " + ", ".join(failed) if failed else " | caught (exit %d)" % r.returncode if r.returncode else " | MISSED")
todo = [d for d in D if len(sys.argv) < 3 or any(w in d[0] for w in sys.argv[2:])]
with ThreadPoolExecutor(2) as ex:
    for line in ex.map(one, todo):
        print(line, flush=True)
