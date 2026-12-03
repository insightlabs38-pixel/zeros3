#!/usr/bin/env python3
"""F9: is the LZRC vs liblzma gap match finding or parse? liblzma (raw LZMA1, lc3 lp0 pb2, same 64 KiB fixed blocks,
min rule) with LZRC's match-finder settings (hash chain hc4, depth 16, nice 48) and variants.
usage: python3 -I lzma_config_probe.py CORPUS OUT.jsonl name..."""
import json, lzma, sys, time
from pathlib import Path
corpus, out = Path(sys.argv[1]), Path(sys.argv[2])
CFG = {"hc4-d16-n48": dict(mf=lzma.MF_HC4, depth=16, nice_len=48),
       "bt4-d16-n48": dict(mf=lzma.MF_BT4, depth=16, nice_len=48),
       "hc4-d256-n273": dict(mf=lzma.MF_HC4, depth=256, nice_len=273),
       "hc4-d16-n48-fast": dict(mf=lzma.MF_HC4, depth=16, nice_len=48, mode=lzma.MODE_FAST)}
with out.open("a") as w:
    for name in sys.argv[3:]:
        data = (corpus / name).read_bytes()
        for c, kw in CFG.items():
            f = [dict(id=lzma.FILTER_LZMA1, preset=6, lc=3, lp=0, pb=2, **kw)]
            t0 = time.process_time()
            s = 0
            for i in range(0, len(data), 65536):
                b = data[i:i + 65536]
                s += min(len(lzma.compress(b, format=lzma.FORMAT_RAW, filters=f)), len(b))
            w.write(json.dumps({"object": name, "cfg": c, "stored": s, "cpu_s": round(time.process_time() - t0, 2)}) + "\n")
            w.flush()
            print(name, c, s, flush=True)
