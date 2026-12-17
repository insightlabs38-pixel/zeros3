#!/usr/bin/env python3
"""Verify signed/paced labels and compare matching rounds, without throughput inference."""
from collections import defaultdict
import hashlib
import json
from pathlib import Path
import re
from statistics import median
import sys


def load(root, lane):
    p = root / "raw" / f"{lane}.log"
    raw = p.read_bytes()
    marker = p.with_name(p.name + f".{lane}.sha256").read_text()
    m = re.fullmatch(r"[0-9a-f]{64} ([0-9a-f]{64})\n?", marker)
    if not m or hashlib.sha256(raw).hexdigest() != m.group(1):
        raise ValueError(f"{lane}: digest mismatch")
    s = raw.decode()
    if "--- PASS: TestMA4640PacedParity " not in s:
        raise ValueError(f"{lane}: test did not pass")
    d = defaultdict(dict)
    transfer = {}
    pattern = (r"MA4640 shape=(cohort|scatter) profile=([\w-]+) round=(\d+) "
               r"gap=(-?\d+) gets=(\d+) bytes=(\d+) proofs=(\d+) wall_us=(\d+)")
    for shape, profile, r, gap, gets, nbytes, proofs, us in re.findall(pattern, s):
        r, gap, gets, nbytes, proofs, us = map(int, (r, gap, gets, nbytes, proofs, us))
        key = (shape, profile, gap)
        if proofs != 12 or r in d[key] or key in transfer and transfer[key] != (gets, nbytes):
            raise ValueError(f"{lane}: duplicate or inconsistent signed proof row")
        d[key][r] = us
        transfer[key] = (gets, nbytes)
    expected = {(shape, profile, gap)
                for shape in ("cohort", "scatter")
                for profile in ("near-fast", "near-bound", "far-fast", "far-bound")
                for gap in (-1, 0, 1048576)}
    if set(d) != expected or any(set(rows) != {0, 1, 2} for rows in d.values()):
        raise ValueError(f"{lane}: incomplete paced proof set")
    out = []
    for (shape, profile, gap), rounds in sorted(d.items()):
        base = d[(shape, profile, -1)]
        gets, nbytes = transfer[(shape, profile, gap)]
        out.append(dict(shape=shape, profile=profile, gap=gap, gets=gets, bytes=nbytes,
                        raw_us=[rounds[i] for i in range(3)],
                        median_us=int(median(rounds.values())),
                        faster_than_separate=sum(x < base[i] for i, x in rounds.items())))
    return out, transfer


def summary(root):
    if (root / "run.exit").read_text().strip() != "0":
        raise ValueError("stage does not have a success marker")
    focus, af = load(root, "focus")
    race, bf = load(root, "race")
    if af != bf:
        raise ValueError("normal/race differed in native proof bytes or request counts")
    return dict(focus=focus, race=race, measure="deliberately paced signed loopback only")


if __name__ == "__main__":
    print(json.dumps(summary(Path(sys.argv[1]) if len(sys.argv) > 1 else Path(__file__).parent),
                     indent=2, sort_keys=True))
