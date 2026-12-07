#!/usr/bin/env python3
"""Online packing on fixed native LR254/LR255 receipts, no fitted thresholds."""
import collections
import itertools
import json
import sys

from lifetime_placement import schedule, prepare, simulate

POLICIES = {
    "order": ("order", "order"),
    "freshPrior": ("prior", "order"),
    "freshSize": ("size", "order"),
    "freshPriorSize": ("priorSize", "order"),
    "carryAge": ("order", "age"),
    "freshPriorCarryAge": ("prior", "age"),
    "freshSizeCarryAge": ("size", "age"),
    "freshPriorSizeCarryAge": ("priorSize", "age"),
}


def decorate(sequence, steps):
    prior = collections.defaultdict(set)
    history = collections.defaultdict(list)
    decorated = []
    for event, (incoming, live, seen, roots) in zip(sequence, steps):
        family = event["family"]
        previous = prior[family].intersection(incoming)
        ages = collections.Counter()
        # How many contiguous *previous* snapshots in a live owner's
        # family contained a digest. The current arrival does not add age.
        for k, series in history.items():
            survived = set(live)
            for versions in reversed(series):
                survived.intersection_update(versions)
                for chunk in survived:
                    ages[(k, chunk)] += 1
                if not survived:
                    break
        aged = {k for (family_key, k), n in ages.items()
                if n >= 2 and live.get(k) in (family_key, "shared")}
        decorated.append((incoming, live, roots, previous, aged))
        prior[family].update(incoming)
        history[family].append(set(incoming))
    return decorated


def replay(steps, w, stored, margin, capacity, threshold, fresh_policy, carry_policy):
    def size(pack):
        return margin + sum(w[k] for k in pack)

    def size_class(k):
        n = stored[k]
        return 0 if n < 4096 else 1 if n < 16384 else 2

    def allocate(keys, classifier):
        buckets = collections.defaultdict(list)
        for k in keys:
            buckets[classifier(k)].append(k)
        result = []
        for key in sorted(buckets):
            pending = []
            occupied = margin
            for k in buckets[key]:
                assert margin + w[k] <= capacity
                if pending and occupied + w[k] > capacity:
                    result.append(pending)
                    pending, occupied = [], margin
                pending.append(k)
                occupied += w[k]
            if pending:
                result.append(pending)
        return result, len(buckets)

    packs = []
    write_fresh = write_carry = peak = visits = cleaned = 0
    fresh_n = fresh_ever = fresh_groups = carry_groups = carry_n = carry_aged = 0
    for incoming, owners, roots, previous, aged in steps:
        live = set(owners)
        present = {k for pack in packs for k in pack}
        missing = [k for k in incoming if k not in present]
        fresh_n += len(missing)
        fresh_ever += sum(k in previous for k in missing)

        def fresh(k):
            if fresh_policy == "prior": return (int(k in previous),)
            if fresh_policy == "size": return (size_class(k),)
            if fresh_policy == "priorSize": return (int(k in previous), size_class(k))
            return (0,)

        new, count = allocate(missing, fresh)
        fresh_groups += count
        packs += new
        write_fresh += sum(map(size, new))
        current = sum(map(size, packs))
        keep, carry = [], []
        for pack in packs:
            if threshold is None or (
                100 * sum(w[k] for k in pack if k not in live)
                < threshold * (size(pack) - margin)
            ):
                keep.append(pack)
            else:
                cleaned += 1
                carry.extend(k for k in pack if k in live)
        carry_n += len(carry)
        carry_aged += sum(k in aged for k in carry)
        new, count = allocate(carry, lambda k: (int(k in aged),) if carry_policy == "age" else (0,))
        carry_groups += count
        rewrite = sum(map(size, new))
        write_carry += rewrite
        peak = max(peak, current + rewrite)
        packs = keep + new
        locator = {k: index for index, pack in enumerate(packs) for k in pack}
        assert len(locator) == sum(map(len, packs)) and live <= locator.keys()
        visits += sum(len({locator[k] for k in root}) for root in roots)
    return dict(ingest_B=write_fresh, rewrite_B=write_carry, published_write_B=write_fresh + write_carry,
                peak_B=peak, root_packs=visits, cleaned_packs=cleaned, final_B=sum(map(size, packs)),
                fresh_n=fresh_n, fresh_ever_seen_n=fresh_ever, fresh_groups=fresh_groups,
                carry_n=carry_n, carry_aged_n=carry_aged, carry_groups=carry_groups)


def main(path):
    with open(path) as file:
        data = [json.loads(line) for line in file]
    assert len(data) == 8
    (fixed,) = {r["fixed"] for r in data}
    (per,) = {r["perrecord"] for r in data}
    stored = {}
    for row in data:
        for rec in row["records"]:
            assert stored.setdefault(rec["id"], rec["stored"]) == rec["stored"]
    w = {rec: n + per for rec, n in stored.items()}
    for order, retain in itertools.product(("interleaved", "serial"), (1, 2, 3)):
        sequence = schedule(data, order)
        prior_steps = prepare(sequence, retain)
        steps = decorate(sequence, prior_steps)
        for capacity, threshold in itertools.product((512 << 10, 2 << 20, 8 << 20), (25, 50, 75, None)):
            for label, (fresh, carry) in POLICIES.items():
                r = replay(steps, w, stored, fixed, capacity, threshold, fresh, carry)
                if threshold is not None and label == "order":
                    ref = simulate(prior_steps, w, fixed, capacity, threshold, "order")
                    assert all(r[key] == ref[key] for key in (
                        "ingest_B", "rewrite_B", "published_write_B", "peak_B", "root_packs", "cleaned_packs"))
                    assert r["final_B"] == ref["last"]["allocated"]
                if threshold is None:
                    assert r["rewrite_B"] == 0
                print(json.dumps(dict(order=order, retain=retain, target_B=capacity,
                                      dead_pct=threshold, policy=label, **r), sort_keys=True))

if __name__ == "__main__":
    main(sys.argv[1])
