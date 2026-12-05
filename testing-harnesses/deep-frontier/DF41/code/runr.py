#!/usr/bin/env python3
"""Run a command, append its children rusage (user+sys CPU, max RSS) and wall to OUT as JSON with LABEL.
usage: runr.py OUT LABEL -- cmd args..."""
import json, resource, subprocess, sys, time
out, label = sys.argv[1], sys.argv[2]
cmd = sys.argv[sys.argv.index("--") + 1:]
t0 = time.perf_counter(); p = subprocess.run(cmd); w = time.perf_counter() - t0
r = resource.getrusage(resource.RUSAGE_CHILDREN)
with open(out, "a") as f:
    f.write(json.dumps({"label": label, "rc": p.returncode, "wall_s": w, "cpu_s": r.ru_utime + r.ru_stime, "maxrss_kb": r.ru_maxrss}) + "\n")
sys.exit(p.returncode)
