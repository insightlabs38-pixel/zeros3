#!/usr/bin/env python3
"""Scores interleaved runs (FROZEN.md): median over rounds of warm-pass p50, CPU/read, alloc/read. Usage: score39.py OUTDIR PAIR..."""
import sys, os, re, statistics as st
out = sys.argv[1]
def parse(p):
    r = {}
    for line in open(p):
        if not line.startswith('F39READ'): continue
        f = line.rstrip('\n').split('\t')
        if f[2] != 'warm': continue
        kv = dict(x.split('=', 1) for x in f[3:] if '=' in x and ' ' not in x)
        n = int(kv['n']); r[f[1]] = (int(kv['p50_us']), float(kv['cpu_s']) / n * 1e3, int(kv['alloc']) / n / 1e6, kv['capped'])
    return r
for pair in sys.argv[2:]:
    b, c = pair.split(':')
    A = [parse(os.path.join(out, f'ab-A{i}.{b}.txt')) for i in (1, 2, 3)]
    B = [parse(os.path.join(out, f'ab-B{i}.{c}.txt')) for i in (1, 2)]
    print(f'## {b} vs {c}')
    print('class | base p50 us | cand p50 us | p50 ratio | base cpu ms/read | cand | base MB/read | cand | A/A p50 (A1+A2 vs A3)')
    for cl in A[0]:
        m = lambda xs, k: st.median(x[cl][k] for x in xs)
        a, bb = [m(A[:2], k) for k in range(3)], [m(B, k) for k in range(3)]
        aa = A[2][cl][0] / max(1, a[0])
        print(f'{cl} | {a[0]:.0f} | {bb[0]:.0f} | {a[0]/max(1,bb[0]):.2f}x | {a[1]:.3f} | {bb[1]:.3f} | {a[2]:.2f} | {bb[2]:.2f} | {aa:.2f}')
