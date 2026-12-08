# meas.py OUTJSON -- CMD...: run CMD, write its stdout to OUTJSON.out and a
# receipt {wall_s,user_s,sys_s,maxrss_kb,rc} to OUTJSON. Block-layer I/O is
# not attributed here (F22 methods); this is process CPU, RSS and wall.
import json, resource, subprocess, sys, time
out = sys.argv[1]; cmd = sys.argv[sys.argv.index("--") + 1:]
t = time.monotonic()
with open(out + ".out", "wb") as f:
    rc = subprocess.call(cmd, stdout=f)
wall = time.monotonic() - t
ru = resource.getrusage(resource.RUSAGE_CHILDREN)
json.dump({"wall_s": round(wall, 4), "user_s": ru.ru_utime, "sys_s": ru.ru_stime, "maxrss_kb": ru.ru_maxrss, "rc": rc, "cmd": " ".join("REDACTED" if i and cmd[i - 1].endswith("secret-key") else a for i, a in enumerate(cmd) if not a.startswith("/home/"))}, open(out, "w"))
sys.exit(rc)
