#!/usr/bin/env python3
"""dedup_rerun.py OLD.jsonl NEW.jsonl OPSDIR OUTDIR: a rerun that reused an earlier run's
lane tags appends to the same proxy label and loadgen ops file. Subtract the earlier
run's GETs/bytes per tag and keep only the rerun's operations (the tail of each ops file
after the earlier run's count), writing OUTDIR/NEW.jsonl and OUTDIR/<tag>.ops.jsonl."""
import json, os, sys
old = {}
for l in open(sys.argv[1]):
    try: d = json.loads(l); old[d["tag"]] = d
    except ValueError: pass
od, out = sys.argv[3], sys.argv[4]; os.makedirs(out, exist_ok=True)
with open(os.path.join(out, os.path.basename(sys.argv[2])), "w") as w:
    for l in open(sys.argv[2]):
        try: d = json.loads(l)
        except ValueError: continue
        o = old.get(d["tag"])
        if o:
            for k in ("gets", "get_bytes"): d[k] = d[k] - o.get(k, 0)
        p = os.path.join(od, d["tag"] + ".ops.jsonl")
        if os.path.exists(p):
            lines = open(p).read().splitlines()
            skip = (int(o.get("ops", 0)) + int(o.get("bg-whole_ops", 0))) if o else 0
            open(os.path.join(out, d["tag"] + ".ops.jsonl"), "w").write("\n".join(lines[skip:]) + "\n")
        w.write(json.dumps(d) + "\n")
