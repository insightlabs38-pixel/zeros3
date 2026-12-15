#!/usr/bin/env python3
# drive.py PLAN: run (cell, arm, tag) triples in order through run1.sh and analyze each.
# PLAN lines: "cell arm tag [extra-env]"; already-finished runs (metrics.json present) are skipped.
import os, subprocess, sys, json
sys.path.insert(0, os.path.dirname(__file__))
from cells import CELLS, ARMS
BIN = os.environ.get("BIN", "/home/user/f35/bin/zeros3.labP")
OUT = "/home/user/f35/work/scored"
for line in open(sys.argv[1]):
    f = line.split()
    if not f or f[0].startswith("#"):
        continue
    cell, arm, tag = f[:3]
    extra = " ".join(f[3:])
    name = f"{cell}_{arm}_{tag}"
    rd = f"{OUT}/{name}"
    if os.path.exists(rd + "/metrics.json"):
        continue
    c = CELLS[cell]
    env = dict(os.environ)
    env.update(NAME=name, FIX=c.get("FIX", "/home/user/f35/fix/F1"), BIN=BIN, BG=c.get("BG", "none"),
               RATE=str(c["RATE"]), DUR="20", MIX=c["MIX"], SEED=str(c.get("SEED", 1)), LGX=c.get("LGX", ""),
               SRVENV=" ".join(x for x in [c.get("DEV", ""), ARMS[arm], extra] if x), RUNROOT=OUT)
    for attempt in range(int(os.environ.get("MAXTRY", "4"))):  # post-freeze fix 2: up to 4 tries, void files kept outside the run dir
        subprocess.run(["/home/user/f35/work/code/run1.sh"], env=env, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
        r = subprocess.run(["/home/user/f35/work/code/analyze.py", rd], capture_output=True, text=True)
        m = json.load(open(rd + "/metrics.json")) if os.path.exists(rd + "/metrics.json") else {}
        if m and m.get("client_lag_p99", 99) < 15:
            break
        print(f"{name}: void (client lag {m.get('client_lag_p99')}), repeating", flush=True)
        if os.path.exists(rd + "/metrics.json"):
            os.makedirs(OUT + "/_void", exist_ok=True)
            os.rename(rd + "/metrics.json", OUT + f"/_void/{name}.{attempt}.json")
    print(r.stdout.strip(), flush=True)
