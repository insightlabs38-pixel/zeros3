#!/usr/bin/env python3
"""Plants one defect at a time in zeros3.go and runs the DF205 tests, which must fail. defects.py REPO [NAME...]"""
import os, shutil, subprocess, sys, tempfile
from concurrent.futures import ThreadPoolExecutor

DEFECTS = {
    "volume-head-unpinned": ("				if err == nil && view && !d.a.edited {\n", "				if err == nil && view && false {\n"),
    "frozen-unpinned": ("				c.frozen[vol].hold = true\n", ""),
    "frozen-kept": ("d.freeze(true) // a checkpoint like others, which stays while it is pinned", "d.freeze(false)"),
    "root-unpinned": ("				if err == nil && view {\n					c.pins", "				if err == nil && view && false {\n					c.pins"),
    "scope-late": ("			c.takes[i], c.free = t, append(c.free, func() {", "			c.at = time.Now().UTC().Add(time.Second)\n			c.takes[i], c.free = t, append(c.free, func() {"),
    "change-log-lost": ("		maps.Copy(sc.keys, t.changed)\n", ""),
    "iter-without-kind": ("cur: ftCursor{s: v.s, kind: v.kind, root: v.tree, ahead: v.ahead}}", "cur: ftCursor{s: v.s, root: v.tree, ahead: v.ahead}}"),
    "cut-without-commitment": ('"%s %s %s %d %s\\n", m.Name, m.Kind, m.ID, m.Generation, m.Commitment)', '"%s %s %s %s\\n", m.Name, m.Kind, m.ID, "")'),
    "commitment-unchecked": ('	if want != "" && !strings.EqualFold(want, m.Commitment) {\n		return fmt.Errorf("%w: the store holds a different %s under this ID", errVolumeConflict, m.Kind)', '	if false {\n		return fmt.Errorf("%w: the store holds a different %s under this ID", errVolumeConflict, m.Kind)'),
    "cut-unchecked": ('	if err == nil && q.Cut != "" && !strings', '	if false && q.Cut != "" && !strings'),
    "capture-unchecked": ("		if err := s.captureHas(&c); err != nil {\n			return err\n		}\n		if m.Kind", "		if m.Kind"),
    "owner-fixed-unchecked": ("				if m.Kind == kind && s.ownHas(o, kind, m.ID, none) != nil {", "				if false && s.ownHas(o, kind, m.ID, none) != nil {"),
    "owner-live-unchecked": ("		if s.ownHas(o, kind, id, none) != nil {\n			return fmt.Errorf(\"member %s: %w\", m.Name, none)\n		}\n		live", "		_ = id\n		live"),
    "owner-shares-another's": ('		if x.lease.Owner != "" && v.lease.Owner != x.lease.Owner || v.ended {', "		if v.ended {"),
    "owner-finds-another's": ("!x.ended && (o == nil || x.lease.Owner == o.id) {", "!x.ended {"),
    "owner-quota": ("o != nil && mine >= viewsMaxOwner", "o != nil && mine < 0"),
    "snapshot-unowned": ("	if err := s.ownClaims(claims); err != nil {\n		return err\n	}\n	x.lease.Record.Expires", "	x.lease.Record.Expires"),
    "made-with-first-end": ("	alone := slices.DeleteFunc(slices.Clone(x.lease.Made), w.names)", "	alone := slices.Clone(x.lease.Made)"),
    "made-forgotten-by-share": ("	x.lease.Made = slices.Clone(from.lease.Made)\n", ""),
    "same-content-stored-again": ("	if !ok {\n		return nil, false\n	}\n	return sync", "	if true {\n		return nil, false\n	}\n	return sync"),
    "lingering-not-adopted": ("		ok = ok || slices.Contains(v.lease.Made, id)\n", "		_ = v\n"),
    "no-linger": ("m.Files >= viewLingerMin &&", "m.Files < 0 &&"),
    "lingers-for-ever": ("			w.later(x, viewLinger)\n", "			w.later(x, time.Hour)\n"),
    "named-after-made": ("	if err := s.viewWrite(x); err != nil {\n		return err\n	}\n	fireTestHook(hookViewNamed)", "	fireTestHook(hookViewNamed)"),
    "erased-before-made": ("		if x.lease.State != viewEnding {\n", "		if s.viewErase(id); x.lease.State != viewEnding {\n"),
    "busy-forgotten": ("	w.later(x, viewRetry)\n", "	w.later(x, time.Hour)\n"),
    "not-renewed": ("	x.uses++\n	x.renew()\n	return x, func() {", "	x.uses++\n	return x, func() {"),
    "ends-under-a-reader": ("	if left := time.Until(x.deadline); left > 0 || x.uses > 0 {", "	if left := time.Until(x.deadline); left > 0 {"),
    "end-under-a-reader": ("	last := x.uses == 0\n	w.mu.Unlock()\n	if last {\n		s.viewDrop(x)\n	}\n	return nil\n}", "	last := true\n	w.mu.Unlock()\n	if last {\n		s.viewDrop(x)\n	}\n	return nil\n}"),
    "file-never-moved": ("	x.lease.Record.Expires = x.deadline.Add(x.ttl).UTC()\n", ""),
    "not-loaded": ("		s.viewsLoad() // before anything can delete what they read\n", ""),
    "loaded-unpinned": ("			x.pins = append(x.pins, s.viewPinned(&m))\n			if err = s.viewDescribe(&m)", "			if err = s.viewDescribe(&m)"),
    "loaded-though-over": ("		if l.State != viewOpen || time.Now().After(l.Record.Expires) {", "		if l.State != viewOpen {"),
    "loaded-though-opening": ("		if l.State != viewOpen || time.Now().After(l.Record.Expires) {", "		if time.Now().After(l.Record.Expires) {"),
    "loaded-unchecked": ("			if err = s.viewDescribe(&m); err != nil {\n				err = fmt.Errorf", "			if err = s.viewDescribe(&m); err != nil && false {\n				err = fmt.Errorf"),
    "time-runs-in-commands": ("	if w.started {\n		x.timer", "	if true {\n		x.timer"),
    "later-build's-file-removed": ("is left as it is: %v\", viewsDir, e.Name(), err)\n			continue", "is left as it is: %v\", viewsDir, e.Name(), err)\n			os.Remove(filepath.Join(s.root, viewsDir, e.Name()))\n			continue"),
    "handoff-refuses": ("	viewsDir,                     // read sessions, which go on at the destination (section 16zx)\n", ""),
    "protect-refuses": ('	case "LOCK", "segments.lock", handoffName, viewsDir:', '	case "LOCK", "segments.lock", handoffName:'),
    "group-reseek-spins": (' || l.group != "" && strings.HasPrefix(r.at, l.group) // all of the member is one group', ""),
    "seek-past-prefix": ("		if !ok {\n			continue\n		}\n		if k != \"\" && x == l.group", "		if k != \"\" && x == l.group"),
    "list-out-of-order": ("range slices.Sorted(maps.Keys(x.by)) { // no path", "range slices.Backward(slices.Sorted(maps.Keys(x.by))) { // no path"),
    "volume-directory": ('	if dir {\n		name += "/"\n	}\n	r := x.by[name]', '	r := cmp.Or(x.by[name], x.by[name+"/"])\n	_ = dir'),
    "read-not-clipped": ("max(min(q.Length, res.Size-q.Offset), 0)", "max(q.Length, 0)"),
    "extents-from-start": ("n = min(off+n, res.Size) - max(off, from); n <= 0 {", "n = min(off+n, res.Size) - off; n <= 0 {"),
    "copy-keeps-half": ("		if err != nil {\n			ftRemoveStage(stage)\n		}\n	}()\n	for _, m := range rec.Members {", "	}()\n	for _, m := range rec.Members {"),
    "copy-of-the-head": ("Tree: m.ID, Gen: m.Generation, Out: dst, Owners: owners})\n			src.close()\n			if err == nil && r.Commitment != m.Commitment {", "Tree: m.ID, Out: dst, Owners: owners})\n			src.close()\n			if false {"),
}


def main():
    repo, names = os.path.abspath(sys.argv[1]), sys.argv[2:] or list(DEFECTS)
    src = open(os.path.join(repo, "zeros3.go")).read()
    for n in names:
        assert src.count(DEFECTS[n][0]) == 1, (n, src.count(DEFECTS[n][0]))
    tests = ["TestDF205" + x for x in ("Life", "Restart", "Names", "Owners", "Copy", "Moves", "OneCut", "Linger", "Concurrent")]

    def one(n):
        d = tempfile.mkdtemp()
        try:
            for f in os.listdir(repo):
                if f != "zeros3.go" and f != "testing-harnesses" and f != ".git":
                    os.symlink(os.path.join(repo, f), os.path.join(d, f))
            open(os.path.join(d, "zeros3.go"), "w").write(src.replace(*DEFECTS[n]))
            r = subprocess.run(["go", "test", "-c", "-vet=off", "-o", "t", "."], cwd=d, stdout=subprocess.PIPE, stderr=subprocess.STDOUT)
            if r.returncode:
                return "%s: BUILD FAILED %s" % (n, r.stdout.decode()[:300])
            for t in tests:
                try:
                    r = subprocess.run(["./t", "-test.run", "^%s$" % t], cwd=d, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=40)
                except subprocess.TimeoutExpired:
                    return "%s: caught by %s (time)" % (n, t)
                if r.returncode:
                    return "%s: caught by %s" % (n, t)
            return "%s: SURVIVED" % n
        finally:
            shutil.rmtree(d)

    with ThreadPoolExecutor(2) as e:
        for x in e.map(one, names):
            print(x, flush=True)


main()
