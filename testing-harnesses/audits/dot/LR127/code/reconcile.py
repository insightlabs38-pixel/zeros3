"""Verify frozen-policy overlap: python3 reconcile.py extracted-receipts"""
from pathlib import Path
import csv,sys

root = Path(sys.argv[1])
total = fixed = calendar = 0
for family in ("curl","libarchive","jq","lz4"):
    def read(prefix):
        d = (root / (prefix+family+".log")).read_text().splitlines()
        return list(csv.DictReader(x for x in d if x.startswith("LR127,")))
    first, mid, last = read(""), read("calendar-"), read("grace-")
    key = lambda r: tuple(r[k] for k in ("profile","target","dead","mode","delay"))
    m = {key(r):r for r in last}
    for r in first+mid:
        assert all(v == m[key(r)][k] for k,v in r.items()), (family,key(r))
    fixed += len(first)
    calendar += len(mid)
    total += len(last)
assert (fixed, calendar, total) == (384,1152,1600)
print(f"exact_fixed={fixed} exact_calendar={calendar} final_liveness_cells={total}")
