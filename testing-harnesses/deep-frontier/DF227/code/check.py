#!/usr/bin/env python3
"""check.py GITDIR COMMIT STATEDIR: a consumer's state (an exported tree) against git itself, without zeros3.
Every path that a first-parent commit up to COMMIT changed has an entry; it is live exactly when `git ls-tree` has it,
and a live entry names the newest first-parent commit that changed it (git log, newest first: not the producer's order)."""
import glob, json, os, subprocess, sys

git, commit, state = sys.argv[1:4]
live = set(subprocess.run(["git", "-C", git, "ls-tree", "-r", "-z", "--name-only", commit], check=True, capture_output=True).stdout.decode().split("\0")) - {""}
newest = {}
log = subprocess.run(["git", "-C", git, "-c", "core.quotepath=off", "log", "--first-parent", "-m", "--no-renames", "--name-only", "--format=@%H", commit], check=True, capture_output=True, text=True).stdout
c = None
for line in log.splitlines():
    if line.startswith("@"):
        c = line[1:]
    elif line and line not in newest:
        newest[line] = c
entries = {}
for f in sorted(glob.glob(os.path.join(state, "state", "*.jsonl"))):
    prev = None
    for line in open(f, encoding="utf-8"):
        e = json.loads(line)
        assert prev is None or prev < e["k"], f"{f}: keys out of order"
        prev = e["k"]
        entries[e["k"]] = e
bad = []
for path, c in newest.items():
    e = entries.get(path)
    if e is None:
        bad.append(("missing", path))
    elif (path in live) == bool(e.get("d")):
        bad.append(("live" if path in live else "deleted", path))
    elif path in live and e["v"]["commit"] != c:
        bad.append(("commit", path, e["v"]["commit"][:10], c[:10]))
extra = sorted(set(entries) - set(newest))
p = json.load(open(os.path.join(state, "progress.json")))
print(json.dumps({"paths": len(newest), "live": len(live), "entries": len(entries), "extra": len(extra), "wrong": len(bad),
                  "first_wrong": bad[:5], "counts": p["counts"], "offset": p["offset"], "ok": not bad and not extra and len(live) == p["counts"]["keys"]}))
sys.exit(0 if not bad and not extra else 1)
