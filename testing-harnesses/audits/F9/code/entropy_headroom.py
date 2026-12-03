#!/usr/bin/env python3
"""F9: adaptive vs semi-static literal coding headroom from DF23's LZRC parse attribution (entropy.jsonl).
usage: python3 -I entropy_headroom.py DF23/raw/entropy.jsonl OUT.tsv
For each object: LZRC coded bytes, the price of its literals (plain + matched, adaptive model at coding time) and
the keys DF23 recorded for static (semi-static, two-pass) order-0/order-1 literal codes of the same literal
sequence. headroom = (adaptive literal price - best static order-k price, without table cost) / LZRC bytes:
the most a semi-static literal coder could save on this parse (a table costs more, so this is an upper bound)."""
import json, sys
rows = [json.loads(l) for l in open(sys.argv[1])]
keys = sorted({k for r in rows for k in r if k.startswith("static")})
with open(sys.argv[2], "w") as w:
    w.write("object\tlogical\tlzrc_bytes\tadaptive_lit\t" + "\t".join(keys) + "\theadroom_pct\n")
    for r in rows:
        lit = r["lit_bytes"] + r["matched_lit_bytes"]
        best = min((r[k] for k in keys if isinstance(r.get(k), (int, float))), default=None)
        h = 100 * (lit - best) / r["lzrc_bytes"] if best is not None else None
        w.write(f'{r["object"]}\t{r["logical"]}\t{r["lzrc_bytes"]}\t{lit:.0f}\t' + "\t".join(f'{r.get(k, "")}' for k in keys) + f'\t{h:.2f}\n')
print(open(sys.argv[2]).read())
