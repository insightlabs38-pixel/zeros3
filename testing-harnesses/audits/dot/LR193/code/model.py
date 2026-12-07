"""Project retained remote index memory from SHA-checked native stub metadata."""
import argparse
from collections import Counter, OrderedDict
from hashlib import sha256
import json
from pathlib import Path
import random
from struct import unpack_from

def load(meta):
    desc = json.loads(meta.read_bytes())
    with meta.with_suffix(".pack").open("rb") as f:
        f.seek(16)
        data = f.read(desc["read_index_bytes"])
    assert sha256(data).hexdigest() == desc["read_index_sha256"]
    magic, version, rawlog, reserved, n, align = unpack_from("<4sBBHII", data)
    assert magic == b"ZSRI" and version == 1 and 12 <= rawlog <= 16
    assert reserved == 0 and 0 <= align < 1 << rawlog and 0 < n <= (len(data) - 16) // 16
    start, prev = 16 + 16*n, -1
    rows, tables = Counter(), []
    for i in range(n):
        off, kind, nbyte = unpack_from("<QB3xI", data, 16 + 16*i)
        assert off > prev and kind in range(3)
        assert data[16+16*i+9:16+16*i+12] == b"\0"*3
        assert start + nbyte <= len(data)
        rows[kind] += 1
        if kind == 1:
            blocks, = unpack_from("<H", data, start+2)
            assert 0 < blocks and nbyte == 36 + 36*blocks
            tables.append(blocks)
        start += nbyte
        prev = off
    assert start == len(data)
    return len(data), n, rows, tables

def simulated(cost, physical, choose, sizes, n=50000):
    cache, hits, charged, resident, peak = OrderedDict(), 0, 0, 0, 0
    cap = 32 << 20
    for p in choose:
        if p in cache:
            cache.move_to_end(p)
            hits += 1
            continue
        value = sizes[p]
        cache[p] = value
        charged += value[cost]
        resident += value[physical]
        while charged > cap and len(cache) > 1:
            _, v = cache.popitem(last=False)
            charged -= v[cost]
            resident -= v[physical]
        peak = max(peak, resident)
    return hits/n, peak, len(cache)

def memo(tables, mode):
    if not tables: return
    for k in (1,16,128):
        rng = random.Random(10082)
        q, materialized, saved, peak = OrderedDict(), 0, 0, 0
        for i in range(30000):
            if mode == "uniform":
                a = rng.randrange(len(tables))
            else:
                a = int(rng.random()**5 * len(tables))
                if mode == "drift": a = (a + (i//5000)*37) % len(tables)
            b = 44*tables[a]
            if a in q:
                saved += 1
                q.move_to_end(a)
            else:
                q[a] = b
                materialized += b
            if len(q) > k: q.popitem(last=False)
            peak = max(peak,sum(q.values()))
        print("memo", mode, k, f"{saved/30000:.4f}", peak, materialized)

def main():
    cli = argparse.ArgumentParser()
    cli.add_argument("sidecar", nargs="+", type=Path)
    a = cli.parse_args()
    sizes, tables = [], []
    for number, p in enumerate(a.sidecar):
        raw,n,rows,counts = load(p)
        print("native",number,"wire",raw,"rows",n,"kinds",sorted(rows.items()),
              "retained_lower",raw+40*n,"blocked_extra_eager",44*sum(counts))
        sizes.append((raw,raw+40*n,raw+8*n))
        tables.extend(counts)
    sizes = (sizes * 512)[:512]  # replicated footprint hypotheses; distinct keys
    print("policy workload hit_rate peak_resident_lower resident_objects")
    for mode in ["uniform","skew","drift"]:
        rng = random.Random(3183)
        keys = [rng.randrange(512) if mode == "uniform" else
                (int(rng.random()**5*512) + ((i//5000)*47 if mode == "drift" else 0)) % 512
                for i in range(50000)]
        for label,cost,physical in [("wire-only",0,1),("charge-eager",1,1),("charge-offsets",2,2)]:
            hit, peak, final = simulated(cost, physical, keys, sizes)
            print(label,mode,f"{hit:.4f}",peak,final)
    print("memo workload slots hit_rate peak_payload rebuilt_payload")
    for mode in ("uniform","skew","drift"):
        memo(tables,mode)

if __name__ == "__main__":
    main()
