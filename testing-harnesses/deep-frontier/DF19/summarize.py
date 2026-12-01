#!/usr/bin/env python3
"""Summarize DF19 matrix rows: one line per point, arms side by side.

usage: summarize.py ROWS.jsonl [--arms base,cand] [--class r4k] [--md]

For each (store, mix, popularity, clients, procs) point present for every
listed arm it prints ops/s, CPU ms per op and p50/p99 of the chosen request
class (default: all requests), then the candidate/base ratios. With --md
the table is Markdown.
"""
import argparse, json, statistics
from collections import defaultdict


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument('rows', nargs='+')
    ap.add_argument('--arms', default='base,inflate')
    ap.add_argument('--cls', default='all')
    ap.add_argument('--md', action='store_true')
    a = ap.parse_args()
    arms = a.arms.split(',')
    pts = defaultdict(dict)
    for path in a.rows:
        for line in open(path):
            r = json.loads(line)
            key = (r['store_label'], r['mix_label'], r['pop'], r['clients'], r['procs'])
            pts[key][r['arm']] = r
    ratios = defaultdict(list)
    sep = ' | ' if a.md else '  '
    head = ['store', 'mix', 'pop', 'c', 'P']
    for arm in arms:
        head += [f'{arm} ops/s', f'{arm} cpu/op', f'{arm} p50', f'{arm} p99']
    head += ['ops ratio', 'cpu ratio', 'p99 ratio']
    print(('| ' if a.md else '') + sep.join(head) + (' |' if a.md else ''))
    if a.md:
        print('|' + '---|' * len(head))
    for key in sorted(pts, key=lambda k: (k[0], k[1], k[2], int(k[4]), k[3])):
        got = pts[key]
        if not all(arm in got for arm in arms):
            continue
        cells = [key[0], key[1], key[2], str(key[3]), str(key[4])]
        vals = []
        for arm in arms:
            r = got[arm]
            c = r['classes'].get(a.cls)
            if c is None:
                break
            vals.append((r['ops_per_s'], r['cpu_ms_per_op'], c['p50_ms'], c['p99_ms']))
            cells += [f"{r['ops_per_s']:.0f}", f"{r['cpu_ms_per_op']:.2f}", f"{c['p50_ms']:.2f}", f"{c['p99_ms']:.1f}"]
        if len(vals) != len(arms):
            continue
        b, x = vals[0], vals[-1]
        rr = (x[0] / b[0], x[1] / b[1], x[3] / b[3])
        for i, name in enumerate(('ops', 'cpu', 'p99')):
            ratios[(key[0], name)].append(rr[i])
        cells += [f'{rr[0]:.2f}', f'{rr[1]:.2f}', f'{rr[2]:.2f}']
        print(('| ' if a.md else '') + sep.join(cells) + (' |' if a.md else ''))
    print()
    for (store, name), v in sorted(ratios.items()):
        print(f'{store:8} {name}: median {statistics.median(v):.2f}  min {min(v):.2f}  max {max(v):.2f}  n={len(v)}')


if __name__ == '__main__':
    main()
