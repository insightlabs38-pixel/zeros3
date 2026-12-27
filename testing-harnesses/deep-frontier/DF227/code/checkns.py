#!/usr/bin/env python3
"""checkns.py GITDIR COMMIT STATEDIR [STATEDIR2]: a feed consumer's state (an exported tree) against git, without zeros3.
The live keys are exactly `git ls-tree -r COMMIT`, and each has the size of its blob and its MD5 as ETag (a single PUT).
With STATEDIR2: the live entries of both states are the same (versions, ETags, sizes)."""
import glob, hashlib, json, os, subprocess, sys

git, commit, state = sys.argv[1:4]
def live(d):
    out = {}
    for f in sorted(glob.glob(os.path.join(d, "state", "*.jsonl"))):
        for line in open(f, encoding="utf-8"):
            e = json.loads(line)
            if not e.get("d"):
                out[e["k"]] = e["v"]
    return out
mine = live(state)
ls = subprocess.run(["git", "-C", git, "-c", "core.quotepath=off", "ls-tree", "-r", "-z", commit], check=True, capture_output=True).stdout.decode().split("\0")
cat = subprocess.Popen(["git", "-C", git, "cat-file", "--batch"], stdin=subprocess.PIPE, stdout=subprocess.PIPE)
bad, n = [], 0
for row in filter(None, ls):
    meta, path = row.split("\t", 1)
    sha = meta.split()[2]
    cat.stdin.write(sha.encode() + b"\n"); cat.stdin.flush()
    size = int(cat.stdout.readline().split()[2]); data = cat.stdout.read(size); cat.stdout.read(1)
    n += 1
    v = mine.get(path)
    if v is None or v["size"] != size or v["etag"].strip('"') != hashlib.md5(data).hexdigest():
        bad.append(path)
extra = sorted(set(mine) - {r.split("\t", 1)[1] for r in filter(None, ls)})
res = {"git_files": n, "live": len(mine), "wrong": len(bad), "extra": len(extra), "first": (bad + extra)[:5]}
if len(sys.argv) > 4:
    other = live(sys.argv[4])
    res["same_as_other"] = other == mine
print(json.dumps(res))
sys.exit(0 if not bad and not extra and res.get("same_as_other", True) else 1)
