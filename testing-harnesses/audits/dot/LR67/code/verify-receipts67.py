"""Cross-screen checks for deterministic storage geometry and confirmed replays."""
import argparse
from collections import defaultdict
from pathlib import Path

p = argparse.ArgumentParser(description=__doc__)
p.add_argument("logs", nargs="+", type=Path)
a = p.parse_args()
checks = {}
receipt = defaultdict(int)
for f in a.logs:
    raw = f.read_text(encoding="utf-8")
    if not raw.rstrip().endswith("\nPASS") or "--- PASS: TestLR67Archive" not in raw:
        raise SystemExit(f"did not pass archive qualification: {f}")
    modes = set()
    for l in raw.splitlines():
        if ": price67" not in l:
            continue
        fields = l.split(": price67", 1)[1].replace("\\t", "\t").strip().split("\t")
        assert len(fields) == 19, fields
        family, mode, cap = fields[:3]
        n = list(map(int, fields[3:]))
        key = (family, mode, cap)
        if key in modes:
            raise SystemExit(f"duplicate row in {f}: {key}")
        modes.add(key)
        # Archive counts and storage, plus sampled cold fetched/inflated B.
        # Do not require equality of CPU, wall or full replay/cache counters.
        geometry = n[:7] + n[10:12]
        if key in checks:
            if geometry != checks[key]:
                raise SystemExit(f"storage geometry differs across runs for {key}")
            receipt["repeated_geometry_rows"] += 1
        checks[key] = geometry
        receipt["successful_configuration_rows"] += 1
        receipt["native_version_replays"] += n[0]
        if f.name != "archive-screen.log":
            receipt["latest_only_reassembled_and_replayed"] += 1
    print(f.name, len(modes), sep="\t")
for k, v in receipt.items():
    print(k, v, sep="\t")
