#!/usr/bin/env python3
"""Summarize balanced ext4 replay without interpreting page-dirty counts as device I/O."""
import hashlib
import json
from pathlib import Path
import re
from statistics import median
import sys

SCHEDULE = ("stock", "scratch", "scratch", "stock", "scratch", "stock", "stock", "scratch")
METRICS = ("alloc", "process_write_bytes", "write_syscall_bytes", "write_syscalls",
           "cancelled_page_bytes", "elapsed_ms")
VALIDATE = ("corpus_files", "corpus_bytes", "packed_files", "verified_remote_bytes")


def read(root, label):
    log = root / "raw" / f"{label}.log"
    marker = log.with_name(f"{log.name}.{label}.sha256").read_text()
    m = re.fullmatch(r"([0-9a-f]{64}) ([0-9a-f]{64})\n?", marker)
    payload = log.read_bytes()
    if not m or hashlib.sha256(payload).hexdigest() != m.group(2):
        raise ValueError(f"{label}: no verified log")
    text = payload.decode()
    if ("--- PASS: TestMA4648Ext4BackupHoldout " not in text
            or text.count("MA4648 actual_store_filesystem_magic=ef53") != 1
            or text.count("MA4648 signed_exact=32") != 1):
        raise ValueError(f"{label}: missing actual ext4, regular pass or signed check")
    rows = {}
    for stage, fields in re.findall(r"MA4648 stage=(\w+) ([^\n]+)", text):
        d = {key: int(value) for key,value in re.findall(r"(\w+)=(\d+)", fields)}
        if stage in rows or set(d) != set((*VALIDATE, *METRICS)):
            raise ValueError(f"{label}: malformed/repeated stage {stage}")
        rows[stage] = d
    fp = re.findall(r"MA4648 mount_file_blocks ([^\n]+)", text)
    good = {"capture", "capture_inodes", "generations", "generations_inodes",
            "restored", "restored_inodes"}
    if set(rows) != {"capture", "linked", "restore"} or len(fp) != 1:
        raise ValueError(f"{label}: incomplete paired measurements")
    blocks = {key: int(value) for key,value in re.findall(r"(\w+)=(\d+)", fp[0])}
    if set(blocks) != good or rows["capture"]["process_write_bytes"] <= 0:
        raise ValueError(f"{label}: physical control did not run")
    return dict(digest=m.group(2), rows=rows, blocks=blocks)


def summary(root):
    if (root / "run.exit").read_text().strip() != "0":
        raise ValueError("unsealed native work")
    if (root / "raw" / "storage-fstype.txt").read_text().strip() != "ext4":
        raise ValueError("invalid launcher mount")
    r = [read(root, f"{a}-{i}-focus") for i,a in enumerate(SCHEDULE, 1)]
    for entry in r[1:]:
        for p,d in r[0]["rows"].items():
            if any(d[k]!=entry["rows"][p][k] for k in VALIDATE):
                raise ValueError("mismatched workload or authenticated content")
    paired = {p: [] for p in r[0]["rows"]}
    for i in range(0,len(r),2):
        a,b=(r[i],r[i+1]) if SCHEDULE[i]=="stock" else (r[i+1],r[i])
        for phase in paired:
            paired[phase].append({k:b["rows"][phase][k]-a["rows"][phase][k] for k in METRICS})
    return dict(schedule=SCHEDULE, runs=r, paired_delta=paired,
                delta_median={p:{k:median([d[k] for d in pair]) for k in METRICS} for p,pair in paired.items()},
                caveat="process counters and allocated regular-file blocks are not physical device writes")


if __name__ == "__main__":
    print(json.dumps(summary(Path(sys.argv[1]) if len(sys.argv)>1 else Path(__file__).parent),
                     sort_keys=True, indent=2))
