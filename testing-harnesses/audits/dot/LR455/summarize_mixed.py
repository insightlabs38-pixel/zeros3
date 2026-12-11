"""Reproduce MA1238, MA1241 and MA1244 mixed-lane tables from the raw log."""
import argparse
import re
from collections import defaultdict
from statistics import median

p = argparse.ArgumentParser()
p.add_argument("log")
p.add_argument("--pairs", type=int, required=True)
p.add_argument("--arms", type=int, required=True)
a = p.parse_args()
trials = defaultdict(dict)
for line in open(a.log, encoding="utf-8"):
    if "peer_p95=" not in line:
        continue
    row = {k: int(v) for k, v in re.findall(r"(\w+)=(\d+)", line)}
    key = row["delay"], row["peers"], row["pair"]
    assert row["mode"] not in trials[key], key
    trials[key][row["mode"]] = row
segments = {(d, p) for d, p, _ in trials}
assert segments
for delay, peers in sorted(segments):
    data = [trials[delay, peers, k] for k in range(a.pairs)]
    assert all(set(x) == set(range(a.arms)) for x in data)
    print(f"delay={delay} peer_requests={peers}")
    for key in ("peak", "get", "bytes", "peer_p50", "peer_p95", "scan_end", "settled", "gate_hits"):
        if key not in data[0][0] or key.startswith("peer_") and peers == 0:
            continue
        for arm in range(a.arms):
            baseline = [x[0][key] for x in data]
            variant = [x[arm][key] for x in data]
            ratio = [y / x for x, y in zip(baseline, variant) if x]
            if len(ratio) == a.pairs:
                paired = (f"{median(ratio):.3f} [{min(ratio):.3f}, {max(ratio):.3f}], "
                          f"{sum(r < 1 for r in ratio)}/{a.pairs} pairs smaller")
            else:
                paired = "ratio n/a when baseline is zero"
            print(f"{key:12} mode={arm} median={median(variant):.1f} paired={paired}")
