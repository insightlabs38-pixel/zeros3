#!/usr/bin/env python3
"""defects.py OUT_DIR: plants defects in a copy of the engine, all in one test binary, switched by DF210_DEFECT, and runs the DF210 tests against each."""
import concurrent.futures as cf, os, re, shutil, subprocess, sys

D = [  # what, original, replacement
    ("chunks are compared without their offsets", "b.sum == e.sum && b.off-b.start() == e.off-e.start()", "b.sum == e.sum && (@ || b.off-b.start() == e.off-e.start())"),
    ("a found row's offset is forgotten", "p := b.start() + e.off - b.off + 1", "p := b.start() + e.off - b.off + 1\n						if @ {\n							p = b.start() + 1\n						}"),
    ("part of a row counts as all of it", "if b.off <= e.off && b.off+b.n >= e.off+e.n {", "if b.off <= e.off && (@ || b.off+b.n >= e.off+e.n) {"),
    ("holes that both have are runs", "b.flags == patchHole && e.flags == patchHole ||", "!@ && b.flags == patchHole && e.flags == patchHole ||"),
    ("moved content is not looked for", "	if m.base == nil || !slices.ContainsFunc(m.segs, func", "	if m.base == nil || @ || !slices.ContainsFunc(m.segs, func"),
    ("segments join whatever they copy from", "(g.kind != patchRef || m.segs[k].from+m.segs[k].n == g.from)", "(@ || g.kind != patchRef || m.segs[k].from+m.segs[k].n == g.from)"),
    ("the address cache is not updated by one-byte addresses", "		c.update(addr)\n		return uint8(2 + vcdNear", "		if !@ {\n			c.update(addr)\n		}\n		return uint8(2 + vcdNear"),
    ("the stream's head is written for every section", "			if !begun[i] {", "			if !begun[i] || @ {"),
    ("stored chunks keep the coder's model", "		e.lzrcModel.reset()\n		stale = lzrcPriceEvery\n", "		if !@ {\n			e.lzrcModel.reset()\n		}\n		stale = lzrcPriceEvery\n"),
    ("a dictionary is not started anew", "			z.win = z.win[:0]\n", "			if !@ {\n				z.win = z.win[:0]\n			}\n"),
    ("copies out of the target read the base", "				whole = whole || o.addr+n > w.srcN", "				whole = whole || o.addr+n > w.srcN && !@"),
    ("a long run's byte is not taken", "			adds = adds[1:]\n", "			if o.n < 4096 || !@ {\n				adds = adds[1:]\n			}\n"),
    ("checksums are not compared", "	if x.verify && int64(adler32.Checksum(buf)) != w.adler {", "	if !@ && x.verify && int64(adler32.Checksum(buf)) != w.adler {"),
    ("a patch that says nothing of its result is taken", "	if p.verify = req.SHA256 == \"\"; p.verify && !p.adlers {", "	if p.verify = req.SHA256 == \"\"; p.verify && !p.adlers && !@ {"),
    ("the header's SHA-256 is ignored", "		req.SHA256 = cmp.Or(req.SHA256, h.SHA256)\n", "		if !@ {\n			req.SHA256 = cmp.Or(req.SHA256, h.SHA256)\n		} else {\n			p.adlers = true\n		}\n"),
    ("the base's SHA-256 is not compared", "			if man.ObjectSHA256 != strings.ToLower(b.SHA256) {", "			if man.ObjectSHA256 != strings.ToLower(b.SHA256) && !@ {"),
    ("a file that is the base is emptied first", "	if !same {\n		err = f.Truncate(0)", "	if !same || @ {\n		err = f.Truncate(0)"),
    ("a file keeps its old end", "	if err == nil && same && p.total < base.size {", "	if err == nil && same && p.total < base.size && !@ {"),
    ("any place counts as in place", "			case same && c.in != nil && c.off == c.at:\n				x.named += c.n\n			case c.in != nil:\n				err = x.place", "			case same && c.in != nil && (@ || c.off == c.at):\n				x.named += c.n\n			case c.in != nil:\n				err = x.place"),
    ("another generation counts as the head", "x.res[*op.From].Generation == x.t.head.Gen && base.ino == f.f.ino", "(@ || x.res[*op.From].Generation == x.t.head.Gen) && base.ino == f.f.ino"),
    ("another file counts as the one written", "&& base.ino == f.f.ino", "&& (@ || base.ino == f.f.ino)"),
    ("another volume counts as the one written", "same := base != nil && off == 0 && req.Sources[0].Volume == w.vol &&", "same := base != nil && off == 0 && (@ || req.Sources[0].Volume == w.vol) &&"),
    ("a volume keeps its size", "	if same && p.total != w.Size() {", "	if same && p.total != w.Size() && !@ {"),
    ("an older generation of the volume counts as the head", "x.res[req.Sources[0]].Generation == w.Head().Gen && w.logged == 0", "(@ || x.res[req.Sources[0]].Generation == w.Head().Gen) && w.logged == 0"),
    ("owners are not asked for what a patch reads", "	if err := s.ownSources(ownScope(r), sources); err != nil {\n		writeComposeError", "	if err := s.ownSources(ownScope(r), sources); err != nil && !@ {\n		writeComposeError"),
    ("the operation is named without the patch", "		recipe = sha256.Sum256(append(recipe[:], patch.sum[:]...))", "		if !@ {\n			recipe = sha256.Sum256(append(recipe[:], patch.sum[:]...))\n		}"),
    ("pieces are kept where they were read", "				r.i, r.k = r.i-r.k, 0", "				if r.i, r.k = r.i-r.k, 0; @ {\n					r.k = r.i\n				}"),
    ("a spool stays in tmp", "os.Remove(f.Name()) != nil {\n			p.left", "!@ && os.Remove(f.Name()) != nil {\n			p.left"),
    ("far copies are taken whatever their span", "		if h-l > patchSpan {\n			return false", "		if h-l > patchSpan && !@ {\n			return false"),
    ("flushed edits of a volume are taken for its head", " && w.logged == 0\n", " && (@ || w.logged == 0)\n"),
]
out = sys.argv[1]
src = open("zeros3.go").read()
for i, (what, a, b) in enumerate(D):
    if src.count(a) != 1:
        sys.exit(f"{what}: found {src.count(a)} times")
    src = src.replace(a, b.replace("@", f'(os.Getenv("DF210_DEFECT") == "{i}")'))
shutil.rmtree(out, ignore_errors=True)
os.makedirs(out)
for f in os.listdir("."):
    if f.endswith(".go") and f != "zeros3.go" or f in ("go.mod", "testdata"):
        os.symlink(os.path.abspath(f), f"{out}/{f}")
open(f"{out}/zeros3.go", "w").write(src)
subprocess.run(["go", "test", "-c", "-o", "t.bin", "."], cwd=out, check=True)


def test(i):
    r = subprocess.run(["./t.bin", "-test.run", "^TestDF210", "-test.failfast", "-test.timeout", "90s"], cwd=out, env={**os.environ, "DF210_DEFECT": str(i)}, capture_output=True, text=True)
    m = re.findall(r"--- FAIL: (TestDF210\w+)", r.stdout)
    return i, r.returncode, m[0] if m else ("panic or timeout" if r.returncode else "")


with cf.ThreadPoolExecutor(3) as ex:
    res = list(ex.map(test, [-1, *range(len(D))]))
assert res[0][1] == 0, "the tests fail without a defect"
for i, code, by in res[1:]:
    print(f"{'caught' if code else 'MISSED'}\t{D[i][0]}\t{by}")
