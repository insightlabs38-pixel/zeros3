#!/usr/bin/env python3
"""F36 proof freshness economics, simulated over the scored lifecycles.

Every remote object is proved at birth by the offload read-back (a full GET
that checks the SHA-256). After that a refresh policy keeps proofs fresh:

  rotate A    oldest proof first, every object proved again when its proof
              reaches A weeks: max age is A by construction.
  random A,e  each object proved with probability p each week, p chosen so
              that P(age > A) <= e at steady state: p = 1 - e**(1/A).
  budget f    oldest-first with a fixed weekly byte budget of f * (live bytes / A).
  list        a LIST each week: zero payload bytes, proves presence and size
              only (F36 proof test: silent corruption passes it).

Rewrites by the cleaner give a free proof (the new object's read-back).
A full proof is a GET of the whole object; a range proof reads R random
64 KiB ranges and checks them against the per-record hashes (detects a lost
object and damage covering a range, not a few flipped bytes elsewhere).
Costs are priced with cost.PRICES; storage cost of the same run for scale.
"""
import sys, json, collections, math
import cost

def lifetimes(steps):
    life = {}
    for d in steps:
        for o in d.get('Objs') or []:
            k = (o['K'], o['S'])
            if k not in life:
                life[k] = [d['Step'], d['Step'], o['S']]
            life[k][1] = d['Step']
    return life, steps[-1]['Step']

def simulate(life, last, mode, A, eps=0.01, frac=1.0, ranges=0, tail=26):
    """Weekly proof work over the run plus `tail` quiet weeks.
    Returns totals: get requests, bytes, and age statistics."""
    horizon = last + tail
    objs = [(b, (d if d < last else horizon), s) for b, d, s in life.values()]
    proved = {i: b for i, (b, d, s) in enumerate(objs)}
    gets = byts = 0
    ages = []
    p = 1 - eps ** (1 / A)
    import random
    rng = random.Random(1)
    for w in range(min(b for b, _, _ in objs) + 1, horizon + 1):
        alive = [i for i, (b, d, s) in enumerate(objs) if b < w <= d]
        if mode == 'rotate':
            todo = [i for i in alive if w - proved[i] >= A]
        elif mode == 'random':
            todo = [i for i in alive if rng.random() < p]
        elif mode == 'budget':
            live = sum(objs[i][2] for i in alive)
            budget = frac * live / A
            todo = []
            for i in sorted(alive, key=lambda i: proved[i]):
                if budget <= 0:
                    break
                todo.append(i)
                budget -= objs[i][2]
        else:  # list: no payload proof
            todo = []
        for i in todo:
            proved[i] = w
            if ranges:
                n = min(ranges, max(1, objs[i][2] // 65536))
                gets += n
                byts += n * min(65536, objs[i][2])
            else:
                gets += 1
                byts += objs[i][2]
        for i in alive:
            ages.append((w - proved[i], objs[i][2]))
    tot = sum(s for _, s in ages) or 1
    ages.sort()
    def q(f):
        acc = 0
        for a, s in ages:
            acc += s
            if acc >= f * tot:
                return a
        return ages[-1][0]
    over = sum(s for a, s in ages if a > A) / tot
    return dict(gets=gets, bytes=byts, p50=q(.5), p99=q(.99), max=ages[-1][0], over=over, weeks=horizon - min(b for b, _, _ in objs))

def price_proof(r, P, lists):
    return r['gets'] * P['get'] + r['bytes'] / cost.GB * (P['e'] + P['r']) + lists * P['put']

if __name__ == '__main__':
    runs, _ = cost.load([a for a in sys.argv[1:] if '=' not in a])
    want = set((a.split('=')[1] for a in sys.argv if a.startswith('arm=')))
    out = []
    for k in sorted(runs, key=str):
        tag, wl, seed, arm = k
        if want and arm not in want:
            continue
        life, last = lifetimes(runs[k])
        for mode, A, extra in [('rotate', 4, {}), ('rotate', 13, {}), ('random', 13, {}), ('budget', 13, dict(frac=0.5)),
                               ('rotate', 13, dict(ranges=4)), ('list', 13, {})]:
            r = simulate(life, last, mode, A, **extra)
            name = f"{mode}{A}" + (f"-f{extra['frac']}" if 'frac' in extra else '') + (f"-r{extra['ranges']}" if 'ranges' in extra else '')
            row = dict(tag=tag, workload=wl, seed=seed, arm=arm, policy=name, **r)
            for pn, P in cost.PRICES.items():
                st = cost.price(runs[k], P)['storage']
                row[pn] = price_proof(r, P, r['weeks']) / st
            out.append(row)
            print(json.dumps(row))
