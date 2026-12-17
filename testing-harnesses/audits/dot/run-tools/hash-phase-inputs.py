#!/usr/bin/env python3
"""Stable logical name/content digest for future audit phase keys."""
import argparse
import hashlib
import os
from pathlib import Path
import re
def encode(items):
    h = hashlib.sha256(b"zeros3-audit-phase-inputs-v1\0")
    for kind, logical, value in sorted(items):
        for part in (kind.encode(), logical.encode(), value):
            h.update(len(part).to_bytes(8, "big"))
            h.update(part)
    return h.hexdigest()
def parse(argv=None):
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("--file", action="append", default=[])
    ap.add_argument("--value", action="append", default=[])
    args=ap.parse_args(argv)
    entries = []
    seen = set()
    for kind, rows in (("file",args.file),("value",args.value)):
        for row in rows:
            name, sep, value = row.partition("=")
            if not sep or not re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9._/-]{0,180}",name) or ".." in name.split("/"):
                ap.error(f"not a logical name=value input: {row!r}")
            if (kind,name) in seen:
                ap.error(f"duplicate {kind} key {name!r}")
            seen.add((kind,name))
            if kind=="file":
                p = Path(value)
                if not p.is_file(): ap.error(f"missing input for {name}")
                with p.open("rb") as f:
                    value=hashlib.file_digest(f,"sha256").digest()
            else:
                value=os.fsencode(value)
            entries.append((kind,name,value))
    if not entries: ap.error("include at least one input")
    return encode(entries)
if __name__=="__main__":
    print(parse())
