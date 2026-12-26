#!/usr/bin/env python3
"""summary.py ROWS.jsonl: medians over the rounds, one line per set, link and arm."""
import collections, json, statistics, sys
rows = [json.loads(l) for l in open(sys.argv[1])]
by = collections.defaultdict(lambda: collections.defaultdict(list))  # (set, mbit, arm) -> round -> rows
for r in rows:
    by[r["set"], r["mbit"], r["arm"]][r["round"]].append(r)
med = lambda xs: statistics.median(xs) if xs and None not in xs else None
fmt = lambda x, d=1, n=2: "-" if x is None else "%.*f" % (n, x / d)
print("%-7s %5s %-8s %2s | first: wall cpu srv MB | later: wall cpu srv MB | same: wall cpu MB | restore: wall cpu MB differ | store, settled MB" % ("set", "mbit", "arm", "n"))
for key in sorted(by):
    rounds = by[key].values()

    def total(steps, field):
        out = []
        for rs in rounds:
            v = [r[field] for r in rs if steps(r["step"])]
            if v:
                out.append(None if None in v else sum(v))
        return med(out)
    first, later, same, back = (lambda s: s == "0"), (lambda s: s.isdigit() and s != "0"), (lambda s: s == "same"), (lambda s: s == "restore")
    print("%-7s %5d %-8s %2d | %s %s %s %s | %s %s %s %s | %s %s %s | %s %s %s %s | %s %s" % (*key, len(rounds),
          fmt(total(first, "wall")), fmt(total(first, "cpu")), fmt(total(first, "server_cpu")), fmt(total(first, "wire"), 1e6, 1),
          fmt(total(later, "wall")), fmt(total(later, "cpu")), fmt(total(later, "server_cpu")), fmt(total(later, "wire"), 1e6, 1),
          fmt(total(same, "wall")), fmt(total(same, "cpu")), fmt(total(same, "wire"), 1e6, 3),
          fmt(total(back, "wall")), fmt(total(back, "cpu")), fmt(total(back, "wire"), 1e6, 1), fmt(total(back, "differ"), 1, 0),
          fmt(total(lambda s: s == "store", "bytes"), 1e6, 1), fmt(total(lambda s: s == "settled", "bytes"), 1e6, 1)))
for r in rows:
    if r["step"] == "generation":
        print("generation", r["set"], r["generation"], r["paths"], "paths,", r["differ"], "differ")
