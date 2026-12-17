#!/usr/bin/env python3
"""Collapse duplicated controls and report nondominated physical replacement plans."""
import hashlib
import json
from pathlib import Path
import re
import sys


def load(root, lane):
    log = root / "raw" / f"{lane}.log"
    data = log.read_bytes()
    marker = log.with_name(log.name + f".{lane}.sha256").read_text()
    m = re.fullmatch(r"[0-9a-f]{64} ([0-9a-f]{64})\n?", marker)
    if not m or m.group(1) != hashlib.sha256(data).hexdigest():
        raise ValueError(f"{lane}: invalid matched receipt")
    s = data.decode()
    if "--- PASS: TestMA4630Ext4BoundedReplacement " not in s:
        raise ValueError(f"{lane}: focused pass missing")
    keys = ("width", "live", "loose", "initial", "peak", "extra", "final", "logical_write", "outputs")
    pattern = r"MA4630 shape=(\w+) " + " ".join(f"{k}=(\\d+)" for k in keys)
    shapes = {}
    for shape, *values in re.findall(pattern, s):
        row = dict(zip(keys, map(int, values)))
        old = shapes.setdefault(shape, {})
        if row["width"] in old or row["peak"] != row["initial"] + row["extra"]:
            raise ValueError(f"{lane}: duplicate row or invalid peak accounting")
        old[row["width"]] = row
    if set(shapes) != {"clustered16", "clustered256", "scattered16", "scattered256"} or any(
            set(rows) != {1, 2, 4, 8, 16} for rows in shapes.values()):
        raise ValueError(f"{lane}: incomplete native observations")
    return shapes


def summarize(root):
    if (root / "run.exit").read_text().strip() != "0":
        raise ValueError("native stage not sealed")
    if (root / "raw" / "storage-fstype.txt").read_text().strip() != "ext4":
        raise ValueError("missing ext4 witness")
    a, b = load(root, "focus"), load(root, "race")
    if a != b:
        raise ValueError("normal/race differed in exact physical geometry")
    out = {}
    for shape, rows in a.items():
        no_op = dict(rows[1], width=0, peak=rows[1]["initial"], final=rows[1]["initial"],
                     extra=0, logical_write=0, outputs=rows[1]["initial"] // 24576)
        if no_op["initial"] % 24576:
            raise ValueError("initial pack calibration changed")
        unique = {}
        for row in (no_op, *rows.values()):
            coord = tuple(row[k] for k in ("extra", "final", "logical_write", "outputs"))
            unique.setdefault(coord, row)
        out[shape] = dict(frontier=[
            v for x, v in unique.items()
            if not any(x != y and all(a <= b for a,b in zip(y,x)) for y in unique)
        ], units="regular-file blocks and exact logical output only")
    return out


if __name__ == "__main__":
    print(json.dumps(summarize(Path(sys.argv[1]) if len(sys.argv) > 1 else Path(__file__).parent),
                     sort_keys=True, indent=2))
