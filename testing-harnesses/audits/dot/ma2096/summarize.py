import collections
import re
import statistics
import sys
rows = collections.defaultdict(dict)
for line in open(sys.argv[1]):
    if "MA2096 row " not in line:
        continue
    values = dict(re.findall(r"(\w+)=([a-z]+|\d+)", line))
    key = int(values["pieces"]), int(values["pair"])
    arm = values["candidate"]
    assert arm not in rows[key]
    assert values["hits"] == values["signed"] == "18"
    rows[key][arm] = values
assert len(rows) == 25
print("pieces pairs signed alloc_ratio alloc_wins cpu_ratio cpu_wins wall_ratio wall_wins")
for pieces in sorted({p for p, _ in rows}):
    pairs = [a for (p, _), a in rows.items() if p == pieces]
    print(pieces, len(pairs), len(pairs)*36, end="")
    for metric in ["alloc", "cpu", "wall"]:
        ratios = [int(a["true"][metric])/int(a["false"][metric]) for a in pairs]
        print(f" {statistics.median(ratios):.4f} {sum(x<1 for x in ratios)}", end="")
    print()
