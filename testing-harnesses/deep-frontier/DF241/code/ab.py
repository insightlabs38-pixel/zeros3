#!/usr/bin/env python3
"""Same-host interleaved A/A and A/B of scans that carry root ages (DF241): the pin's binary and the candidate's on one store of
60,000 objects and 20,000 retained versions without transition rules (s0), and the candidate on the same store with them (s1).
usage: ab.py PIN_BIN CAND_BIN S0 S1 ROUNDS OUT.jsonl"""
import json, statistics, subprocess, sys, time, resource
pin, cand, s0, s1, rounds, out = sys.argv[1:7]
cases = [("pin", pin, s0), ("cand", cand, s0), ("pin2", pin, s0), ("cand-rules", cand, s1)]  # pin2: A/A
cmds = {"rebalance": ["tier", "rebalance"], "gc": ["gc"]}
res = {}
with open(out, "w") as fh:
    for r in range(int(rounds)):
        for op, args in cmds.items():
            for name, b, st in (cases if r % 2 == 0 else cases[::-1]):
                before = resource.getrusage(resource.RUSAGE_CHILDREN)
                t0 = time.monotonic()
                subprocess.run([b] + args + ["-store", st], check=True, capture_output=True)
                wall = time.monotonic() - t0
                after = resource.getrusage(resource.RUSAGE_CHILDREN)
                rec = {"round": r, "op": op, "case": name, "wall_s": round(wall, 4), "cpu_s": round(after.ru_utime + after.ru_stime - before.ru_utime - before.ru_stime, 4),
                       "maxrss_kib": after.ru_maxrss}
                fh.write(json.dumps(rec) + "\n")
                res.setdefault((op, name), []).append(wall)
for (op, name), w in sorted(res.items()):
    print(f"{op:10} {name:11} median {statistics.median(w):.3f} s  min {min(w):.3f}  max {max(w):.3f}  n={len(w)}")
