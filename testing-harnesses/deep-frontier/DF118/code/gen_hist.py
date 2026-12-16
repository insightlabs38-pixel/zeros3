#!/usr/bin/env python3
"""Authentic workload from a git history: one pass per first-parent commit.

usage: gen_hist.py <repo> <rev-range> <outdir> [max_file_bytes]
Writes <outdir>/ops.jsonl ({"put": [[key, blobfile]...], "del": [key...]} per
commit) and <outdir>/blobs/<sha>. Files above max_file_bytes (default 8 MiB)
are skipped. The repository is only read."""
import json, os, subprocess, sys

repo, rng, out = sys.argv[1], sys.argv[2], sys.argv[3]
limit = int(sys.argv[4]) if len(sys.argv) > 4 else 8 << 20
os.makedirs(os.path.join(out, "blobs"), exist_ok=True)
git = lambda *a: subprocess.run(["git", "-C", repo, *a], check=True, capture_output=True).stdout
revs = git("rev-list", "--first-parent", "--reverse", rng).decode().split()
with open(os.path.join(out, "ops.jsonl"), "w") as f:
    for i, rev in enumerate(revs):
        args = ["diff-tree", "-r", "--no-renames", "--no-commit-id", "-z", rev + "^", rev] if i or True else []
        raw = git(*args).split(b"\0")
        put, dele = [], []
        j = 0
        while j + 1 < len(raw):
            meta, path = raw[j].decode(), raw[j + 1].decode()
            j += 2
            _, _, _, sha, st = meta.lstrip(":").split()
            if st == "D":
                dele.append(path)
                continue
            size = int(git("cat-file", "-s", sha))
            if size > limit:
                continue
            bp = os.path.join(out, "blobs", sha)
            if not os.path.exists(bp):
                with open(bp, "wb") as b:
                    b.write(git("cat-file", "blob", sha))
            put.append([path, bp])
        f.write(json.dumps({"rev": rev, "put": put, "del": dele}) + "\n")
print(len(revs), "commits")
