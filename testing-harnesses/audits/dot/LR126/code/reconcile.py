"""Verify common frozen cell results across two builds: python3 reconcile.py raw"""
import csv, pathlib, sys

root = pathlib.Path(sys.argv[1])
total = common = roots = checked = 0
for name in ("curl", "libarchive", "jq", "lz4"):
    def read(prefix):
        lines = (root / f"{prefix}{name}.log").read_text().splitlines()
        return list(csv.DictReader(x for x in lines if x.startswith("LR126,"))), lines
    first, _ = read("")
    second, rows = read("guard-")
    key = lambda r: tuple(r[k] for k in ("profile","targetKiB","deadPct","mode","price"))
    observed = {key(r): r for r in second}
    assert all(r == observed[key(r)] for r in first)
    checked += sum(int(r["checks"]) for r in second)
    roots += sum(int(row.split("exact_roots=")[1]) for row in rows if row.startswith("LR126-NATIVE "))
    total += len(second)
    common += len(first)
print(f"cells={total} common_identical={common} native_pack_checks={checked} native_root_reads={roots}")
assert (total, common, checked, roots) == (648, 504, 216, 240)
