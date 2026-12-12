"""Whole-object page geometry only, not an origin timing model."""
import argparse
import collections
import itertools
import json
import re

P = 16 << 10
G = 256 << 10

def merge(spans, gap):
    result = []
    for lo, hi in sorted(spans):
        if result and lo <= result[-1][1] + gap:
            result[-1][1] = max(result[-1][1], hi)
        else:
            result.append([lo, hi])
    return result

def trace(lines):
    cohorts = {}
    row = None
    for line in lines:
        if "=== RUN" in line and "/" in line:
            name = line.strip().rsplit("/", 1)[-1]
            row = cohorts.setdefault(name, ({}, {}))
        m = re.search(r"\bMA2214 (pack|span)\b(.*)$", line)
        if not m or row is None:
            continue
        fields = dict(re.findall(r"(\w+)=([^\s]+)", m[2]))
        groups, reads = row
        k = fields["key"]
        if m[1] == "pack":
            groups.setdefault(k, []).append((fields["id"], int(fields["offset"]), int(fields["size"])))
        else:
            readings = reads.setdefault(fields["read"], {})
            readings.setdefault(k, {}).setdefault(fields["id"], []).append((int(fields["lo"]), int(fields["hi"])))
    return cohorts

def scores(orders, by_pack, bridge):
    pos, pages = 0, []
    for name, _, size in orders:
        for lo, hi in merge(by_pack.get(name, []), G):
            if not (0 <= lo < hi <= size):
                raise ValueError("invalid whole-record interval")
            pages.append(((pos + lo) // P * P, (pos + hi + P - 1) // P * P))
        pos += size
    combined = merge(pages, bridge)
    return [len(combined), sum(b-a for a,b in combined)]

def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("log")
    args = parser.parse_args()
    with open(args.log, encoding="utf-8") as src:
        z = trace(src)
    for cohort, (groups, reads) in sorted(z.items()):
        readnames = sorted(reads)
        for k, members in sorted(groups.items()):
            if not (2 <= len(members) <= 8):
                continue
            stock = sorted(members, key=lambda s: s[1])
            pos = 0
            for _, off, size in stock:
                if off != pos:
                    raise ValueError("bundle members are not consecutive")
                pos += size
            for bridge in (0, P):
                stock_cost = [scores(stock, reads[n].get(k, {}), bridge) for n in readnames]
                variants = []
                for order in itertools.permutations(stock):
                    per = [scores(order, reads[n].get(k, {}), bridge) for n in readnames]
                    t = (sum(a for a, _ in per), sum(b for _, b in per))
                    variants.append((t, order, per))
                best = min(variants, key=lambda x: (x[0], x[1] != tuple(stock)))
                print(json.dumps({
                    "cohort": cohort, "key": k, "bridge": bridge, "read_order": readnames,
                    "orders": len(variants), "stock_runs_bytes": stock_cost,
                     "best_runs_bytes": best[2],
                    "other_order_runs_bytes": [v[2] for v in variants if v[1] != tuple(stock)],
                    "orders_tied": sum(v[2] == stock_cost for v in variants),
                }, sort_keys=True))

if __name__ == "__main__":
    main()
