#!/usr/bin/env python3
"""Exact native-inventory-inspired model; charges framed rows, not benchmark time."""
import hashlib
import json
import random
from dataclasses import dataclass
from itertools import chain
from typing import NamedTuple

class Row(NamedTuple):
    digest: str
    length: int

@dataclass(frozen=True)
class Manifest:
    name: int
    rows: tuple[Row, ...]

    def wire(self):
        return json.dumps([{"sha256": k, "length": n} for k, n in self.rows],
                          separators=(",", ":")).encode()

def exact(rows):
    result = {}
    for h, n in rows:
        old = result.setdefault(h, n)
        if old != n:
            raise ValueError("contradictory chunk length")
    return result

def combine(a, b):
    return exact(chain(a.items(), b.items()))

def via_partitions(shared, removed, novel):
    s, r, n = [exact(chain.from_iterable(m.rows for m in group))
               for group in (shared, removed, novel)]
    return sorted(combine(s, r).items()), sorted(combine(s, n).items()), (
        len(s), len(r), len(n))

def baseline(shared, removed, novel):
    def inv(*parts):
        return sorted(exact(chain.from_iterable(m.rows for p in parts for m in p)).items())
    return inv(shared, removed), inv(novel, shared)

def trial(shape, count, per, replaced, seed):
    rng = random.Random(seed)
    pool = tuple(Row(hashlib.sha256(str(i).encode()).hexdigest(), 4096 + (i % 23) * 512)
                 for i in range(count * per * 2))
    old, new = [], []
    for i in range(count):
        def manifest(n, salt):
            if shape == "distinct":
                ids = [n * per + j for j in range(per)]
            elif shape == "skew":
                ids = [rng.randrange(512) if rng.random() < .9 else n * per + j
                       for j in range(per)]
            else:
                ids = [i % 4] * per if salt == 0 else [i % 4] * (per - 1) + [n * per]
            return Manifest(n, tuple(pool[j] for j in ids))
        old.append(manifest(i, 0))
        new.append(manifest(i+count, 1) if i < replaced else old[-1])
    shared, removed, novel = old[replaced:], old[:replaced], new[:replaced]
    a, b, sizes = via_partitions(shared, removed, novel)
    assert (a, b) == baseline(shared, removed, novel)
    diff = set(b) - set(a)
    expected = {x for m in novel for x in m.rows} - {x for m in old for x in m.rows}
    assert diff == expected
    sbytes, rbytes, nbytes = [sum(len(m.wire()) for m in rows) for rows in
                            (shared, removed, novel)]
    # Published accounting uses the 36-byte Go digest & length row size only.
    # Compare peak under a simple allocate-both schedule, not a lower bound.
    base_bytes = 36 * (len(a) + len(b))
    partition_bytes = 36 * (len(a) + len(b) + sum(sizes))
    return (sbytes+rbytes+nbytes+sbytes,sbytes+rbytes+nbytes,
            len(a),len(b),len(diff),base_bytes,partition_bytes,*sizes)

def controls():
    h, h2 = "00"*32, "01"*32
    s = [Manifest(0, (Row(h,4),))]
    r = [Manifest(1, (Row(h,8),))]
    n = [Manifest(2, (Row(h2,4),))]
    for f in (baseline, via_partitions):
        for parts in ((s,r,n), (s,n,r)):
            try:
                f(*parts)
            except ValueError:
                pass
            else:
                raise AssertionError("missed contradictory length")
    assert baseline([],s,n) == via_partitions([],s,n)[:2]  # delete-only references not inherited

if __name__ == "__main__":
    controls()
    print("shape replaced seed baseline_scan_B fused_scan_B base_unique target_unique novel "
          "two_output_row_B allocate_all_row_B shared_unique removed_unique novel_partition_unique")
    for shape in ("distinct","skew","repeat"):
        for replaced in (0,2,26,128,256):
            for seed in (370,871):
                print(shape,replaced,seed,*trial(shape,256,128,replaced,seed))
