#!/usr/bin/env python3
"""Tabulate lab lines; model prices. usage: sum.py FILE...  (JSON lines)

Prices in USD per GB = 1e9 bytes. standard: S3 Standard's shape, 0.023/GB-month
and 0.005 per 1000 PUT/LIST/POST as DF118 assumed them (the price page did not
serve its tables on 2026-12-24), 0.0004 per 1000 GET and free DELETE from that
page. coldline: GCS Coldline us-central1 from its price page of 2026-12-24:
0.004/GiB-month, 0.02/GiB retrieval, 0.01 and 0.02 per 1000 class B and A
operations, 90-day minimum. Illustrations, not bills."""
import json, sys
GIB = 1.073741824
P = {"standard": (0.023, 0, .0004, .005, "byte_days"), "coldline": (.004 / GIB, .02 / GIB, .01, .02, "billed_byte_days_min90")}
def cost(d, name, part=("maint", "backup")):
    st, rd, g, p, f = P[name]
    c = d[f] / 1e9 / 30.4375 * st
    for k in part:
        m = d[k]
        c += m["get_bytes"] / 1e9 * rd + (m["gets"] + m["heads"]) / 1000 * g + (m["puts"] + m["posts"] + m["lists"]) / 1000 * p
    return c
rows = [json.loads(l) for f in sys.argv[1:] for l in open(f) if l.startswith("{")]
for d in rows:
    for k in ("maint", "backup"):
        d[k] = {**dict.fromkeys(("gets", "get_bytes", "puts", "put_bytes", "heads", "posts", "lists", "deletes", "manifest_gets"), 0), **d[k]}
rows.sort(key=lambda d: (d["work"], d["backups"], d["prices"], {"pin": 0, "skip": 1, "cand": 2}[d["arm"]]))
print("| work | backups | rule | arm | GB-days | final MB | maint PUT MB | maint GET MB | maint GET/HEAD+PUT+LIST | backup GET MB | $ standard | $ coldline |")
print("|---|---|---|---|---|---|---|---|---|---|---|---|")
base = {}
for d in rows:
    k = (d["work"], d["backups"], d["prices"])
    m, b = d["maint"], d["backup"]
    c = [cost(d, n) for n in P]
    if d["arm"] == "pin":
        base[k] = (d["byte_days"], *c)
    r = lambda v, i: f" ({v / base[k][i]:.2f})" if k in base and d["arm"] != "pin" else ""
    print(f"| {k[0]} | {k[1]} | {k[2] or 'fixed'} | {d['arm']} | {d['byte_days']/1e9:.3f}{r(d['byte_days'],0)} | {d['final']/1e6:.1f} | {m['put_bytes']/1e6:.1f} | {m['get_bytes']/1e6:.1f} | "
          f"{m['gets']+m['heads']}+{m['puts']}+{m['lists']} | {b['get_bytes']/1e6:.0f} | {c[0]:.2e}{r(c[0],1)} | {c[1]:.2e}{r(c[1],2)} |")
