"""Summarize independent build/order labels; inputs are extracted receipts."""
import collections, pathlib, statistics, sys
total = collections.Counter()
for path in map(pathlib.Path, sys.argv[1:]):
    cells = collections.defaultdict(list)
    for line in path.read_text().splitlines():
        if not line.startswith(("LR128 ", "MA191 ")):
            continue
        m = dict(part.split("=", 1) for part in line.split()[1:])
        cells[m["variant"]].append(m)
        if line.startswith("LR128 "):
            total["windows"] += 1
            total["verified"] += int(m["n"])
            total["reads"] += int(m["reads"])
    if not cells:
        continue
    print(path.name)
    for k, v in sorted(cells.items()):
        metrics = [("ns", 1e6), ("alloc", 2**20), ("put95", 1e6),
                   ("put99", 1e6), ("get99", 1e6), ("rolls", 1)]
        print(f"  {k} n={len(v)}", " ".join(f"{x}={statistics.median(int(m[x]) for m in v)/u:.3f}"
               for x, u in metrics if x in v[0]))
print(dict(total))
