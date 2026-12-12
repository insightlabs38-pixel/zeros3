"""Counterfactual pack-cleaning model; integer allocation units, no disk claims."""
from dataclasses import dataclass
from fractions import Fraction
from itertools import product
import csv
import sys


@dataclass
class Pack:
    seq: int
    items: frozenset


def replay(policy, lane, ingest, ceiling):
    # Each item is (unique digest surrogate, units, actual last expiry,
    # expiry forecast). All forecast misses are charged to the predictive policy.
    packs = []
    seq = 0
    written = source = peak = misses = overrides = shortfall = copies = 0
    check = {}

    def total(items):
        return sum(x[1] for x in items) + 2  # fixed seal/index charge

    def usage():
        return sum(total(p.items) for p in packs)

    for t in range(29):
        live = lambda p: frozenset(x for x in p.items if x[2] > t)
        aging = []
        # Expiration cadence is fixed at generation; no future reads consulted.
        if t < 24:
            burst = ingest * (2 if lane == "burst" and t in (6, 12, 18) else 1)
            for j in range(burst):
                expiry = t + (2 + (t+j)%3 if j%7 < 5 else 7 + j%5)
                latest = expiry
                if lane == "late-ref" and j%7 in (1,5):
                    latest += 6
                if lane == "stale-hint" and j%7 in (0,4):
                    latest += 3
                hint = latest if lane == "late-ref" else expiry
                item = (t*1000+j, 1+(17*j+3*t)%7, latest, hint)
                aging.append(item)
                check[item[0]] = latest
            for i in range(0,len(aging),20):
                packs.append(Pack(seq, frozenset(aging[i:i+20])))
                seq += 1
        # Unreferenced packs retire for free under every policy.
        packs = [p for p in packs if live(p)]
        peak = max(peak, usage())
        # Equal native-like source and output limits per observation, unrelated
        # to the independent filesystem-capacity budget.
        src_left,stage_left = 290,105
        target = ceiling - 85
        while True:
            available = ceiling + 105 - usage() # explicitly reserve stage headroom
            rows = []
            for p in packs:
                now = live(p)
                reclaim = total(p.items) - total(now)
                cost = total(now)
                if reclaim <= 0 or total(p.items)>src_left or cost>min(stage_left,available):
                    continue
                future = sum(x[1] for x in now if x[3] <= t+1)
                rows.append((p,now,reclaim,cost,future))
            if not rows:
                break
            if policy == "eager" and t<24:
                candidates = rows
            elif usage() <= target:
                break
            elif policy == "lookahead" and t<23:
                # Forecast can only defer. It cannot retire a single live item.
                safe = usage() <= ceiling - 24
                candidates = [r for r in rows if not safe or r[4]*2 < r[3]]
                if not candidates:
                    break
                if not safe and any(r[4]*2>=r[3] for r in rows):
                    overrides += 1
            else:
                candidates = rows
            p, now, reclaim, cost, _ = max(
                candidates, key=lambda r: (Fraction(r[2],r[3]),r[2],-r[0].seq)
            )
            peak = max(peak, usage()+cost) # staging must coexist with old source
            src_left -= total(p.items)
            stage_left -= cost
            source += total(p.items)
            written += cost
            copies += 1
            packs.remove(p)
            packs.append(Pack(seq, now))
            seq += 1
        resident = usage()
        misses += resident > ceiling
        shortfall += max(0, resident-ceiling)
        real = {x[0] for p in packs for x in p.items if x[2]>t}
        assert real == {i for i,e in check.items() if e>t}
    return written, source, peak, misses, shortfall, copies, overrides, usage()


if __name__ == "__main__":
    out=csv.writer(sys.stdout, lineterminator="\n")
    out.writerow("lane ingress ceiling policy staged source peak misses shortfall copies overrides final".split())
    for (lane,ingress,ceiling), policy in product(
        product(("stable","late-ref","stale-hint","burst"),(30,45),(850,1100,1350)),
        ("eager","headroom","lookahead"),
    ):
        out.writerow((lane,ingress,ceiling,policy,*replay(policy,lane,ingress,ceiling)))
