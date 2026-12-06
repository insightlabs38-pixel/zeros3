"""Per-cell medians for native Go receipts. Usage: python3 summarize.py raw.log ..."""
import collections, pathlib, statistics, sys

for name in sys.argv[1:]:
    cells = collections.defaultdict(list)
    for line in pathlib.Path(name).read_text().splitlines():
        if line.startswith(("LR125 ", "MA188 ")):
            m = dict(piece.split("=", 1) for piece in line.split()[1:] if "=" in piece)
            cells[m.get("mode", m.get("variant"))].append(m)
    if not cells:
        continue
    print(pathlib.Path(name).name)
    for mode, runs in sorted(cells.items()):
        def med(key): return statistics.median(int(r[key]) for r in runs)
        print(f"  {mode:>9}  n={len(runs):>2}  ms {med('ns')/1e6:8.3f}  MiB {med('alloc')/1024**2:8.4f}",
              f"physical {med('phys'):>10.0f}" if "phys" in runs[0] else "")
