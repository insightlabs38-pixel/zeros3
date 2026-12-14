#!/usr/bin/env python3
"""F33 fixture generations. gendata.py FAMILY OUT: writes OUT/g0, OUT/g2 (g0 with seeded
sparse edits) and OUT/g3 (the family's next upstream version). Deterministic for a given
source tree (seed 33). Sparse edit: 1% of files get 1-3 in-place byte runs of 16-256 bytes
replaced, 0.2% of files are added (copies of existing files with one edit) and 0.2% removed."""
import os, random, shutil, sys
SRC = {
  "dsrc": ("/usr/local/go/src", "/root/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.5.linux-amd64/src"),
  "dbin": ("/usr/local/go/pkg/tool/linux_amd64", "/root/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.5.linux-amd64/pkg/tool/linux_amd64"),
  "hpy":  ("/usr/lib/python3.11", "/usr/lib/python3.12"),
  "hdoc": ("/usr/share/doc", None),
}
def files(root):
    out = []
    for d, ds, fs in os.walk(root):
        ds[:] = sorted(x for x in ds if x != "__pycache__" and not os.path.islink(os.path.join(d, x)))
        for f in sorted(fs):
            p = os.path.join(d, f)
            if os.path.isfile(p) and not os.path.islink(p):
                out.append(os.path.relpath(p, root))
    return out
def copy(src, dst, rels):
    for r in rels:
        os.makedirs(os.path.dirname(os.path.join(dst, r)), exist_ok=True)
        shutil.copyfile(os.path.join(src, r), os.path.join(dst, r))
def edit(path, rng):
    b = bytearray(open(path, "rb").read())
    for _ in range(rng.randint(1, 3)):
        if not b: b += bytes(rng.randrange(256) for _ in range(64)); continue
        n = rng.randint(16, 256); off = rng.randrange(len(b))
        b[off:off + n] = bytes(rng.randrange(256) for _ in range(n))
    open(path, "wb").write(bytes(b))
fam, out = sys.argv[1], sys.argv[2]
a, b = SRC[fam]
rng = random.Random(33)
g0 = files(a)
copy(a, os.path.join(out, "g0"), g0)
g2 = os.path.join(out, "g2"); copy(a, g2, g0)
k = max(1, len(g0) // 100); m = max(1, len(g0) // 500)
if fam == "dbin": k, m = 2, 0
for r in rng.sample(g0, k): edit(os.path.join(g2, r), rng)
for i, r in enumerate(rng.sample(g0, m)):
    p = os.path.join(g2, os.path.dirname(r), "f33add%d_" % i + os.path.basename(r)); shutil.copyfile(os.path.join(g2, r), p); edit(p, rng)
for r in rng.sample(g0, m): os.remove(os.path.join(g2, r))
if b:
    copy(b, os.path.join(out, "g3"), files(b))
print(fam, "g0 files", len(g0), "edited", k, "added", m, "removed", m)
