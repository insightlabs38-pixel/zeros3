"""Price logical-chain vs active-attempt hedge limits. Not a service simulator."""
import heapq
import json
import math
import random

TRIALS = 1024
PAGE_BYTES = 1 << 14
MODES = ("chain2", "attempt2-chain8", "attempt2-chain8-metered", "attempt2-chain8-separate")
CASES = ("independent-transient", "local-persistent-mixed", "origin-outage", "no-error")
SHAPES = ("quiet", "staggered", "burst")


def population(case, shape, trial):
    r = random.Random(trial)
    out = []
    for i in range(24):
        eligible = i * 23 if shape == "staggered" else (i // 6) * 37 if shape == "burst" else i * 600
        home = eligible + r.randint(180, 340)
        health = "healthy"
        if case == "origin-outage":
            health = "local"
        elif case == "local-persistent-mixed" and i % 3 == 0:
            health = "local"
        elif case == "independent-transient" and i % 3 == 0:
            health = "transient"
        fails = [health == "local" or health == "transient" and j == 0 for j in range(5)]
        # Equal jitter, 50->400ms before jitter, as in the pinned owner.
        jitter = [r.randrange((50 << j) // 2, (50 << j) + 1) for j in range(4)]
        out.append((eligible, home, fails, jitter, r.randint(4, 12), health))
    return out


def run(pop, mode):
    chain_cap = 2 if mode == "chain2" else 8
    metered = mode.endswith("-metered")
    separate = mode.endswith("-separate")
    events = []
    active, chains = set(), set()
    attempts, result, first = {}, {}, set()
    retry_tokens, retry_tick = 3, 0
    tokens, tick, sends, idle_denials, peaks = 4, 0, 0, 0, [0, 0]
    for i, (eligible, home, *_) in enumerate(pop):
        heapq.heappush(events, (home, 0, i))
        heapq.heappush(events, (eligible, 3, i))

    def abandon(i):
        active.discard(i)
        chains.discard(i)

    def begin(t, i):
        nonlocal tokens, tick, retry_tokens, retry_tick, sends
        if len(active) >= 2:
            abandon(i)
            return
        if metered:
            delta = (t - tick) // 45
            if delta:
                tokens = min(4, tokens + delta)
                tick += delta * 45
            if not tokens:
                abandon(i)
                return
            tokens -= 1
        if separate and i in attempts:
            delta = (t - retry_tick) // 45
            if delta:
                retry_tokens = min(3, retry_tokens + delta)
                retry_tick += delta * 45
            if not retry_tokens:
                abandon(i)
                return
            retry_tokens -= 1
        if i not in attempts:
            first.add(i)
        attempts[i] = attempts.get(i, 0) + 1
        sends += 1
        active.add(i)
        peaks[0] = max(peaks[0], len(chains))
        peaks[1] = max(peaks[1], len(active))
        heapq.heappush(events, (t + pop[i][4], 1, i))

    while events:
        t, kind, i = heapq.heappop(events)
        if i in result:
            continue
        eligible, home, fails, jitter, latency, health = pop[i]
        if kind == 0:
            result[i] = t
            abandon(i)
        elif kind == 1:
            assert i in active
            active.remove(i)
            n = attempts[i]
            if not fails[n - 1]:
                result[i] = t
                abandon(i)
            elif n == 5:
                abandon(i)
            else:
                heapq.heappush(events, (t + jitter[n - 1], 2, i))
        elif kind == 2:
            assert i in chains and i not in active
            begin(t, i)
        else:
            if len(chains) >= chain_cap or len(active) >= 2:
                idle_denials += int(len(active) < 2)
                continue
            chains.add(i)
            begin(t, i)
    assert len(result) == len(pop) and not active and not chains
    assert all(1 <= n <= 5 for n in attempts.values()) and max(peaks) <= chain_cap
    healthy = [result[i] - p[0] for i, p in enumerate(pop) if p[-1] == "healthy"]
    return healthy, sum(result[i] < p[1] for i, p in enumerate(pop)), sends, len(first), idle_denials, peaks


def summary(case, shape, mode):
    vals = [run(population(case, shape, i), mode) for i in range(TRIALS)]
    healthy = sorted(x for v in vals for x in v[0])
    return dict(case=case, shape=shape, mode=mode, trials=TRIALS,
                healthy_p95_ms=healthy[math.ceil(len(healthy)*.95)-1] if healthy else None,
                wins=sum(v[1] for v in vals), attempts=sum(v[2] for v in vals),
                first_attempts=sum(v[3] for v in vals), idle_denials=sum(v[4] for v in vals),
                requested_bytes=sum(v[2] for v in vals)*PAGE_BYTES,
                peak_chains=max(v[5][0] for v in vals), peak_active=max(v[5][1] for v in vals))


for case in CASES:
    for shape in SHAPES:
        rows = [summary(case, shape, mode) for mode in MODES]
        assert all(row["peak_active"] <= 2 for row in rows)
        if case == "origin-outage":
            assert all(row["wins"] == 0 for row in rows)
        if case == "no-error":
            assert rows[0]["attempts"] == rows[1]["attempts"] == rows[0]["wins"] == rows[1]["wins"]
            assert rows[0]["idle_denials"] == rows[1]["idle_denials"] == 0
        for row in rows:
            print(json.dumps(row, sort_keys=True))
