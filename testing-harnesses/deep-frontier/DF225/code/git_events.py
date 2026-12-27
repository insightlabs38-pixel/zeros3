#!/usr/bin/env python3
# Events from a Git history: one JSON line per file a commit changed, in the order `git log --reverse` gives for each
# range in turn. Ranges that overlap repeat commits (as a producer that sends again), and topological order puts author
# times out of order (late records). Usage: git_events.py REPO RANGE... > events.jsonl
import json, subprocess, sys
repo, ranges = sys.argv[1], sys.argv[2:]
out = sys.stdout
for rg in ranges:
    p = subprocess.run(["git", "-C", repo, "log", "--reverse", "--numstat", "--no-renames", "--format=C %H %at", rg],
                       capture_output=True, text=True, check=True)
    commit = at = None
    for line in p.stdout.splitlines():
        if line.startswith("C "):
            _, commit, at = line.split()
            continue
        if not line.strip():
            continue
        add, dele, path = line.split("\t", 2)
        rec = {"t": int(at) * 1_000_000, "k": path, "dir": path.split("/")[0], "v": add if add != "-" else "binary",
               "d": dele, "id": commit[:12] + ":" + path}
        out.write(json.dumps(rec, separators=(",", ":")) + "\n")
