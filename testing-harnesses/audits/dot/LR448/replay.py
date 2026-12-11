"""Reprice exact MA1194 counters; no new downloader or latency measurement."""
import collections
import re
import sys

metrics = ("gets", "get_bytes", "disk_writes")
by_key = collections.defaultdict(dict)
for line in open(sys.argv[1]):
    x = dict(re.findall(r"(\w+)=([\w-]+)", line))
    if x.get("phase") in ("active-scan", "return", "repeat-return"):
        key = tuple(x[k] for k in ("family", "cap", "variant", "scan"))
        if x["phase"] in by_key[key]:
            raise ValueError(("duplicate", key, x["phase"]))
        by_key[key][x["phase"]] = tuple(int(x[m]) for m in metrics)
assert len(by_key) == 48 and all(len(x) == 3 for x in by_key.values())

print("family cap branch return_pattern delta_GET delta_wire_B delta_slot_writes")
for key in sorted(by_key):
    family,cap,mode,pattern=key
    if mode=="0":
        continue
    a=by_key[key];b=by_key[family,cap,"0",pattern]
    diff=tuple(sum(a[p][i]-b[p][i] for p in a) for i in range(len(metrics)))
    print(family,cap,mode,pattern,*diff)
