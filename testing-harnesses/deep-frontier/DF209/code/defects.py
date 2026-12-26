#!/usr/bin/env python3
"""Plants one defect at a time in zeros3.go and runs the DF209 tests, which must fail. defects.py REPO [NAME...]"""
import os, shutil, subprocess, sys, tempfile
from concurrent.futures import ThreadPoolExecutor

DEFECTS = {
    "owner-of-the-base-unchecked": ('slices.Concat(q["volume"], q["from_volume"])', 'q["volume"]'),
    "exact-forgets-the-longer": ("				out = imgAddRange(out, off, end-off)\n				break\n", "				break\n"),
    "exact-page-skips": ("				return out, off, nil\n", "				return out, end, nil\n"),
    "shared-runs-not-loaded": ("	for i, ref := range r.runs {\n		rows := m.runs[ref]\n		if len(rows)", "	for i, ref := range r.runs[:len(r.runs)/2] {\n		rows := m.runs[ref]\n		if len(rows)"),
    "leaf-pair-ignored": ("			if x.leaf || y.leaf {\n				add(p.base, geo.span(x.level))\n", "			if x.leaf || y.leaf {\n				add(p.base, 1)\n"),
    "holes-of-a-whole-map-lost": ("		if a == nil {\n			take(lo, hi)\n			continue\n		}\n", ""),
    "patch-without-its-base": ("			if err := n.onto(m.nodes[n.base]); err != nil {", "			if err := error(nil); err != nil {"),
    "stamp-too-early": ("d > 25*time.Millisecond || d < -time.Second", "d > 0"),
    "stamp-without-ctime": ("			same = *rc.File == *st\n", "			same = rc.File.Size == st.Size && rc.File.Mtime == st.Mtime\n"),
    "changed-file-taken": ("		case !same && !touched && !cfg.Overwrite:", "		case false:"),
    "other-volume-taken": ("			if rc.Volume != r.Volume && !cfg.Overwrite &&", "			if false &&"),
    "base-by-name-only": ("hex.EncodeToString(b.commit[:]) != rc.Commitment {", "false {"),
    "local-chunk-unchecked": ("atomic.AddInt64(&j.res.Read, int64(n)); sha256.Sum256(b) != c.sum {", "atomic.AddInt64(&j.res.Read, int64(n)); false {"),
    "tail-of-a-block-kept": ("				j.edits = append(j.edits, diskEdit{VolumeRange: VolumeRange{u.off + k, u.n - k}})\n", ""),
    "placed-unannounced": ("	if err := cmp.Or(rc.write(j.receipt), diskPoint(\"announced\")); err != nil {", "	if err := diskPoint(\"announced\"); err != nil {"),
    "finished-then-trusted": ("		res.Finished, ours = true, true\n", "		res.Finished = true\n"),
    "log-unchecked": ("err != nil || sha256.Sum256(b) != c.sum {\n			break // where", "err != nil {\n			break // where"),
    "log-forgotten": ("			if c.at = j.log[c.chunkSum]; c.at > 0 {", "			if c.at > 0 {"),
    "shrunk-disk-keeps-its-end": ("	if err := j.disk.Truncate(rc.Size); err != nil {\n		return err\n	}\n", ""),
    "lock-ignored": ("err == nil && l.Type != syscall.F_UNLCK {\n			return fmt.Errorf(\"%w: %s: stop", "err == nil && l.Type > 99 {\n			return fmt.Errorf(\"%w: %s: stop"),
    "hold-forgotten": ('"generation": {fmt.Sprint(gen)}, "hold": {newUUIDv7()}}\n	raw, err := rootCall(v.cfg', '"generation": {fmt.Sprint(gen)}}\n	raw, err := rootCall(v.cfg'),
    "stream-onto-any-base": ("res.From != \"\" && !slices.Contains(names, res.From) {", "false {"),
    "fork-loses-its-origin-name": ("r.Gen == 1 && r.OriginVol", "r.Gen == 0 && r.OriginVol"),
    "stream-adds-to-content": ("			return w.Discard(0, size)\n", "			return nil\n"),
    "stream-end-not-needed": ("		tag, err := in.ReadByte()\n		if err != nil {\n			return nil, res, bad", "		tag, err := in.ReadByte()\n		if err == io.EOF && w != nil {\n			tag, err = 'e', nil\n		}\n		if err != nil {\n			return nil, res, bad"),
    "export-diff-without-zeros": ("			record('z', off, end-off)\n", ""),
    "nbd-first-range-skipped": ("		if r.Off+r.Len <= off {\n			return -1\n		}\n		return 1\n	})\n	for _, r := range x.ranges", "		if r.Off <= off {\n			return -1\n		}\n		return 1\n	})\n	for _, r := range x.ranges"),
    "nbd-writer-offered": ("!ok || !can || t.write {", "!ok || !can {"),
    "nbd-strangers-named": ("err != nil || gen == 0 || len(n.only) > 0 && !slices.Contains(n.only, vol) {", "err != nil || gen == 0 {"),
}


def main():
    repo, names = os.path.abspath(sys.argv[1]), sys.argv[2:] or list(DEFECTS)
    src = open(os.path.join(repo, "zeros3.go")).read()
    for n in names:
        assert src.count(DEFECTS[n][0]) == 1, (n, src.count(DEFECTS[n][0]))
    tests = ["TestDF209" + x for x in ("Stamp", "ChangesOfOwners", "Refused", "Moved", "Holes", "BaseGone", "Lies", "Damage", "Collected", "StreamEnds", "Streams", "NBD", "Changes", "Checkout", "Cuts")]

    here, sliced = os.path.dirname(os.path.abspath(__file__)), tempfile.mktemp()
    subprocess.run(["go", "run", here + "/../../DF203/code/slice.go", repo, sliced, "zeros3_df209_test.go"], check=True)

    def one(n):
        d = tempfile.mkdtemp()
        try:
            for f in ("go.mod", "testdata", "docs"):
                os.symlink(os.path.join(repo, f), os.path.join(d, f))
            shutil.copy(sliced, os.path.join(d, "zeros3_test.go"))
            open(os.path.join(d, "zeros3.go"), "w").write(src.replace(*DEFECTS[n]))
            r = subprocess.run(["go", "test", "-c", "-vet=off", "-gcflags=-N -l", "-o", "t", "."], cwd=d, stdout=subprocess.PIPE, stderr=subprocess.STDOUT)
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

    with ThreadPoolExecutor(4) as e:
        for x in e.map(one, names):
            print(x, flush=True)


main()
