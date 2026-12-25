#!/usr/bin/env python3
"""Plants one defect at a time in zeros3.go and runs the DF196 tests, which must fail. defects.py REPO [NAME...]"""
import os, subprocess, sys, tempfile, shutil
from concurrent.futures import ThreadPoolExecutor

DEFECTS = {
    "id-not-kept": ("		p.VersionID = p.ManifestUUID\n	}\n}\n", "	}\n}\n"),
    "id-kept-twice": ("	if versionIndex(rows, p.ManifestUUID, false) < 0 {\n", "	if true {\n"),
    "batch-forgets-object": ("= cur, c.rows, c.own; c.root {\n						view[key] = c.set\n", "= c.set, c.rows, c.own; c.root {\n						view[key] = c.set\n"),
    "promoted-row-stays": ("			take(versionIndex(c.rows, below.versionID, true))\n", ""),
    "current-not-pruned": ("			drop = append(drop, last.versionID)\n", "			_ = last\n"),
    "promotes-below-lower-marker": ("c.root = cur == nil && r.gone && out[0] == top", "_ = top\n		c.root = cur == nil && r.gone"),
    "never-undeletes": ("c.root = cur == nil && r.gone && out[0] == top", "_ = top\n		c.root = false"),
    "promotes-marker": ("below != nil && !versionMarker(below) {", "below != nil {"),
    "hidden-row-deleted": ("i >= 0 && versionShown(rows[i]) {\n		take(i)", "i >= 0 {\n		take(i)"),
    "hidden-row-served": ("	if h == nil || !versionShown(h) {", "	if h == nil {"),
    "append-without-row": ("extends = !b.versions // there it is a version like any other", "extends = true"),
    "upload-without-id": ("		if prevPayload, err = s.archivedIn(b, key, prev); err != nil {\n			return nil, err\n		}\n", "		_ = b\n		prevPayload = archivedVersionPayload(prev, historyReasonOverwritten)\n"),
    "replay-forgets-setting": ("			s.buckets[p.Bucket].versions = true\n", ""),
    "checkpoint-forgets-setting": ("nsBucketRec{b.name, b.createdAt, b.count, b.versions})\n	}\n	if len(s.uploads)", "nsBucketRec{b.name, b.createdAt, b.count, false})\n	}\n	if len(s.uploads)"),
    "no-fence": ("s.ensureStoreFormat(storeFormatVersionHistoryPrune), s.ensureFeature(objectVersionsFeature))", "s.ensureStoreFormat(storeFormatVersionHistoryPrune))"),
    "bucket-gone-with-versions": ("		if left, err := s.versionsLeft(name); err != nil || left {", "		if left, err := s.versionsLeft(name); err != nil || left && false {"),
    "owner-scope-open": ("		if b, _, _, err := parseCopySourceVersion(src); err == nil {\n			return refuse(b)", "		if b, _, err := parseCopySource(src); err == nil {\n			return refuse(b)"),
    "receipt-of-a-put": ("retained: true, deleted: !put || versionMarker(e)}", "retained: true, deleted: !put}"),
    "copy-scope-without-version": ("		key += \"\\x00\" + version\n", ""),
    "early-id": ("ok := b != nil && b.versions && e.seq > b.since", "ok := b != nil && b.versions"),
    "transaction-allowed": ("		if s.keepsVersions(bucket) { // its rows cannot", "		if false { // its rows cannot"),
    "marker-served": ("		return nil, errDeleteMarker\n		}\n		return e, nil\n	}\n	e, err := s.lookupObject", "		return e, nil\n		}\n		return e, nil\n	}\n	e, err := s.lookupObject"),
    "latest-of-a-deleted-key": ("latest: e == newest && versionMarker(e)})", "latest: e == newest && !versionMarker(e)})"),
    "resume-skips": ("					rows, cur = rows[:i], nil\n", "					rows, cur = rows[:max(0, i-1)], nil\n"),
    "resume-repeats-group": ("ok && (!byKey || group == startAfterKey) {", "ok && !byKey {"),
    "resume-skips-group": ("ok && (!byKey || group == startAfterKey) {", "ok {"),
    "budget-of-old-version": ("		bytes[budRetained] -= out[0].size\n", ""),
    "budget-of-promotion": ("			bytes[budBytes] += below.size\n", ""),
    "metadata-names": ("h[\"x-amz-meta-\"+strings.ToLower(kv.Key)] = []string{kv.Value}", "h.Set(\"x-amz-meta-\"+kv.Key, kv.Value)"),
}

def main():
    repo, names = sys.argv[1], sys.argv[2:] or list(DEFECTS)
    src = open(os.path.join(repo, "zeros3.go")).read()

    for n in names:
        assert src.count(DEFECTS[n][0]) == 1, (n, src.count(DEFECTS[n][0]))

    def one(n):
        d = tempfile.mkdtemp()
        try:
            for f in os.listdir(repo):
                if f.endswith(".go") or f in ("go.mod", "testdata", "docs"):
                    os.symlink(os.path.join(repo, f), os.path.join(d, f))
            os.unlink(os.path.join(d, "zeros3.go"))
            open(os.path.join(d, "zeros3.go"), "w").write(src.replace(*DEFECTS[n]))
            r = subprocess.run(["go", "test", "-vet=off", "-run", "TestDF196", "-timeout", "120s", "."], cwd=d, capture_output=True, text=True, errors="replace")
            out = r.stdout + r.stderr
            which = sorted({l.split()[2] for l in out.splitlines() if l.startswith("--- FAIL")})
            if "build failed" in out:
                print(n + ": BUILD FAILED " + out[:400], flush=True)
                return False
            print(n + ": " + ("caught by " + (", ".join(which) or "a crash") if r.returncode else "SURVIVED"), flush=True)
            return r.returncode != 0
        finally:
            shutil.rmtree(d)

    with ThreadPoolExecutor(2) as p:
        got = list(p.map(one, names))
    print(f"{sum(got)} of {len(got)} caught")

main()
