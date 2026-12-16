#!/usr/bin/env python3
"""Summarize DF118LAB JSON lines; apply illustrative modeled prices (not bills)."""
import json, sys
# price shapes (currency units): storage/GB-month, read-back/GB, GET-class/1000, PUT-class/1000
PRICES = {"standard": (0.023, 0.0, 0.0004, 0.005), "archive": (0.004, 0.03, 0.01, 0.02)}
for line in open(sys.argv[1]):
    if not line.startswith("{"):
        continue
    d = json.loads(line)
    row = [d.get("prices") or "fixed", "hold=" + d["hold"], "step=" + d["step"], "obj=%d" % d["objects"],
           "put=%d" % (d["puts"] + d["posts"]), "get+head=%d" % (d["gets"] + d["heads"]),
           "getMB=%.1f" % (d["get_bytes"] / 1e6), "del=%d" % d["deletes"],
           "remGBh=%.3f" % (d["remote_byte_hours"] / 1e9), "locGBh=%.3f" % (d["local_cold_byte_hours"] / 1e9),
           "maxlocMB=%.1f" % (d["max_local_cold_bytes"] / 1e6), "deadKB=%d" % (d["dead_member_bytes"] // 1000)]
    for name, (st, rd, g, p) in PRICES.items():
        cost = d["remote_byte_hours"] / 1e9 / 730 * st + d["get_bytes"] / 1e9 * rd + (d["gets"] + d["heads"]) / 1000 * g + (d["puts"] + d["posts"] + d["lists"]) / 1000 * p
        row.append("%s=%.2e" % (name, cost))
    print(" ".join(row))
