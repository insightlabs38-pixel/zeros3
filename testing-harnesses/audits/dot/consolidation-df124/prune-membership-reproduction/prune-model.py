"""Model-only equivalence of retirement digest selection."""
import random

def incumbent(kept, dropped, current, failed):
    if failed:
        return [0]
    live = set(kept)
    if current is not None:
        live.add(current)
    return [d for d in dropped if d == 0 or d not in live]

def candidate(kept, dropped, current, failed):
    if len(dropped) == 1:
        d = dropped[0]
        if failed or d == 0:
            return [0]
        if current == d or d in kept:
            return []
        return [d]
    if len(dropped) > len(kept)//4:
        return incumbent(kept,dropped,current,failed)
    if failed:
        return [0]
    missing = set(dropped) - {0,current}
    live = (set(dropped) - {0}) & {current}
    for d in kept:
        if not missing:
            break
        if d in missing:
            live.add(d)
            missing.remove(d)
    return [d for d in dropped if d not in live]

rng=random.Random(5043)
for i in range(100_000):
    kept = [rng.randrange(32) for _ in range(rng.randrange(65))]
    drops = [rng.randrange(32) for _ in range(rng.randrange(1,17))]
    current = rng.choice([None]+list(range(32)))
    failed = rng.randrange(29)==0
    args = kept,drops,current,failed
    assert incumbent(*args) == candidate(*args), (i,args)
print("100000 deterministic model rows; identical ordered retirement results")
