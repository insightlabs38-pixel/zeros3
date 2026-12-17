#!/usr/bin/env python3
"""Verify mount and matching proofs before comparing ext4 process allocations."""
import hashlib
import json
from pathlib import Path
import re
import sys


def parse(root, phase):
    path = root / "raw" / (phase + ".log")
    raw = path.read_bytes()
    marker = path.with_name(f"{path.name}.{phase}.sha256").read_text()
    match = re.fullmatch(r"([0-9a-f]{64}) ([0-9a-f]{64})\n?", marker)
    if not match or match.group(2) != hashlib.sha256(raw).hexdigest():
        raise ValueError(f"{phase}: missing or changed phase digest")
    s = raw.decode("utf-8")
    if len(re.findall(r"MA4628 actual_store_filesystem_magic=ef53\b", s)) != 1:
        raise ValueError(f"{phase}: missing actual mount witness")
    if not re.search(r"^--- PASS: TestMA4628Ext4BackupHoldout ", s, re.M):
        raise ValueError(f"{phase}: missing focused pass")
    rows = {}
    for name, n, nbytes, packed, proof, mem, write, ms in re.findall(
            r"MA4628 stage=(capture|linked|restore) corpus_files=(\d+) "
            r"corpus_bytes=(\d+) packed_files=(\d+) verified_remote_bytes=(\d+) "
            r"alloc=(\d+) process_write_bytes=(\d+) elapsed_ms=(\d+)", s):
        if name in rows:
            raise ValueError(f"{phase}: repeated {name} row")
        rows[name] = dict(corpus_files=int(n), corpus_bytes=int(nbytes),
                          packed_files=int(packed), proof_bytes=int(proof),
                          allocation_bytes=int(mem), process_write_bytes=int(write),
                          elapsed_ms=int(ms))
    if set(rows) != {"capture", "linked", "restore"}:
        raise ValueError(f"{phase}: incomplete fixture stages")
    proof = re.findall(r"MA4628 signed_exact=(\d+)", s)
    if len(proof) != 1 or int(proof[0]) != 32 or rows["capture"]["process_write_bytes"] <= 0:
        raise ValueError(f"{phase}: signed or physical control not exercised")
    footprint = re.findall(
        r"MA4628 mount_file_blocks capture=(\d+) capture_inodes=(\d+) "
        r"generations=(\d+) generations_inodes=(\d+) restored=(\d+) restored_inodes=(\d+)", s)
    if len(footprint) != 1:
        raise ValueError(f"{phase}: missing physical footprint")
    totals = dict(zip(("capture", "capture_inodes", "generations", "generations_inodes",
                       "restored", "restored_inodes"), map(int, footprint[0])))
    return rows, totals, match.group(2)


def summary(root):
    if (root / "run.exit").read_text().strip() != "0":
        raise ValueError("native stage did not report success")
    if (root / "raw" / "storage-fstype.txt").read_text().strip() != "ext4":
        raise ValueError("launcher did not verify ext4")
    report = {}
    for lane in ("focus", "race"):
        a, af, ah = parse(root, "stock-" + lane)
        b, bf, bh = parse(root, "scratch-" + lane)
        for q in a:
            for k in ("corpus_files", "corpus_bytes", "packed_files", "proof_bytes"):
                if a[q][k] != b[q][k]:
                    raise ValueError(f"{lane}: changed proof/fixture at {q}.{k}")
        report[lane] = dict(stock=a, scratch=b, footprints=dict(stock=af, scratch=bf),
                            log_sha256=dict(stock=ah, scratch=bh))
    return report


if __name__ == "__main__":
    print(json.dumps(summary(Path(sys.argv[1]) if len(sys.argv) == 2 else Path(__file__).parent),
                     indent=2, sort_keys=True))
