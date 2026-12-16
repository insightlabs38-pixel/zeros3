#!/usr/bin/env python3
"""DF120 C: stable-tier protection economics over a store's inventory history (MODELLED IO, real layouts).

stable.py <inv-dir> [label]. Each inventory NN.json.gz is one consistent snapshot after a history step
(code/zeros3_df120lab_test.go.txt, f37Inventory). A pack is identified by its id (content hash of the pack),
so a repack that moves data is a death plus a birth. Policies, all pack-keyed (protection follows pack
identity, as a physical stripe over pack files must):

  copy-all         a second copy of every pack (birth writes size; death free)
  rs-all-eager     RS(K,M) over every pack; birth adds the pack into M parities (read size, read+write
                   M*size/K... see below), death subtracts it the same way
  stable-A-rs      only packs that have survived A steps are encoded (once, at age A); younger packs are
                   unprotected by coding (they rely on peer repair / backup); a death after encoding is an
                   eager subtraction (lazy: the dead bytes stay pinned in their stripe instead)
  stable-A-copy    the same selection, protected by a copy instead (matched rule, different budget)

Coding IO per encoded unit of s bytes (stream layout, parity follows the unit's extent): read s, read and
write the M parity ranges it covers (M*s each way) = s + 2*M*s; subtraction is the same. Copy: write s.
Reports io_per_final_byte = (reads+writes)/final pack bytes, the final protected share of pack bytes, the
time-averaged protected share over steps, and pinned dead bytes for lazy.
"""
import gzip, json, os, sys

K, M = 8, 2
d = sys.argv[1]
label = sys.argv[2] if len(sys.argv) > 2 else os.path.basename(os.path.dirname(d.rstrip('/')))
steps = []
for fn in sorted(f for f in os.listdir(d) if f.endswith('.json.gz')):
    inv = json.load(gzip.open(os.path.join(d, fn)))
    steps.append({p['id']: (p['size'], p.get('tier', '')) for p in inv['packs']})

def run(policy, A=0, lazy=False):
    born = {}           # id -> first step seen
    enc = {}            # id -> size, encoded (coded or copied)
    rd = wr = pinned = 0
    shares = []
    prev = {}
    for t, packs in enumerate(steps):
        for pid, (sz, _) in packs.items():
            born.setdefault(pid, t)
        # deaths
        for pid in prev:
            if pid not in packs and pid in enc:
                sz = enc.pop(pid)
                if policy.endswith('rs'):
                    if lazy:
                        pinned += sz
                    else:
                        rd += sz + M * sz
                        wr += M * sz
        # encodes
        for pid, (sz, _) in packs.items():
            if pid in enc or t - born[pid] < A:
                continue
            enc[pid] = sz
            if policy.endswith('rs'):
                rd += sz + M * sz
                wr += M * sz
            else:
                wr += sz
        tot = sum(sz for sz, _ in packs.values())
        shares.append(sum(enc.values()) / tot if tot else 0)
        prev = packs
    final = sum(sz for sz, _ in steps[-1].values())
    red = sum(enc.values()) * (1 if policy.endswith('copy') else M / K)
    return {"exp": "stable", "label": label, "policy": policy, "age": A, "lazy": lazy, "steps": len(steps),
            "final_bytes": final, "read_bytes": rd, "write_bytes": wr, "io_per_final_byte": (rd + wr) / final,
            "final_redundancy_bytes": int(red), "redundancy_frac": red / final,
            "protected_final": shares[-1], "protected_mean": sum(shares) / len(shares), "pinned_dead_bytes": pinned}

out = [run('all-copy'), run('all-rs'), run('all-rs', lazy=True)]
for A in (1, 2, 3, 5, 10):
    if A < len(steps):
        out += [run('stable-copy', A), run('stable-rs', A), run('stable-rs', A, lazy=True)]
tiers = {}
for sz, tier in steps[-1].values():
    tiers[tier] = tiers.get(tier, 0) + sz
for r in out:
    r["final_tier_bytes"] = tiers
    print(json.dumps(r, sort_keys=True))
