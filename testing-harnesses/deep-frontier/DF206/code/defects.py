#!/usr/bin/env python3
"""defects.py OUT_DIR: plants defects in a copy of the engine, all in one test binary, switched by DF206_DEFECT, and runs the DF206 tests against each."""
import concurrent.futures as cf, os, re, shutil, subprocess, sys

D = [  # what, original, replacement
    ("a conflict is not looked for", "			if !bases[i].same(k.cur, was) {\n", "			if !@ && !bases[i].same(k.cur, was) {\n"),
    ("a whole scope is not compared", "		if !b.Whole {\n			continue\n", "		if !b.Whole || @ {\n			continue\n"),
    ("names that went from a whole scope are not missed", "		if len(b.all) > seen {", "		if !@ && len(b.all) > seen {"),
    ("a mirror stays valid after a rebase", "		next[i].Stale = next[i].Whole\n", "		next[i].Stale = next[i].Whole && !@\n"),
    ("the bucket stays open after the commit", "			s.stageShutLocked(r.ID, true) // nothing", "			s.stageShutLocked(r.ID, !@) // nothing"),
    ("what was put between look and commit is not noticed", "				if y.prepared != x.prepared {", "				if !@ && y.prepared != x.prepared {"),
    ("prepared is not compared", "		if q.Prepared != \"\" && q.Prepared != prepared {", "		if !@ && q.Prepared != \"\" && q.Prepared != prepared {"),
    ("scopes are not enforced", "		if i < 0 {\n			return stageErr(\"s3://%s/%s is outside", "		if i < 0 && @ {\n			i = 0\n		}\n		if i < 0 {\n			return stageErr(\"s3://%s/%s is outside"),
    ("history of the stage stays", "	return s.stagePrune(r.ID)\n}\n\n// stageDropRoots", "	if @ {\n		return nil\n	}\n	return s.stagePrune(r.ID)\n}\n\n// stageDropRoots"),
    ("bases stay", "	return roots, snaps, errors.Join(", "	if @ {\n		return roots, snaps, nil\n	}\n	return roots, snaps, errors.Join("),
    ("a check's snapshot outlives a crash", "s.stageDropSnapshots([]string{stageCheckID(r.ID)}, nil))", "s.stageDropSnapshots([]string{map[bool]string{false: stageCheckID(r.ID), true: r.ID}[@]}, nil))"),
    ("forks stay", "		if !x.Made {\n			continue", "		if !x.Made || @ {\n			continue"),
    ("bases are made before they are recorded", "	if _, err := s.stageSave(n, nil); err != nil { // so that none is lost", "	if _, err := s.stageSave(map[bool]*StageRecord{false: n, true: r}[@], nil); err != nil { // so that none is lost"),
    ("budgets count the stage as a bucket", "	if strings.HasPrefix(bucket, stagePrefix) && stageOf(bucket) != \"\" {", "	if !@ && strings.HasPrefix(bucket, stagePrefix) && stageOf(bucket) != \"\" {"),
    ("a published root is not found again", "g == r.gen && c == r.commit {\n			return out, nil", "g == r.gen && c == r.commit && !@ {\n			return out, nil"),
    ("a moved head of a tree is overwritten", "	_, release, err := s.holdImport(k, x.Target, gen, [32]byte{}, x.Generation, base)", "	if h, _ := s.typedRoot(k, x.Target, 0); @ && h != nil && h.gen != x.Generation {\n		return out, nil\n	}\n	_, release, err := s.holdImport(k, x.Target, gen, [32]byte{}, x.Generation, base)"),
    ("objects beside a root are forgotten", "len(r.Roots) == 1 && (rows > 0 ||", "len(r.Roots) == 1 && (rows > 0 && !@ ||"),
    ("damage passes the check", "c.Damage > 0 || len(c.Manifests) > 0)", "c.Damage > 0 && !@ || len(c.Manifests) > 0 && !@)"),
    ("expiry is never reached", "			case !r.Expires.After(now):\n", "			case !@ && !r.Expires.After(now):\n"),
    ("orphans go at once", "drop = !made[id].Add(stageOrphan).After(now); !drop {", "drop = @ || !made[id].Add(stageOrphan).After(now); !drop {"),
    ("an unreadable record counts as none", "			case errors.Is(err, errNoSuchStage):\n				if s.Head", "			case errors.Is(err, errNoSuchStage) || @ && err != nil:\n				if s.Head"),
    ("a deletion beats the object staged after it", "		if r.gone && k.set != nil { // written", "		if r.gone && k.set != nil && @ {\n			k.set = nil\n		}\n		if r.gone && k.set != nil { // written"),
    ("deleting leaves the staged object", "			if p.remove(k); gone[name] {", "			if !@ {\n				p.remove(k)\n			}\n			if gone[name] {"),
    ("a mirror by import deletes nothing", "				if !names[e.Key] {\n					gone", "				if !names[e.Key] && !@ {\n					gone"),
    ("the client takes equal size for equal content", "		if isStaged && x.ETag == sum {\n", "		if isStaged && (x.ETag == sum || @) {\n"),
    ("the client's mirror does not tie the scope", "		edit.Whole = st.Scopes[at].Scope\n", "		edit.Whole = map[bool]string{false: st.Scopes[at].Scope}[@]\n"),
    ("uploads outlive the commit", "	for _, u := range s.ownUploads(stagePrefix + r.ID) {\n", "	for _, u := range s.ownUploads(stagePrefix + r.ID) {\n		if @ {\n			break\n		}\n"),
    ("the catalog's lookup says no name is there", "	var e *snapshotEntryV1\n	if ok {\n		r, err := snapDecodeRow(val)", "	var e *snapshotEntryV1\n	if ok && !@ {\n		r, err := snapDecodeRow(val)"),
]
out = sys.argv[1]
src = open("zeros3.go").read()
for i, (what, a, b) in enumerate(D):
    if src.count(a) != 1:
        sys.exit(f"{what}: found {src.count(a)} times")
    src = src.replace(a, b.replace("@", f'(os.Getenv("DF206_DEFECT") == "{i}")'))
shutil.rmtree(out, ignore_errors=True)
os.makedirs(out)
for f in os.listdir("."):
    if f.endswith(".go") and f != "zeros3.go" or f in ("go.mod", "testdata"):
        os.symlink(os.path.abspath(f), f"{out}/{f}")
open(f"{out}/zeros3.go", "w").write(src)
subprocess.run(["go", "test", "-c", "-o", "t.bin", "."], cwd=out, check=True)


def test(i):
    r = subprocess.run(["./t.bin", "-test.run", "^TestDF206", "-test.failfast", "-test.timeout", "60s"], cwd=out, env={**os.environ, "DF206_DEFECT": str(i)}, capture_output=True, text=True)
    m = re.findall(r"--- FAIL: (TestDF206\w+)", r.stdout)
    return i, r.returncode, m[0] if m else ("panic or timeout" if r.returncode else "")


with cf.ThreadPoolExecutor(3) as ex:
    res = list(ex.map(test, [-1, *range(len(D))]))
assert res[0][1] == 0, "the tests fail without a defect"
for i, code, by in res[1:]:
    print(f"{'caught' if code else 'MISSED'}\t{D[i][0]}\t{by}")
print(f"{sum(1 for r in res[1:] if r[1])} of {len(D)} caught")
