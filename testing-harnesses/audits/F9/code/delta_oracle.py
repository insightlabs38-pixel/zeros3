#!/usr/bin/env python3
"""F9 delta oracles for one version family, on the engine's own base choices.
usage: python3 -I delta_oracle.py DIR INSPECTOR.jsonl DUMPDIR OUT.jsonl
For every delta record r (target T, base B) from the inspector receipt:
  cond_lzma9e   size(lzma(B||T)) - size(lzma(B)), raw LZMA2 9e, dict >= |B|+|T| (conditional, not random-access)
  prog_lzma9e   the record's frame programs joined, raw LZMA2 9e (bound for a stronger program coder)
  res/lit/head_lzma9e  each section stream alone
For every pin: lzma9e of the whole object (solid) and of independent 64 KiB blocks (LZMA1 lc3 lp0 pb2)."""
import json, lzma, sys, time
from pathlib import Path
d, insp, dump, out = map(Path, sys.argv[1:5])

def l2(b):
    if not b: return 0
    ds = max(1 << 20, 1 << (len(b) - 1).bit_length())
    return len(lzma.compress(b, format=lzma.FORMAT_RAW, filters=[{"id": lzma.FILTER_LZMA2, "preset": 9 | lzma.PRESET_EXTREME, "dict_size": min(ds, 1 << 30)}]))

def l1blocks(b, preset=9 | lzma.PRESET_EXTREME):
    f = [{"id": lzma.FILTER_LZMA1, "preset": preset, "lc": 3, "lp": 0, "pb": 2}]
    s = 0
    for i in range(0, len(b), 64 << 10):
        x = b[i:i + (64 << 10)]
        s += min(len(lzma.compress(x, format=lzma.FORMAT_RAW, filters=f)), len(x))
    return s

with out.open("w") as w:
    for l in insp.open():
        r = json.loads(l)
        t0 = time.process_time()
        T = (d / r["target"]).read_bytes()
        row = {"target": r["target"], "form": r["form"], "bases": r["bases"]}
        if r["form"] == 3:
            B = b"".join((d / b).read_bytes() for b in r["bases"])
            row["cond_lzma9e"] = l2(B + T) - l2(B)
            for k in ["prog", "res", "lit", "head"]:
                p = dump / (r["target"] + "." + k)
                row[k + "_lzma9e"] = l2(p.read_bytes()) if p.exists() else None
        else:
            row["solid_lzma9e"] = l2(T)
            row["blocks64_lzma1_9e"] = l1blocks(T)
        row["cpu_s"] = round(time.process_time() - t0, 2)
        w.write(json.dumps(row) + "\n"); w.flush(); print(row, flush=True)
