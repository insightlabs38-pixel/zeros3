#!/usr/bin/env python3
"""DF43 lab runner: run one test-binary invocation, record child CPU (user+sys), peak RSS (ru_maxrss) and the
DF39P phase lines. usage: run1.py OUT.json BINARY SPEC [extra env k=v ...]"""
import json, os, re, subprocess, sys, time
out, binary, spec = sys.argv[1:4]
env = dict(os.environ, ZEROS3_DF39_PROFILE=spec)
for kv in sys.argv[4:]:
    k, v = kv.split("=", 1); env[k] = v
for k in [k for k in env if k.startswith("AWS_")]:
    del env[k]
t0 = time.time()
p = subprocess.Popen([binary, "-test.run", "^TestDF39IntegratedProfile$", "-test.v", "-test.count=1"],
                     stdout=subprocess.PIPE, stderr=subprocess.STDOUT, env=env)
data = p.stdout.read().decode(errors="replace")
_, status, ru = os.wait4(p.pid, 0)
r = {"spec": spec, "binary": binary, "wall": time.time() - t0, "user": ru.ru_utime, "sys": ru.ru_stime,
     "maxrss_kib": ru.ru_maxrss, "ok": status == 0 and "--- PASS" in data, "phases": {}}
for m in re.finditer(r"DF39P phase=(\S+) wall_ms=([\d.]+) store_bytes=(\d+)", data):
    r["phases"][m.group(1)] = float(m.group(2)); r["store_" + m.group(1)] = int(m.group(3))
m = re.search(r"outcome=(\S+ \S+)", data); r["outcome"] = m.group(1) if m else None
m = re.search(r"peak_rss=(\d+)kB", data); r["hwm_after_opt_kib"] = int(m.group(1)) if m else None
for m in re.finditer(r"DF43S (\S+)=(\S+)", data):
    r[m.group(1)] = m.group(2)
json.dump(r, open(out, "w"))
print(json.dumps({k: r[k] for k in ("spec", "ok", "user", "sys", "maxrss_kib", "outcome")}), r["phases"].get("optimize"))
