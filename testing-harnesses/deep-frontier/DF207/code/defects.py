#!/usr/bin/env python3
"""Plants one defect at a time in zeros3.go and runs the DF207 tests, which must fail. defects.py REPO [NAME...]"""
import os, subprocess, sys, tempfile, shutil
from concurrent.futures import ThreadPoolExecutor

DEFECTS = {
    "diff-forgets-runs": ("			sides[i][ref.sum] = ref\n		}\n	}\n	for len(level[0])", "			_ = ref\n		}\n	}\n	for len(level[0])"),
    "diff-one-side": ("	for i := range sides {\n		for sum, ref := range sides[i] {", "	for i := range sides[:1] {\n		for sum, ref := range sides[i] {"),
    "diff-deep-nodes-skipped": ("				} else if !in[1-i][ref.sum] {", "				} else if !in[1-i][ref.sum] && top < 2 {"),
    "rename-not-seen": ("		l := wasAt[e.is]\n", "		l := wasAt[0]\n"),
    "name-taken-not-added": ("		} else if gone[i] {\n			was = 0 // what", "		} else if gone[-1] {\n			was = 0 // what"),
    "moved-directory-forgotten": ("out[i+1].Path == c.Path && !moved(c.Path) {", "out[i+1].Path == c.Path && (true || moved(c.Path)) {"),
    "content-as-attributes": ("		if content {\n			return \"content\", nil\n		}\n", "		if content {\n			return \"attributes\", nil\n		}\n"),
    "needs-all": ("func(c bundleChunkDesc) bool { return have[c.sha] }", "func(c bundleChunkDesc) bool { return false && have[c.sha] }"),
    "now-not-open": ("				x.open[i] = s.vols.writers[m.ID] != nil || s.vols.trees[m.ID] != nil\n", ""),
    "prefix-not-emptied": ("	if err := p.below(raw, func(_ string, k *transactionKey) error { p.remove(k); return nil }); err != nil {", "	if err := p.below(raw, func(_ string, k *transactionKey) error { return nil }); err != nil {"),
    "condition-ignores-missing": ("	if len(want) > 0 {\n		return fail(\"%q is gone since", "	if false {\n		return fail(\"%q is gone since"),
    "condition-ignores-first-gone": ("		} else if len(want) > 0 && want[0].Key < key {\n", "		} else if len(want) > 0 && want[0].Key < key && want[0].Key == \"\" {\n"),
    "condition-by-key": ("err != nil || e.manifestUUID == k.cur.manifestUUID && e.manifestSHA256 == k.cur.manifestSHA256 {\n				return err", "err != nil || e.manifestUUID != \"\" {\n				return err"),
    "snapshot-of-another-scope": ("	if at := v.d.SourcePrefix; v.d.SourceBucket != bucket || at != \"\" && !strings.HasPrefix(prefix, at+\"/\") {", "	if at := v.d.SourcePrefix; v.d.SourceBucket != bucket {"),
    "retain-ignores-captures": ("		if named[volKey(id, gens[i])] {\n			i++\n			continue\n		}\n", ""),
    "retain-first-capture-only": ("			if l == nil {\n				break // not a series\n			}\n			for _, k := range l {\n				named[k] = true\n			}\n", "			if l == nil {\n				break // not a series\n			}\n			for _, k := range l {\n				named[k] = true\n			}\n			break\n"),
    "delete-leaves-members": ("	if res, err = s.capturePrune(series, 0); err == nil && res.Kept > 0 {", "	if err == nil && res.Kept > 0 {"),
    "keep-of-newest": ("	if err != nil || gen == 0 || !req.New ||", "	if err != nil || !req.New ||"),
    "inodes-again": ("		r.nextIno = max(r.nextIno, p.head.tree.nextIno) // the head's", "		_ = p.head.tree.nextIno // the head's"),
    "back-without-condition": ("				q.If = append(q.If, TransactionCondition{Prefix: at, Snapshot: m.ID})\n", ""),
    "back-without-capture": ("			if err != nil || !was.same(now) {\n", "			if err != nil {\n"),
    "back-beside-a-writer": ("		if now.open[i] {\n", "		if now.open[i] && false {\n"),
    "back-commitment-ignored": ("	if v.Commitment != \"\" && !strings.EqualFold(v.Commitment, c.Commitment) {", "	if false {"),
    "record-names-old-generations": ("				m.Generation, m.Commitment, m.Made = next[k].Generation, next[k].Commitment, true\n", "				_, _ = m, next[k]\n"),
    "record-drops-restores": ("req.Declared, \"\", to.name\n", "req.Declared, \"\", \"\"\n"),
    "back-equal-root-published": ("		if was.state(i) == to.state(j) {\n", "		if false && was.state(i) == to.state(j) {\n"),
    "replaced-member-taken": ("m.Kind != \"snapshot\" && m.ID != old.ID {\n			return fmt.Errorf(\"%w: member %s was", "false {\n			return fmt.Errorf(\"%w: member %s was"),
    "repeated-request-again": ("	if head.Operation == req.Operation {\n		head.Present = true\n		return &CaptureReverted", "	if false {\n		head.Present = true\n		return &CaptureReverted"),
    "owner-goes-back-anywhere": ("				err = cmp.Or(s.ownMembers(ownScope(r), req.Series, 0), s.ownMembers(ownScope(r), req.Series, req.Revert.Generation))\n", ""),
    "stage-root-not-expected": ("Expect: y.Generation, Commitment: y.Commitment, From:", "Expect: y.Generation, From:"),
    "stage-roots-dropped": ("			return nil\n		}, roots)\n", "			return nil\n		}, TransactionRequest{If: roots.If})\n"),
    "budget-after-roots": ("	if err := budget.planTransaction(p, items); err != nil {\n		return err\n	}\n", "	if err := budget.planTransaction(p, items); err != nil && len(req.Roots) == 0 {\n		return err\n	}\n"),
}

def main():
    repo, names = sys.argv[1], sys.argv[2:] or list(DEFECTS)
    src = open(os.path.join(repo, "zeros3.go")).read()
    for n in names:
        assert src.count(DEFECTS[n][0]) == 1, (n, src.count(DEFECTS[n][0]))

    here = os.path.dirname(os.path.abspath(__file__))
    tests = tempfile.mktemp()
    subprocess.run(["go", "run", here + "/slice.go", repo, tests, "zeros3_df207_test.go", "zeros3_df207_group_test.go", "zeros3_df206_test.go"], check=True)

    def one(n):
        d = tempfile.mkdtemp()
        try:
            for f in ("go.mod", "testdata", "docs"):
                os.symlink(os.path.join(repo, f), os.path.join(d, f))
            shutil.copy(tests, os.path.join(d, "zeros3_test.go"))
            open(os.path.join(d, "zeros3.go"), "w").write(src.replace(*DEFECTS[n]))
            r = subprocess.run(["go", "test", "-vet=off", "-gcflags=-N -l", "-run", "TestDF207|TestDF206Roots", "-timeout", "60s", "."], cwd=d, capture_output=True, text=True, errors="replace")
            out = r.stdout + r.stderr
            which = sorted({l.split()[2] for l in out.splitlines() if l.startswith("--- FAIL")})
            if "build failed" in out:
                print(n + ": BUILD FAILED " + out[:400], flush=True)
                return False
            print(n + ": " + ("caught by " + (", ".join(which) or "a crash or the time limit") if r.returncode else "SURVIVED"), flush=True)
            return r.returncode != 0
        finally:
            shutil.rmtree(d)

    with ThreadPoolExecutor(2) as p:
        got = list(p.map(one, names))
    os.unlink(tests)
    print(f"{sum(got)} of {len(got)} caught")

main()
