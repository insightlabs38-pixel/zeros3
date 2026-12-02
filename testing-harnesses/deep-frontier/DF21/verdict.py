#!/usr/bin/env python3
"""Evaluate the frozen DF21 held-out rules (FROZEN.md).

usage: verdict.py DIR   (DIR holds conf-{B,I,C,D3}.jsonl and *.receipts.jsonl)
"""
import json
import os
import sys


def lanes(path):
    out = {}
    life, topo, phases = {}, {}, {}
    for line in open(path):
        row = json.loads(line)
        pol = row.get("policy")
        if row.get("kind") == "DF20_LIFECYCLE":
            life[pol] = row
        elif row.get("kind") == "DF21_TOPOLOGY":
            topo[pol] = row
        elif row.get("kind") == "DF20_PHASE":
            phases.setdefault(pol, []).append(row)
    for pol, L in life.items():
        P = phases.get(pol, [])
        last = {}
        for p in P:
            last[p["epoch"]] = p["alloc"]
        arriving = [v for _, v in sorted(last.items())][:-1]
        io = L["io"]
        out[pol] = dict(
            writes=io["write_bytes"] - io["cancelled_write_bytes"],
            alloc=L["alloc"],
            mean=sum(arriving) / len(arriving),
            bg_cpu=sum(p["cpu_ns"] for p in P if p["phase"] != "put"),
            files=topo[pol]["reads"]["whole"]["files_per_request"],
        )
    return out


def main():
    d = sys.argv[1]
    arm = {a: lanes(os.path.join(d, "conf-%s.jsonl" % a)) for a in ("B", "I", "C", "D3")}
    statuses = []
    for a in ("B", "I", "C", "D3"):
        for line in open(os.path.join(d, "conf-%s.receipts.jsonl" % a)):
            r = json.loads(line)
            statuses.append((a, r["env"].get("ZEROS3_DF20_POLICY"), r["status"]))
    rules = []

    def rule(name, value, limit):
        rules.append((name, value, limit, value <= limit))

    for pol in ("eager", "scoped"):
        B, I, C = arm["B"][pol], arm["I"][pol], arm["C"][pol]
        rule("1 writes C/B %s" % pol, C["writes"] / B["writes"], 0.90)
        rule("2 final alloc C/B %s" % pol, C["alloc"] / B["alloc"], 0.90)
        rule("3 bg CPU C/B %s" % pol, C["bg_cpu"] / B["bg_cpu"], 1.10)
        rule("4a files/whole C/B %s" % pol, C["files"] / B["files"], 1.30)
        rule("4b files/whole C/I %s" % pol, C["files"] / I["files"], 1.00)
        rule("5a writes C/I %s" % pol, C["writes"] / I["writes"], 1.05)
        rule("5b final alloc C/I %s" % pol, C["alloc"] / I["alloc"], 1.05)
    D3, deferred, eager = arm["D3"]["settle"], arm["C"]["deferred"], arm["C"]["eager"]
    rule("6a mean alloc settle-D3/deferred", D3["mean"] / deferred["mean"], 0.85)
    rule("6b bg CPU settle-D3/eager", D3["bg_cpu"] / eager["bg_cpu"], 0.50)
    ok7 = all(s == "PASS" for _, _, s in statuses) and len(statuses) == 8
    for name, value, limit, ok in rules:
        print("%-34s %6.3f  <= %.2f  %s" % (name, value, limit, "PASS" if ok else "FAIL"))
    print("%-34s %s  %s" % ("7 exactness (8 lanes PASS)", statuses, "PASS" if ok7 else "FAIL"))
    print("\nraw:")
    for a in arm:
        for pol, v in sorted(arm[a].items()):
            print("  %-3s %-9s writes %10d  alloc %9d  mean %11.0f  bg_cpu_s %7.1f  files/whole %.2f" % (
                a, pol, v["writes"], v["alloc"], v["mean"], v["bg_cpu"] / 1e9, v["files"]))
    failed = sum(not ok for *_, ok in rules) + (not ok7)
    print("\n%d of %d rule checks passed" % (len(rules) + 1 - failed, len(rules) + 1))


if __name__ == "__main__":
    main()
