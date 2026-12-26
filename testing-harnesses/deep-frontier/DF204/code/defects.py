#!/usr/bin/env python3
"""defects.py REPO WORK [name ...]: plants one defect at a time by an overlay, builds, and runs the DF204 tests, which must fail."""
import json, os, subprocess, sys
from concurrent.futures import ThreadPoolExecutor

repo, work, only = sys.argv[1], sys.argv[2], sys.argv[3:]
src = open(os.path.join(repo, "zeros3.go")).read()
D = [
 ("condition-ignored", "err != nil || r.gen != c.Generation {", "err != nil {"),
 ("publication-does-not-wait", "	for v.txns.held[key] != nil {\n		v.txns.freed.Wait()\n	}\n	return v.txns.doubt[key]", "	return v.txns.doubt[key]"),
 ("listing-beside-the-names", "	t.gate.Lock()\n	n := 0@@	t.gate.Unlock()\n	if err != nil {", "	n := 0@@	if err != nil {"),
 ("roots-before-objects", "	x.done, x.doubt = true, nil\n	return x.s.vols.mu.Unlock, nil", "	x.done, x.doubt = true, nil\n	x.s.vols.mu.Unlock()\n	time.Sleep(200 * time.Microsecond)\n	return func() {}, nil"),
 ("no-intent", "if err := writeFileDurable(filepath.Join(s.root, \"tmp\"), x.intent, encodeRootIntent(s.journal.end.Load(), roots)); err != nil {", "if err := os.WriteFile(x.intent+\"-\", nil, 0o644); err != nil {"),
 ("undecided-is-completed", "			if !decided {\n				if r.gen == 1 {", "			if false {\n				if r.gen == 1 {"),
 ("decided-is-dropped", "	return false, nil\n}\n\n// rootInPlace", "	return false, nil\n}\n\n// rootInPlace"),
 ("never-decided", "		if n > 0 {\n			return true, nil\n		}", "		if n > 0 {\n			return false, nil\n		}"),
 ("part-of-an-intent", "if n > 0 && (n != len(roots) || n != len(rows)) {", "if false {"),
 ("removed-generation-is-back", "	case head > r.gen:\n		return false, true, nil", "	case head > r.gen:\n		return false, false, nil"),
 ("removed-volume-is-back", "		return false, r.gen > 1, nil", "		return false, false, nil"),
 ("torn-root-kept", "		return false, false, nil // damaged: the intent has it whole", "		return true, false, nil"),
 ("logs-gone-before-the-decision", "		if w.part != nil {\n			w.part.after = drop", "		if false {\n			w.part.after = drop"),
 ("logs-stay", "			if p.after != nil && x.doubt == nil {", "			if false {"),
 ("folded-beside-an-intent", "	if s.vols.txns.open.Load() > 0 {\n		return nil", "	if false {\n		return nil"),
 ("copy-of-two-moments", "		if cut.installs != installs {", "		if cut.installs < installs {"),
 ("doubt-forgotten", "			t.doubt[rootTxnKey(p.kind, p.id)] = x.doubt", "			_ = p"),
 ("collected-in-doubt", "	if err := s.rootTxnDoubt(); err != nil {", "	if err := s.rootTxnDoubt(); false {"),
 ("names-not-taken-back", "		for n--; n > 0; n-- {", "		for ; false; n-- {"),
 ("flushed-edits-lost", "		if p.vol.logged > 0 {", "		if false {"),
 ("completed-checkpoint-unseen", "	if p.head.gen != q.Expect {", "	if false {"),
 ("unchanged-has-no-generation", "	if !t.dirty() && t.part == nil {", "	if !t.dirty() {"),
 ("read-only-open-says-nothing", "		if s.vols.txns.pending = n; n == 0 || try == 10 {", "		if n = 0; n == 0 || try == 10 {"),
 ("parent-of-the-source", "r.Tree, r.Gen, r.ParentGen, r.Parent, r.Created = p.id, gen+1, gen, parent, ftNow().UTC()", "r.Tree, r.Gen, r.Created = p.id, gen+1, ftNow().UTC()"),
 ("commitment-of-from-unasked", "	if err := composeCommitment(f.Commitment, p.src.commit); err != nil {", "	if err := composeCommitment(\"\", p.src.commit); err != nil {"),
 ("commitment-of-head-unasked", "	if err := composeCommitment(q.Commitment, p.head.commit); err != nil {", "	if err := composeCommitment(\"\", p.head.commit); err != nil {"),
 ("owner-reads-others", "	if err := cmp.Or(s.ownSources(o, src), q.check()); err != nil {", "	if err := q.check(); err != nil {"),
 ("owner-takes-others", "			if err := has(k, r.From.ID); err != nil {", "			if err := has(k, r.From.ID); false {"),
 ("roots-in-version-1", "req.Version < 2 && req.typed()", "false"),
 ("reservation-kept", "	for _, k := range x.kept {\n		delete(t.held, k)\n	}", ""),
 ("source-not-held", "p.src, p.free = &bundleRoot{fileTreeKind, f.ID, rd.root.Gen, rd.root.commit, nil, rd.root}, rd.Close", "p.src, p.free = &bundleRoot{fileTreeKind, f.ID, rd.root.Gen, rd.root.commit, nil, rd.root}, nil\n		rd.Close()"),
 ("staged-files-left", "			if p.tmp != \"\" {\n				os.Remove(p.tmp)\n			}", ""),
 ("empty-directories-left", "			if p.made && x.doubt == nil {", "			if false {"),
 ("exists-unnoticed", "			if _, err = s.VolumeRootAt(p.id, 0); !errors.Is(err, errNoSuchVolume) {", "			if false {"),
]
D = [d for d in D if d[1] != d[2]]


def run(d):
    name, old, new = d
    text = src
    for a, b in zip(old.split("@@"), new.split("@@"), strict=True):
        if text.count(a) != 1:
            return name, "PATTERN %d" % text.count(a)
        text = text.replace(a, b)
    p = os.path.join(work, name)
    open(p + ".go", "w").write(text)
    json.dump({"Replace": {os.path.join(repo, "zeros3.go"): p + ".go"}}, open(p + ".json", "w"))
    b = subprocess.run(["go", "test", "-vet=off", "-overlay", p + ".json", "-c", "-o", p + ".test", "."], cwd=repo, capture_output=True, text=True)
    if b.returncode:
        return name, "BUILD " + b.stderr[-300:]
    try:
        r = subprocess.run([p + ".test", "-test.run", "^TestDF204", "-test.timeout", "60s"], cwd=repo, capture_output=True, text=True)
    finally:
        for x in (".go", ".json", ".test"):
            os.remove(p + x)
    bad = [l.split()[2] for l in r.stdout.splitlines() if l.startswith("--- FAIL")]
    if r.returncode and not bad:
        bad = ["panic or timeout"]
    return name, "caught by " + ", ".join(bad) if bad else "MISSED"


with ThreadPoolExecutor(2) as ex:
    for name, res in ex.map(run, [d for d in D if not only or d[0] in only]):
        print(name + ":", res, flush=True)
