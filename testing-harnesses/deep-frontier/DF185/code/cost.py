#!/usr/bin/env python3
"""Wall, CPU and peak memory of full reports, arms interleaved. usage: cost.py PIN NEW ROUNDS STORE...
Arms: the pin's `stats` twice (A/A), the candidate's `stats`, and its `usage`. Medians."""
import json, os, statistics as st, sys, time
PIN, NEW, R = sys.argv[1], sys.argv[2], int(sys.argv[3])
ARMS = [("pin stats", PIN, "stats"), ("pin stats again", PIN, "stats"), ("new stats", NEW, "stats"), ("usage", NEW, "usage")]
def run(exe, cmd, s):
    r, w = os.pipe(); t = time.time(); pid = os.fork()
    if pid == 0:
        os.dup2(os.open("/dev/null", os.O_WRONLY), 1)
        os.execv(exe, [exe, cmd, "-store", s, "-json"])
    _, code, ru = os.wait4(pid, 0)
    assert code == 0, (exe, cmd, s, code)
    return time.time() - t, ru.ru_utime + ru.ru_stime, ru.ru_maxrss / 1024
for s in sys.argv[4:]:
    got = {a[0]: [] for a in ARMS}
    for i in range(R):
        for a in ARMS[i % 4:] + ARMS[:i % 4]:
            got[a[0]].append(run(a[1], a[2], s))
    for name, v in got.items():
        m = [st.median(x) for x in zip(*v)]
        print(f"{os.path.basename(s):10} {name:16} wall {m[0]*1000:7.0f} ms  cpu {m[1]*1000:7.0f} ms  peak {m[2]:6.0f} MB", flush=True)
