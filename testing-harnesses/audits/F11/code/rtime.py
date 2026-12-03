#!/usr/bin/env python3
"""rtime.py OUT.json -- CMD...: run CMD, record wall, children user/sys CPU, max RSS, exit code."""
import json, os, resource, subprocess, sys, time
out = sys.argv[1]; cmd = sys.argv[3:]
t0 = time.time(); p = subprocess.run(cmd); w = time.time() - t0
r = resource.getrusage(resource.RUSAGE_CHILDREN)
rec = {"cmd": cmd, "rc": p.returncode, "wall_s": round(w, 3), "user_s": round(r.ru_utime, 3), "sys_s": round(r.ru_stime, 3),
       "maxrss_mib": round(r.ru_maxrss / 1024, 1), "start_utc": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime(t0))}
with open(out, "a") as f: f.write(json.dumps(rec) + "\n")
print(json.dumps(rec), file=sys.stderr); sys.exit(p.returncode)
