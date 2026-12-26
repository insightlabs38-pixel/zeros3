#!/usr/bin/env python3
"""Plants one defect at a time in zeros3.go and runs the DF211 tests, which must fail. defects.py REPO [NAME...]"""
import os, shutil, subprocess, sys, tempfile
from concurrent.futures import ThreadPoolExecutor

DEFECTS = {
    "keys-as-paths": ("		out[i].Key = to + out[i].Key[len(from):]\n", "		out[i].Key = path.Join(to, out[i].Key[len(from):])\n"),
    "fork-shares-tree": ("r.Tree = newUUIDv7()\n			}\n			t.Roots = append(t.Roots, r)\n		}\n		rec.Members, at", "r.Tree, r.Create, r.Expect = m.ID, false, m.Generation\n			}\n			t.Roots = append(t.Roots, r)\n		}\n		rec.Members, at"),
    "fork-any-names": ("	for _, n := range q.Only {\n		if !slices", "	for _, n := range q.Only[:0] {\n		if !slices"),
    "record-lost-by-save": ("rec.Name, rec.Fork = cmp.Or(rec.Name, head.Name), head.Fork", "rec.Name = cmp.Or(rec.Name, head.Name)"),
    "kept-copy-is-workspace": ("	rec.Fork, rec.Applied = nil, nil // its generations", "	// its generations"),
    "history-ignores-restores": ("err == nil && id == a && n < gens[i] {\n			gen = n\n", "err == nil && id == a && n < gens[i] {\n"),
    "revert-keeps-applied": ("	rec.Applied = nil\n", ""),
    "cross-is-guessed": ("		if x := &all[i]; x.at > best.at || x.of > best.of {", "		if x := &all[i]; false && x.at > best.at {"),
    "older-state-applied": ("tc.Series) && n >= tc.Generation {", "tc.Series) && n >= tc.Generation+99 {"),
    "only-own-history": ("	all := append(mine, theirs...)\n", "	all := append(mine, theirs[:0]...)\n"),
    "oldest-base": ("best == nil || x.at >= best.at && x.of >= best.of {", "best == nil {"),
    "conflict-unseen": ("			default:\n				x.conflict(MergeConflict{Path: key", "			case \"never\":\n				x.conflict(MergeConflict{Path: key"),
    "same-bytes-conflict": ("				if same {\n					break\n				}\n", "				_ = same\n"),
    "removal-not-taken": ("		case sameVersion(o, b):\n			use = t\n", "		case sameVersion(o, b):\n			if t != nil {\n				use = t\n			}\n"),
    "own-overwritten": ("		case sameVersion(o, t) || sameVersion(t, b):\n", "		case sameVersion(o, t) || sameVersion(t, b) && b != nil && false:\n"),
    "take-reversed": ("			case \"theirs\":\n				use = t\n				x.Taken++\n", "			case \"theirs\":\n				x.Taken++\n"),
    "typed-conflict-unseen": ("	case now == was || take == \"theirs\" && m.Kind == \"volume\":", "	case now == was || m.Kind == \"volume\":"),
    "tree-merge-planned-only": ("r.Tree, r.Merge = m.ID, x.mix", "r.Tree = m.ID"),
    "tree-conflicts-dropped": ("		x.conflict(MergeConflict{Path: c.Path, Kind: c.Kind,", "		_ = append(x.Conflicts, MergeConflict{Path: c.Path, Kind: c.Kind,"),
    "tree-side-dropped": ("x.Status, x.from, x.mix = \"merged\", b, &TransactionMerge{Prefer: take}", "x.Status, x.from, x.mix = \"merged\", b, &TransactionMerge{}"),
    "merged-counts-of-theirs": ("				m.Files, m.Bytes = r.tree.Counts.Files, r.tree.Counts.Bytes\n", ""),
    "apply-into-use": ("x.from != nil && now.open[now.at(x.Name)] {", "x.from != nil && false {"),
    "apply-unconditional": ("			t.If = append(t.If, TransactionCondition{Prefix: at, Snapshot: m.ID})\n			if x != nil", "			if x != nil"),
    "apply-expects-nothing": ("s.captureLeft(head, now, q.Expect, \"before \"", "s.captureLeft(head, now, 0, \"before \""),
    "apply-with-conflicts": ("	if out.Conflicts > 0 {\n		out.Refused", "	if out.Conflicts > 99 {\n		out.Refused"),
    "plan-applies": ("	if !change || q.DryRun {", "	if !change {"),
    "record-names-theirs": ("			m.Generation, m.Commitment, m.Made = made[k].Generation, made[k].Commitment, true\n		}\n		return rec.put()", "			_, _ = m, made[k]\n		}\n		return rec.put()"),
    "delete-takes-others": ("		if others[m.ID] {", "		if false && others[m.ID] {"),
    "delete-any-series": ("	if c.Fork == nil {\n		return res, workspaceErr", "	if false {\n		return res, workspaceErr"),
    "delete-leaves-bucket": ("	if b := workBucket + series; s.HeadBucket(b) == nil {", "	if b := workBucket + series; false && s.HeadBucket(b) == nil {"),
    "file-forgets-chunks": ("			if !have[c.SHA256] {\n				sum, err", "			if !have[c.SHA256] && j == 0 {\n				sum, err"),
    "file-forgets-nodes": ("				if !p.seen[x.sha] {\n					p.seen[x.sha] = true\n					p.meta", "				if p.seen[x.sha] = true; len(p.meta) < 2 {\n					p.meta"),
    "file-has-everything": ("				have[c.SHA256] = true\n", ""),
    "history-not-in-file": ("			if g > roots[i].Generation || g < roots[i].Generation && left <= 0 {", "			if g != roots[i].Generation {"),
    "dictionary-shifted": ("	win := append(make([]byte, 0, int64(len(dict))+r.raw), dict...)", "	win := append(make([]byte, 0, int64(len(dict))+r.raw), dict[:len(dict)/2]...)"),
    "base-not-checked": ("			if hex.EncodeToString(is[:]) != m.Commitment {\n", "			if hex.EncodeToString(is[:]) == \"\" {\n"),
    "missing-base-ignored": ("		if !found {\n			return out", "		if false && !found {\n			return out"),
    "changed-copy-ignored": ("		} else if err == nil && !x.Equal {\n", "		} else if err == nil && false {\n"),
    "another-line-ignored": ("		if err != nil || same.Commitment != doc.Commit {\n", "		if err != nil || same == nil {\n"),
    "edits-not-checked": ("	if err == nil && sha256.Sum256(frame) != want {\n		err = errors.New(\"the edits", "	if false {\n		err = errors.New(\"the edits"),
    "objects-not-placed": ("	out.Objects, err = workspaceObjects(cfg.Dest, rec, before)\n", ""),
    "archive-reads-changes": ("	if slices.Contains(a.hdr.Features, changesFeature) {\n		return nil, archErr(\"%s holds", "	if false {\n		return nil, archErr(\"%s holds"),
    "owner-exports": ("err = errNoSuchFileTree; ownScope(r) == nil {", "err = errNoSuchFileTree; true {"),
    "owner-forks": ("			} else if ownScope(r) != nil || req.Revert != nil", "			} else if req.Revert != nil"),
}


def main():
    repo, names = os.path.abspath(sys.argv[1]), sys.argv[2:] or list(DEFECTS)
    src = open(os.path.join(repo, "zeros3.go")).read()
    for n in names:
        assert src.count(DEFECTS[n][0]) == 1, (n, src.count(DEFECTS[n][0]))
    tests = tempfile.mktemp()
    subprocess.run(["go", "run", repo + "/testing-harnesses/deep-frontier/DF207/code/slice.go", repo, tests, "zeros3_df211_test.go", "zeros3_df211_group_test.go"], check=True)

    def one(n):
        d = tempfile.mkdtemp()
        try:
            for f in ("go.mod", "testdata", "docs"):
                os.symlink(os.path.join(repo, f), os.path.join(d, f))
            shutil.copy(tests, os.path.join(d, "zeros3_test.go"))
            open(os.path.join(d, "zeros3.go"), "w").write(src.replace(*DEFECTS[n]))
            r = subprocess.run(["go", "test", "-vet=off", "-gcflags=-N -l", "-run", "TestDF211", "-timeout", "90s", "."], cwd=d, capture_output=True, text=True, errors="replace")
            out = r.stdout + r.stderr
            which = sorted({l.split()[2] for l in out.splitlines() if l.startswith("--- FAIL")})
            if "build failed" in out or r.returncode and not which and "panic: " not in out:
                return n + ": DID NOT RUN " + out[-300:], False
            return n + ": " + ("caught by " + (", ".join(which) or "the time limit") if r.returncode else "SURVIVED"), bool(r.returncode)
        finally:
            shutil.rmtree(d)

    good = 0
    with ThreadPoolExecutor(3) as p:
        for line, ok in p.map(one, names):
            print(line, flush=True)
            good += ok
    os.unlink(tests)
    print("%d of %d caught" % (good, len(names)))


main()
