"""Summarize measured encoded bytes and a modeled cold-anchor cost separately."""
import json
from pathlib import Path
from statistics import median

rows=json.loads(Path(__file__).with_name("samples.json").read_text())

def base(r):
    return min(r["bytes"]["raw"], r["bytes"]["independent"])

def delta(r):
    return min(r["bytes"][k] for k in ("xor","ulp","split","split-e1","split-e4","split-e16"))

def split(r):
    return min(r["bytes"][k] for k in ("split-e1","split-e4","split-e16"))

for family in sorted({r["family"] for r in rows}):
    for gap in ("near","wide","unrelated"):
        for f in (4096,16384,65536):
            rs=[r for r in rows if (r["family"],r["pair"],r["frame"])==(family,gap,f)]
            b=sum(base(r) for r in rs)
            basic=sum(min(base(r),r["bytes"]["xor"],r["bytes"]["ulp"],r["bytes"]["split"]) for r in rs)
            d=sum(min(base(r),delta(r)) for r in rs)
            saved=[(base(r)-delta(r),r["authenticated_anchor_bytes"]) for r in rs if delta(r)<base(r)]
            anchor=sum(a for _,a in saved)
            h=[1-s/a for s,a in saved]
            print(f"{family:7} {gap:9} {f:5}: standalone {b:7} best delta+fallback {d:7}"
                  f" (unconditioned alternatives {basic:7}); exp wins {sum(split(r)<r['bytes']['split'] for r in rs)}/{len(rs)};"
                  f" cold guarded {d+anchor:7}; break-even hit {f'{min(h):.1%}–{max(h):.1%}' if h else 'n/a'};"
                  f" exact words {sum(r['exact_words'] for r in rs)}")
