#!/usr/bin/env python3
"""Compare two TestDF20Lifecycle logs (A = control, B = candidate) epoch by epoch.

usage: summarize.py A.log B.log

Prints per-epoch optimize CPU, plan changes and pack bytes (which must match:
the plan cache must not change any plan), and lifecycle totals.
"""
import json, sys


def rows(path, kind):
    return [json.loads(l.split(' ', 1)[1]) for l in open(path) if l.startswith(kind + ' ')]


def main():
    A, B = rows(sys.argv[1], 'DF20_PHASE'), rows(sys.argv[2], 'DF20_PHASE')
    if len(A) != len(B):
        sys.exit(f'phase counts differ: {len(A)} vs {len(B)}')
    ta = tb = 0
    same = True
    for a, b in zip(A, B):
        assert (a['epoch'], a['phase']) == (b['epoch'], b['phase'])
        if not a['phase'].startswith('optimize'):
            continue
        ta += a['cpu_ns']; tb += b['cpu_ns']
        eq = a['packs'] == b['packs'] and a['report']['changes'] == b['report']['changes']
        same &= eq
        print(f"{a['epoch']:3} {a['phase']:22} nodes {a['report']['nodes']:3}  cpu {a['cpu_ns']/1e9:6.1f} -> {b['cpu_ns']/1e9:6.1f} s"
              f"  changes {a['report']['changes']}/{b['report']['changes']}  packs {'=' if eq else 'DIFF'}")
    la, lb = rows(sys.argv[1], 'DF20_LIFECYCLE')[0], rows(sys.argv[2], 'DF20_LIFECYCLE')[0]
    print(f'optimize CPU {ta/1e9:.1f} -> {tb/1e9:.1f} s ({tb/ta:.2f}x); identical plans and packs: {same}')
    for k in ('cpu_ns', 'write_amp', 'alloc', 'packs'):
        print(f'{k}: {la[k]} -> {lb[k]}')
    print(f"device write_bytes: {la['io']['write_bytes']} -> {lb['io']['write_bytes']}")


if __name__ == '__main__':
    main()
