#!/usr/bin/env python3
"""Fetch the DF20 fixtures whose source is registry.npmjs.org (typescript-js,
mime-db, caniuse) and check every wire and object SHA-256 against
testing-harnesses/deep-frontier/DF20/fixtures.tsv.

F10 note: ftp.gnu.org (grep-tar, sed-tar) is refused by this session's egress
proxy, so the F10 lanes use the npm families only. No mirror is used.

usage: fetch_npm.py SRC_TREE OUTDIR
"""
import csv, hashlib, subprocess, sys
from pathlib import Path

src, out = Path(sys.argv[1]), Path(sys.argv[2])
out.mkdir(parents=True, exist_ok=True)
rows = list(csv.DictReader(open(src / "testing-harnesses/deep-frontier/DF20/fixtures.tsv"), delimiter="\t"))
def digest(p):
    with p.open("rb") as f:
        return hashlib.file_digest(f, "sha256").hexdigest()
for r in rows:
    if not r["url"].startswith("https://registry.npmjs.org/"):
        continue
    wire, target = out / ("wire-" + r["object"]), out / r["object"]
    if not wire.exists():
        part = wire.with_suffix(".part")
        subprocess.run(["curl", "-fsSL", "--retry", "3", "--max-time", "180", r["url"], "-o", part], check=True)
        part.rename(wire)
    assert r["how"].startswith("tgz:"), r["how"]
    with target.open("wb") as o:
        subprocess.run(["tar", "-xzOf", wire, r["how"][4:]], stdout=o, check=True)
    ok = digest(wire) == r["wire_sha256"] and str(target.stat().st_size) == r["object_bytes"] and digest(target) == r["object_sha256"]
    print(r["object"], r["family"], r["set"], r["object_bytes"], "OK" if ok else "MISMATCH", flush=True)
    if not ok:
        sys.exit(1)
