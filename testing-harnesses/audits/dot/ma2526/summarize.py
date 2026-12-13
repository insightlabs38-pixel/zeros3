from collections import defaultdict
from pathlib import Path
from statistics import median
import sys

root = Path(sys.argv[1]) if len(sys.argv) > 1 else Path(__file__).parent / "raw"
modes = ("local", "separate", "shared", "destination")
arms = ("A0", "B", "A1")
data = defaultdict(dict)
for arm in arms:
    source = root / (arm + ".log")
    for ln in source.read_text().splitlines():
        if "MA2526 lane=" not in ln:
            continue
        row = dict(x.split("=", 1) for x in ln.split("MA2526 ", 1)[1].split())
        rep = int(row["rep"])
        key = (row["lane"], row["mode"], arm)
        assert rep not in data[key]
        data[key][rep] = tuple(int(row[n]) for n in ("ns", "source", "dest", "unchanged"))
assert len(data) == 2 * len(modes) * len(arms)
def imposed(mode, source, dest):
    return {"local": 0, "separate": max(source, dest), "shared": source + dest, "destination": dest}[mode] * 1000 / (5 * (1 << 20))
print("family,mode,stock_A0_ms,candidate_B_ms,stock_A1_ms,source_bytes,destination_old_bytes,destination_new_bytes,imposed_old_ms,imposed_new_ms,AA_spread_pct")
for family in sorted({k[0] for k in data}):
    for mode in modes:
        timings = []
        wire = []
        for arm in arms:
            rows = data[family, mode, arm]
            assert set(rows) == {0, 1, 2}
            assert all(values[-1] == 24 for values in rows.values())
            signature = {values[1:3] for values in rows.values()}
            assert len(signature) == 1
            timings.append(median(values[0] for values in rows.values()) / 1e6)
            wire.append(signature.pop())
        assert wire[0] == wire[2] and wire[0][0] == wire[1][0]
        a, b, aa = timings
        fs, old = wire[0]
        _, new = wire[1]
        print(f"{family},{mode},{a:.3f},{b:.3f},{aa:.3f},{fs},{old},{new},"
              f"{imposed(mode,fs,old):.3f},{imposed(mode,fs,new):.3f},{100*(max(a,aa)/min(a,aa)-1):.2f}")
