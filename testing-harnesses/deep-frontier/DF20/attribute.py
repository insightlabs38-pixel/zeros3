#!/usr/bin/env python3
"""Attribute a CPU profile's samples to write-path stages.

usage: attribute.py BINARY PROFILE

Reads `go tool pprof -traces` and assigns every sample to the first rule
that matches a frame, walking from the leaf toward the root, so a syscall
is charged to the operation that issued it (fsync, file write, socket I/O)
and a hash to its algorithm. Prints the share of sampled CPU per stage, and
the server-side share excluding the in-process client.
"""
import re
import subprocess
import sys
from collections import Counter

# (stage, frame regex); the first stage matching the nearest frame wins.
# The harness client shares the process (signing, payload hash, ETag check,
# request writing); its samples are charged to "client" before any rule.
CLIENT = r"df20Client|signTestRequest|TestDF20Ingest|net/http\.\(\*persistConn\)|net/http\.\(\*Transport\)"

RULES = [
    ("sha256", r"crypto/(internal/fips140/)?sha256"),
    ("md5", r"crypto/md5"),
    ("cdc", r"cdcChunker|gearCut|cdcFind|nextView"),
    ("deflate", r"compress/flate|inflateExact|deflate"),
    ("fsync", r"syscall\.(Fsync|Fdatasync)|\.Sync$|syncDir|fdatasync"),
    ("socket", r"net\.\(\*netFD\)|net\.\(\*conn\)|internal/poll\.\(\*FD\)\.(Read|Write).*\n.*net\."),
    ("file-write", r"os\.\(\*File\)\.(Write|WriteAt|pwrite)|syscall\.(Write|Pwrite)"),
    ("file-read", r"os\.\(\*File\)\.(Read|ReadAt)|syscall\.(Read|Pread)"),
    ("fs-meta", r"syscall\.(Rename|Renameat|Open|Openat|Unlink|Mkdir|Fstat|Stat)|os\.(Rename|OpenFile|Remove|Stat|Mkdir)"),
    ("sigv4", r"sigv4|hmac|verifySig|canonicalRequest"),
    ("http", r"net/http"),
    ("journal", r"journal|Journal"),
    ("encode", r"encoding/(json|xml|binary|hex)"),
    ("memmove", r"runtime\.memmove|runtime\.memclr"),
    ("gc", r"runtime\.(gcBgMarkWorker|scanobject|gcDrain|markroot|mallocgc|sweep)"),
    ("sched", r"runtime\.(schedule|findRunnable|park_m|futex|notesleep|mcall|stealWork)"),
]


def main():
    binary, prof = sys.argv[1], sys.argv[2]
    out = subprocess.run(["go", "tool", "pprof", "-traces", binary, prof], capture_output=True, text=True, check=True).stdout
    total = Counter()
    for block in out.split("-----------+-------------------------------------------------------")[1:]:
        lines = [l for l in block.strip().splitlines() if l.strip()]
        if not lines:
            continue
        m = re.match(r"\s*([\d.]+)(ms|s|us)\s+(.*)", lines[0])
        if not m:
            continue
        v = float(m.group(1)) * {"s": 1e3, "ms": 1.0, "us": 1e-3}[m.group(2)]
        frames = [m.group(3).strip()] + [l.strip() for l in lines[1:]]
        stage = "other"
        if any(re.search(CLIENT, f) for f in frames):
            frames = []
            stage = "client"
        for f in frames:
            hit = next((name for name, rx in RULES if re.search(rx, f)), None)
            if hit:
                stage = hit
                break
        total[stage] += v
    s = sum(total.values())
    server = s - total["client"]
    for stage, v in total.most_common():
        share = "" if stage == "client" else f"{100*v/server:6.1f}% of server"
        print(f"{stage:12} {v:10.0f} ms {100*v/s:6.1f}% {share}")
    print(f"{'total':12} {s:10.0f} ms")


if __name__ == "__main__":
    main()
