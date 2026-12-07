#!/usr/bin/env python3
"""Account slot-array capacity only for flat and prefix-sharded DF49-style tables."""
from dataclasses import dataclass
import hashlib
import json

FLOOR = 16
WORD = 4
HASH_MULT = 0x9e3779b97f4a7c15
SEED = 0xb76c43129fa55d31
CHECKPOINTS = (4_096, 65_536, 121_000, 131_072, 150_000,
               250_000, 262_144, 280_000, 1_000_000, 1_048_576, 1_100_000)
SIZES = (1, 4, 16, 64, 256)
MASK = (1 << 64) - 1

@dataclass
class Table:
    occupancy: list
    cap: list
    total: int
    peak: int
    moved: int = 0
    grows: int = 0

    def add(self, i):
        n = self.occupancy[i] + 1
        if n * 2 > self.cap[i]:
            old = self.cap[i]
            self.peak = max(self.peak, self.total + 2 * old)
            self.cap[i] *= 2
            self.total += old
            self.moved += n - 1
            self.grows += 1
        self.occupancy[i] = n

def run(shape):
    t = {s: Table([0] * s, [FLOOR] * s, s * FLOOR, s * FLOOR) for s in SIZES}
    for i in range(1, CHECKPOINTS[-1] + 1):
        sha = hashlib.sha256(i.to_bytes(8, "little")).digest()
        hash57 = ((int.from_bytes(sha[:8], "little") ^ SEED) * HASH_MULT & MASK) >> 7
        top = hash57 >> 49
        # A skew cell is an explicit address-distribution stress, never a
        # claim about the cryptographically hashed production population.
        if shape == "biased-30pct" and i % 10 < 3:
            top &= 63
        for s, u in t.items():
            idx = (top * s) // 256
            u.add(idx)
        if i not in CHECKPOINTS:
            continue
        for s, u in t.items():
            assert sum(u.occupancy) == i and sum(u.cap) == u.total
            assert all(n * 2 <= cap for n, cap in zip(u.occupancy, u.cap))
            row = dict(shape=shape, n=i, shards=s, live_slot_bytes=u.total*WORD,
                       growth_peak_slot_bytes=u.peak*WORD, moves=u.moved,
                       rounds=u.grows, largest_shard=max(u.occupancy))
            print(json.dumps(row, sort_keys=True), flush=True)

if __name__ == "__main__":
    for shape in ("sha256", "biased-30pct"):
        run(shape)
