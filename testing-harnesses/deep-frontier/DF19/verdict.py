#!/usr/bin/env python3
"""Apply the FROZEN.md rules to the two held-out confirmation repetitions.

usage: verdict.py REP1_ROWS.jsonl REP2_ROWS.jsonl [--base base] [--cand frozen]

Prints one table row per (store, point) with the repetition-mean ratios and,
per store, each rule with its value and PASS/FAIL.
"""
import argparse, json, statistics
from collections import defaultdict


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument('reps', nargs=2)
    ap.add_argument('--base', default='base')
    ap.add_argument('--cand', default='frozen')
    a = ap.parse_args()
    runs = defaultdict(list)  # (store, label, pop, clients, arm) -> rows
    for path in a.reps:
        for line in open(path):
            r = json.loads(line)
            runs[(r['store_label'], r['mix_label'], r['pop'], r['clients'], r['arm'])].append(r)
    mean = lambda rows, f: statistics.mean(f(r) for r in rows)
    stores = defaultdict(list)
    print('| store | point | clients | base ops/s | cand ops/s | ops ratio | CPU/req ratio | p99 ratio |')
    print('|---|---|---:|---:|---:|---:|---:|---:|')
    for (store, label, pop, clients, arm), rows in sorted(runs.items()):
        if arm != a.base:
            continue
        cand = runs.get((store, label, pop, clients, a.cand))
        if not cand or len(rows) != 2 or len(cand) != 2:
            print(f'| {store} | {label} | {clients} | incomplete | | | | |')
            continue
        bo, co = mean(rows, lambda r: r['ops_per_s']), mean(cand, lambda r: r['ops_per_s'])
        bc, cc = mean(rows, lambda r: r['cpu_ms_per_op']), mean(cand, lambda r: r['cpu_ms_per_op'])
        bp, cp = mean(rows, lambda r: r['classes']['all']['p99_ms']), mean(cand, lambda r: r['classes']['all']['p99_ms'])
        errs = sum(r['errors'] + (r['exit'] != 0) for r in rows + cand)
        stores[store].append((co / bo, cc / bc, cp / bp, errs))
        print(f'| {store} | {label} | {clients} | {bo:.0f} | {co:.0f} | {co / bo:.2f} | {cc / bc:.2f} | {cp / bp:.2f} |')
    print()
    for store, pts in sorted(stores.items()):
        ops, cpu, p99, errs = zip(*pts)
        rules = [
            ('1 exact (failed requests/runs)', sum(errs), sum(errs) == 0),
            ('2 median ops ratio >= 1.10', statistics.median(ops), statistics.median(ops) >= 1.10),
            ('3 min ops ratio >= 0.90', min(ops), min(ops) >= 0.90),
            ('4 median CPU/req ratio <= 0.90', statistics.median(cpu), statistics.median(cpu) <= 0.90),
            ('5a median p99 ratio <= 1.00', statistics.median(p99), statistics.median(p99) <= 1.00),
            ('5b max p99 ratio <= 1.25', max(p99), max(p99) <= 1.25),
        ]
        for name, v, ok in rules:
            print(f'{store:6} rule {name}: {v:.2f} {"PASS" if ok else "FAIL"}  (n={len(pts)})')


if __name__ == '__main__':
    main()
