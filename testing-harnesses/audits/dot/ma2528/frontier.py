"""What-if: a compact source probe before fetching changed rosters."""
from csv import DictReader
from pathlib import Path
from sys import argv

rows = list(DictReader(Path(argv[1]).open()))
cohorts = {r["family"]: r for r in rows if r["mode"] == "local"}
assert len(cohorts) == 2
MiB = 1 << 20
def current(source, dest, link, rs, rd):
    if link == "shared":
        return (source + dest) / rs
    return max(source / rs, dest / rd)
def staged(source, dest, probe, non_equiv_bytes, link, rs, rd, rtt):
    observed = current(probe, dest, link, rs, rd)
    return observed + (0 if non_equiv_bytes == 0 else rtt + non_equiv_bytes / rs)

print("fixture,domain,source_mibps,dest_mibps,rtt_ms,first_profitable_hit_pct,baseline_service_ms,all_hit_service_ms")
for family, r in sorted(cohorts.items()):
    fs, ds = int(r["source_bytes"]), int(r["destination_new_bytes"])
    # Same complete identity fields as the measured destination reply plus
    # space for one hypothetical chunk-count field per item.
    estimated_probe = ds + 24 * int(argv[2]) if len(argv) > 2 else ds + 24 * 24
    for link, src, dst in [("separate",5,5),("separate",20,5),("separate",5,20),("shared",5,5)]:
        rs, rd = src * MiB, dst * MiB
        for rtt_ms in (0.5,7,25,75):
            rtt = rtt_ms / 1000
            baseline = current(fs, ds, link, rs, rd)
            outcomes = [(h, staged(fs, ds, estimated_probe, fs*(100-h)//100, link, rs, rd, rtt)) for h in range(101)]
            profitable = [(h,t) for h,t in outcomes if t < baseline]
            cut = profitable[0][0] if profitable else "none"
            # Common first phase RTT is excluded from both service values.
            print(f"{family},{link},{src},{dst},{rtt_ms},{cut},{baseline*1000:.2f},{outcomes[-1][1]*1000:.2f}")
