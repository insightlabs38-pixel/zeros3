#!/usr/bin/env python3
"""Plants one defect at a time in zeros3.go and runs the DF203 tests, which must fail. defects.py REPO [NAME...]"""
import os, subprocess, sys, tempfile, shutil
from concurrent.futures import ThreadPoolExecutor

DEFECTS = {
    "a-day-early": ("AddDate(0, 0, days+1) // a Duration", "AddDate(0, 0, days) // a Duration"),
    "not-at-midnight": ("	return t.UTC().Truncate(lifecycleDay).AddDate(0, 0, days+1)", "	return t.UTC().AddDate(0, 0, days)"),
    "long-ages-overflow": ("	return t.UTC().Truncate(lifecycleDay).AddDate(0, 0, days+1)", "	return t.UTC().Truncate(lifecycleDay).Add(time.Duration(days+1) * lifecycleDay)"),
    "latest-rule-wins": ("(by == nil || t.Before(at)) && r.fits(size)", "(by == nil || at.Before(t)) && r.fits(size)"),
    "size-ignored": ("	return size > r.more && (r.less < 0 || size < r.less)", "	return true"),
    "size-inclusive": ("	return size > r.more &&", "	return size >= r.more &&"),
    "newer-ignored": ("kept >= r.newer && (by == nil", "(by == nil"),
    "newer-counts-markers": ("		if !marker {\n			kept++\n		}", "		kept++"),
    "disabled-rule-runs": ("		if r.Status == \"Enabled\" {\n			l.rules", "		if true {\n			l.rules"),
    "tag-ignored": ("			if err := unknown(f.Rest); err != nil {\n				return nil, err\n			}\n", ""),
    "tag-in-and-ignored": ("				if err := unknown(a.Rest); err != nil {\n					return nil, err\n				}\n				prefix", "				prefix"),
    "transition-ignored": ("		if err := unknown(r.Rest); err != nil {\n			return nil, err\n		}\n", ""),
    "marker-with-versions-below": ("	if top != nil && left == 0 {", "	if top != nil {"),
    "marker-age-is-its-own": ("			from, _ = uuidTime(above)\n", ""),
    "markers-not-by-days": ("			t, ok := r.objectDue(born)\n", "			t, ok := born, false\n"),
    "receipt-dropped": ("		return operationMarked(e.manifestUUID, since) != operationNone || operationMarked(e.versionID, since) != operationNone\n	}\n	above", "		return false && since > 0\n	}\n	above"),
    "overwritten-object-goes": ("					if !exists || cur.manifestUUID != id {", "					if _ = id; !exists {"),
    "old-rules-go-on": ("b == nil || b.lifecycle != p.l {", "b == nil {"),
    "fenced-bucket-changed": ("	return p.s.ownFenced(p.bucket)\n", "	return nil\n"),
    "closed-scope-pruned": ("		if err := s.scopeClosed(p.bucket, key); err != nil {\n			p.rep.Refused++", "		if err := s.scopeClosed(p.bucket, key); err != nil && false {\n			p.rep.Refused++"),
    "decided-by-the-plan": ("		picks := lifecycleRows(rules, key, rows, cur, &p.clock)\n", "		_ = cur\n		picks := lifecycleRows(rules, key, rows, nil, &p.clock)\n"),
    "long-key-half-done": ("		if rest {\n			break\n		}\n", ""),
    "frame-unbounded": ("		rest := len(picks) > lifecycleFrame\n", "		rest := false\n"),
    "window-skips-a-key": ("from, more = string(v.key)+\"\\x00\", true", "from, more = string(v.key)+\"0\", true"),
    "nested-prefix-lost": ("			out[n-1].rules = append(out[n-1].rules, r)\n", "			_ = r\n"),
    "undeleted-object-unseen": ("|| seq != k.seq && !k.look.After(now)", "|| false && seq != k.seq && !k.look.After(now)"),
    "due-forgotten": ("k.last.Next != nil && !k.last.Next.After(now) ||", "false ||"),
    "looks-at-noon": ("		if !k.look.After(now) { // nothing was written\n			k.look = lifecycleMidnight(now, 0)\n		}\n", ""),
    "replay-forgets-rules": ("		if p.Lifecycle != nil {\n", "		if p.Lifecycle != nil && false {\n"),
    "replay-keeps-deleted-rules": ("	if text == \"\" {\n		b.lifecycle = nil\n		return nil", "	if text == \"\" {\n		return nil"),
    "checkpoint-forgets-rules": ("		if err := s.adoptLifecycle(buckets[b.Name], b.Lifecycle); err != nil {", "		if err := s.adoptLifecycle(buckets[b.Name], \"\"); err != nil {"),
    "no-fence": ("s.ensureStoreFormat(storeFormatVersionHistoryPrune), s.ensureFeature(objectLifecycleFeature))", "s.ensureStoreFormat(storeFormatVersionHistoryPrune))"),
    "plan-changes": ("			if !p.dry {\n				if err := p.commit(func() { s.submitRootCommits(reqs) })", "			if true {\n				if err := p.commit(func() { s.submitRootCommits(reqs) })"),
    "uploads-of-another-bucket": ("		if up.bucket != p.bucket {\n			continue\n		}\n		at, by", "		at, by"),
    "header-without-rule-fit": ("	if at, by := lifecycleObjectDue(l.ends, key, size, made); by != nil {\n		w", "	if at, by := lifecycleObjectDue(l.ends, key, -1, made); by != nil {\n		w"),
    "budget-not-told": ("	budget.apply()\n	apply()\n	s.nsMetadataDebtApplied()\n	q, st", "	apply()\n	s.nsMetadataDebtApplied()\n	q, st"),
    "owner-path-makes-a-bucket": ("r.Method == http.MethodPut && !setting {", "r.Method == http.MethodPut {"),
}

def main():
    repo, names = sys.argv[1], sys.argv[2:] or list(DEFECTS)
    src = open(os.path.join(repo, "zeros3.go")).read()
    for n in names:
        assert src.count(DEFECTS[n][0]) == 1, (n, src.count(DEFECTS[n][0]))

    here = os.path.dirname(os.path.abspath(__file__))
    tests = tempfile.mktemp()
    subprocess.run(["go", "run", here + "/slice.go", repo, tests, "zeros3_df203_test.go"], check=True)

    def one(n):
        d = tempfile.mkdtemp()
        try:
            for f in ("go.mod", "testdata", "docs"):
                os.symlink(os.path.join(repo, f), os.path.join(d, f))
            shutil.copy(tests, os.path.join(d, "zeros3_test.go"))
            open(os.path.join(d, "zeros3.go"), "w").write(src.replace(*DEFECTS[n]))
            r = subprocess.run(["go", "test", "-vet=off", "-gcflags=-N -l", "-run", "TestDF203", "-timeout", "40s", "."], cwd=d, capture_output=True, text=True, errors="replace")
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
