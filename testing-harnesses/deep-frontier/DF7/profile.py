#!/usr/bin/env python3
"""Report reproducible bit-level and topology diagnostics for pinned samples."""

import argparse
import json
from pathlib import Path

import numpy as np

from sample import sha


def hist_entropy(counts):
    used = counts[counts > 0]
    p = used / used.sum()
    return float(-np.sum(p * np.log2(p)))


def read_sample(root, row):
    sample = (root / row["lineage"] / f'{row["step"]}.safetensors').read_bytes()
    if len(sample) != row["sample_bytes"] or sha(sample) != row["sample_sha256"]:
        raise ValueError("sample did not match integrity pins")
    head = 8 + int.from_bytes(sample[:8], "little")
    desc = json.loads(sample[8:head])
    out = {}
    for meta in row["regions"]:
        name = meta["name"]
        begin, end = desc[name]["data_offsets"]
        raw = sample[head + begin:head + end]
        if len(raw) != meta["length"] or sha(raw) != meta["sha256"]:
            raise ValueError("tensor region did not match integrity pins")
        dtype = "<u4" if meta["dtype"] == "F32" else "<u2"
        out[name] = np.frombuffer(raw, dtype).reshape(meta["sample_shape"]), meta
    return out


def by_bit(resid, nbits):
    p = np.array([np.count_nonzero(resid & (1 << k)) / resid.size for k in range(nbits)])
    used = p[(p > 0.0) & (p < 1.0)]
    entropy = -np.sum(used * np.log2(used) + (1 - used) * np.log2(1 - used))
    return list(p), float(entropy)


def diagnose(target, anchor, dtype):
    nbits = target.itemsize * 8
    mantissa = {"F32": 23, "BF16": 7, "F16": 10}[dtype]
    em = (1 << (nbits - mantissa - 1)) - 1
    mm = (1 << mantissa) - 1
    x = target ^ anchor
    e1 = (target >> mantissa) & em
    e2 = (anchor >> mantissa) & em
    ed = e1.astype(np.int16) - e2.astype(np.int16) + em
    exp_counts = np.bincount((e2.astype(np.int32) * (2 * em + 1) + ed).ravel(),
                             minlength=(em + 1) * (2 * em + 1))
    p, entropy = by_bit(x, nbits)
    group = e1 == e2
    matched_low = (target & mm)[group] ^ (anchor & mm)[group]
    return dict(
        words=int(target.size),
        sign_flip=p[-1],
        exponent_match=float(np.mean(group)),
        exact_word=float(np.mean(x == 0)),
        bit_flip=p,
        bitplane_marginal_entropy=entropy,
        exponent_delta_entropy=hist_entropy(np.bincount(ed.ravel())),
        exponent_delta_entropy_given_basis=hist_entropy(exp_counts)
        - hist_entropy(np.bincount(e2.ravel())),
        same_exponent_mantissa_entropy_bits=by_bit(matched_low, mantissa)[1]
        if matched_low.size else None,
    )


def row_coherence(target, anchor, nbits):
    if target.ndim == 1:
        return {}
    delta = target - anchor
    columns = target.shape[1]
    if target.shape[0] < 2 or columns < 2:
        return {}
    # Is high-order residual variation smaller across rows, or across
    # neighboring positions within rows? A topology model needs this signal.
    word = target.itemsize * 8
    top = delta >> (word - nbits)
    return dict(
        horizontal_coarse_match=float(np.mean(top[:, 1:] == top[:, :-1])),
        vertical_coarse_match=float(np.mean(top[1:, :] == top[:-1, :])),
    )


def panel(root, registry):
    lineages = {}
    for row in registry:
        lineages.setdefault(row["lineage"], []).append(row)
    for lineage, rows in lineages.items():
        versions = sorted(rows, key=lambda r: int(r["step"]))
        samples = [read_sample(root, row) for row in versions]
        for i, target in enumerate(samples):
            if not i:
                continue
            for j, anchor in enumerate(samples[:i]):
                for name, (current, meta) in target.items():
                    earlier, earlier_meta = anchor[name]
                    if earlier.shape != current.shape or earlier_meta["dtype"] != meta["dtype"]:
                        raise ValueError(f"region geometry changed for {name}")
                    base = dict(lineage=lineage, name=name, shape=list(current.shape),
                                dtype=meta["dtype"], target=int(versions[i]["step"]),
                                anchor=int(versions[j]["step"]))
                    row = diagnose(current, earlier, meta["dtype"])
                    row.update(row_coherence(current, earlier, 6))
                    yield dict(**base, comparison="aligned", **row)
                    if j == i - 1:
                        # Preserve the within-row field structure and reorder
                        # basis rows. A vector region uses fixed subgroups.
                        segments = earlier.reshape(-1, 64) if earlier.ndim == 1 else earlier
                        shift = len(segments) // 2
                        if shift == 0:
                            raise ValueError("cannot shift a one-row region")
                        shifted = np.roll(segments, shift, axis=0).reshape(earlier.shape)
                        row = diagnose(current, shifted, meta["dtype"])
                        row.update(row_coherence(current, shifted, 6))
                        yield dict(**base, comparison="row-shifted", **row)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("root", type=Path)
    parser.add_argument("registry", type=Path)
    args = parser.parse_args()
    for row in panel(args.root, json.loads(args.registry.read_text())):
        print(json.dumps(row, sort_keys=True))


if __name__ == "__main__":
    main()
