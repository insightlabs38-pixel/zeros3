#!/usr/bin/env python3
"""Price discard only in disposable synthetic groups, never on a real store."""
from __future__ import annotations

import ctypes
import hashlib
import os
import random
import tempfile
from pathlib import Path

BLOCK = 4096
PUNCH_HOLE_KEEP_SIZE = 3  # Linux fallocate flags. Alignment enforced below.
LIBC = ctypes.CDLL(None, use_errno=True)
PUNCH = getattr(LIBC, "fallocate", None)
if PUNCH is not None:
    PUNCH.argtypes = [ctypes.c_int, ctypes.c_int, ctypes.c_longlong, ctypes.c_longlong]
    PUNCH.restype = ctypes.c_int


def intervals(seq):
    begin = prev = None
    for x in seq:
        if prev is None or x != prev + 1:
            if prev is not None:
                yield begin, prev + 1
            begin = x
        prev = x
    if prev is not None:
        yield begin, prev + 1


def run(root, seed, shapes, profile, dead_percent):
    rand = random.Random(seed)
    lengths = [rand.choice(shapes) for _ in range(3000)]
    n = len(lengths)
    keep_count = n * (100 - dead_percent) // 100
    if profile == "random-dead":
        keep = set(rand.sample(range(n), keep_count))
    elif profile == "cohort-dead":
        keep = set(range(n - keep_count, n))
    else:
        group = 64
        order = sorted(range(n), key=lambda i: (i % group, i // group))
        keep = set(order[:keep_count])
    path = root / "isolated-group"
    retained = []
    blocks_with_live = {0}
    at = 32
    with path.open("w+b", buffering=0) as f:
        f.write(rand.randbytes(at))
        for i, size in enumerate(lengths):
            data = rand.randbytes(size)
            f.write(data)
            if i in keep:
                retained.append((at, size, hashlib.sha256(data).digest()))
                blocks_with_live.update(range(at // BLOCK, (at + size - 1) // BLOCK + 1))
            at += size
        # Preserve the entire conceptual seal and its containing allocation blocks.
        f.write(rand.randbytes(160))
        blocks_with_live.update(range(at // BLOCK, (at + 159) // BLOCK + 1))
        os.fsync(f.fileno())
        before = os.fstat(f.fileno())
        holes = list(intervals(i for i in range((at + 160) // BLOCK) if i not in blocks_with_live))
        hole_bytes = sum((b - a) * BLOCK for a, b in holes)
        physical_ok = PUNCH is not None
        if physical_ok:
            for a, b in holes:
                if PUNCH(f.fileno(), PUNCH_HOLE_KEEP_SIZE, a * BLOCK, (b - a) * BLOCK):
                    physical_ok = False
                    break
        os.fsync(f.fileno())
        after = os.fstat(f.fileno())
        assert after.st_size == before.st_size
        for off, size, expected in retained:
            assert hashlib.sha256(os.pread(f.fileno(), size, off)).digest() == expected
        print(seed, profile, dead_percent, at + 160, before.st_blocks * 512,
              hole_bytes, after.st_blocks * 512 if physical_ok else -1,
              len(holes), sum(size for _, size, _ in retained), len(retained), sep="\t")


def main():
    print("seed\tprofile\tdead_pct\twire_B\tbefore_B\tfull_dead_B\tafter_B\tintervals\trewrite_live_B\tretained")
    with tempfile.TemporaryDirectory(prefix="lr210-synthetic-", dir=os.getcwd()) as tmp:
        root = Path(tmp)
        for shape, shapes in [("small", [128, 256, 384, 640]),
                              ("mixed", [128, 256, 512, 640, 1024, 4096, 16384])]:
            print(f"# {shape}")
            for seed in (210, 211, 991):
                for profile in ("random-dead", "cohort-dead", "strided-dead"):
                    for ratio in (20, 50, 80, 95):
                        run(root, seed, shapes, profile, ratio)


if __name__ == "__main__":
    main()
