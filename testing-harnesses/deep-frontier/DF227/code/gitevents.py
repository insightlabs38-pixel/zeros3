#!/usr/bin/env python3
"""Events of a git history as JSON lines, one per path that a first-parent commit changed.
gitevents.py GITDIR FROM TO  (FROM may be '' for the root). Oldest first: the order a producer appends them.
{"key": path, "id": "commit:path", "t": author time (unix s), "op": "put"|"delete", "commit": sha, "status": A|M|D|T}"""
import json, subprocess, sys

git, lo, hi = sys.argv[1:4]
rng = f"{lo}..{hi}" if lo else hi
out = subprocess.run(["git", "-C", git, "-c", "core.quotepath=off", "log", "--first-parent", "--reverse", "-m", "--no-renames", "--name-status",
                      "--format=@%H %at", rng], check=True, capture_output=True, text=True).stdout
w = sys.stdout
commit = at = None
for line in out.splitlines():
    if line.startswith("@"):
        commit, at = line[1:].split()
        continue
    if not line.strip():
        continue
    status, path = line.split("\t", 1)
    w.write(json.dumps({"key": path, "id": f"{commit}:{path}", "t": int(at), "op": "delete" if status == "D" else "put",
                        "commit": commit, "status": status[0]}, separators=(",", ":")) + "\n")
