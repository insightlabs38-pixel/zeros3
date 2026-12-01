#!/usr/bin/env python3
"""Apply the frozen DF17 rules (FROZEN.md) to summarize.py native outputs.

usage: verdict.py A.tsv B.tsv
A.tsv: acquisition A native lifecycle plus the store run; B.tsv: the same
runs of acquisition B. Prints every rule with its cells and PASS/FAIL.
"""
import csv, sys

BLOCK = 4096


def f(x):
    try:
        return float(x)
    except (TypeError, ValueError):
        return None


def load(p):
    return {(r['family'], r['lane']): r for r in csv.DictReader(open(p), delimiter='\t')}


def main():
    A, B = load(sys.argv[1]), load(sys.argv[2])
    fams = list(dict.fromkeys(k[0] for k in A))
    single = [x for x in fams if x != 'store']
    planned = ('oldest', 'forbid', 'w0.5', 'w1')
    comp = [x for x in single if any((f(A[(x, l)].get('deltas')) or 0) > 0 for l in planned if (x, l) in A)]
    print(f'compressible families: {", ".join(comp)}')
    life = lambda r: f(r['visible']) + f(r['pruned'])
    verdicts = {}

    # R1
    ok, strong = True, []
    print('\nR1 lifecycle vs incumbent: w1 visible+pruned vs oldest')
    for x in fams:
        w, o = life(A[(x, 'w1')]), life(A[(x, 'oldest')])
        d = w / o - 1
        print(f'  {x:14s} w1 {w:>12.0f} oldest {o:>12.0f} {d:+.2%}')
        ok &= w <= o + BLOCK
        if (x in comp or x == 'store') and d <= -0.02:
            strong.append(x)
    verdicts['R1'] = ok and len(strong) >= 2
    print(f'  >=2% smaller on: {strong}')

    # R2
    print('\nR2 pricing vs forbidding')
    ok = True
    if ('store', 'w1') in A:
        s, fb = A[('store', 'w1')], A[('store', 'forbid')]
        for st in ('visible', 'pruned'):
            print(f'  store {st}: w1 {f(s[st]):.0f} forbid {f(fb[st]):.0f} {f(s[st]) / f(fb[st]) - 1:+.2%}')
            ok &= f(s[st]) <= f(fb[st]) + BLOCK
    else:
        ok = False
        print('  store: NOT RUN')
    for x in single:
        w, fb = life(A[(x, 'w1')]), life(A[(x, 'forbid')])
        print(f'  {x:14s} w1/forbid visible+pruned {w / fb - 1:+.2%}')
        ok &= w <= 1.02 * fb
    verdicts['R2'] = ok

    # R3
    print('\nR3 prediction: max(2%, 16 KiB) of measured visible and pruned packs')
    ok, worst = True, []
    for (x, l), r in A.items():
        if l not in planned:
            continue
        for pk, mk in (('pred_visible', 'visible_packs'), ('pred_survivor', 'pruned_packs')):
            p, m = f(r.get(pk)), f(r.get(mk))
            if p is None or m is None:
                continue
            err = abs(p - m)
            good = err <= max(0.02 * m, 16384)
            ok &= good
            worst.append((err / m, x, l, pk, p, m, good))
    worst.sort(reverse=True)
    for e in worst[:6]:
        print('  %.2f%% %s %s %s predicted %.0f measured %.0f %s' % (100 * e[0], *e[1:6], 'ok' if e[6] else 'FAIL'))
    print(f'  {len(worst)} predictions, {sum(e[6] for e in worst)} within tolerance')
    verdicts['R3'] = ok

    # R4
    print('\nR4 access: w1 warm p50 <= 1.5x oldest (compressible families)')
    ok, missing = True, 0
    for x in comp:
        for st in ('visible', 'pruned'):
            for k in ('range4', 'range64'):
                key = f'{st}_warm_{k}_p50_ms'
                w, o = f(A[(x, 'w1')].get(key)), f(A[(x, 'oldest')].get(key))
                if w is None or o is None:
                    print(f'  {x} {key}: NOT RUN')
                    missing += 1
                    continue
                good = w <= 1.5 * o
                ok &= good
                if not good or w > o:
                    print(f'  {x:14s} {key}: w1 {w:.3f} oldest {o:.3f} ({w / o:.2f}x) {"ok" if good else "FAIL"}')
    verdicts['R4'] = 'NOT RUN' if missing else ok

    # R5
    print('\nR5 planner resources: CPU <= 1.5x, peak heap <= 1.25x + 64 MiB')
    ok = True
    for x in single:
        w, o = A[(x, 'w1')], A[(x, 'oldest')]
        c = f(w['cpu_s']) / max(f(o['cpu_s']), 1e-9)
        h, ho = f(w.get('heap_peak_mib')), f(o.get('heap_peak_mib'))
        good = c <= 1.5 and (h is None or h <= 1.25 * ho + 64)
        ok &= good
        print(f'  {x:14s} cpu {f(w["cpu_s"]):7.2f}s vs {f(o["cpu_s"]):7.2f}s ({c:.2f}x) heap {h} vs {ho} {"ok" if good else "FAIL"}')
    verdicts['R5'] = ok

    # R6
    print('\nR6 reproduction: every allocation cell of B within 4 KiB of A')
    ok, n, bad = True, 0, []
    for k, ra in A.items():
        rb = B.get(k)
        if rb is None:
            bad.append((k, 'missing in B'))
            ok = False
            continue
        for st in ('visible', 'snapshot', 'pruned', 'replanned'):
            if f(ra.get(st)) is None:
                continue
            n += 1
            if f(rb.get(st)) is None or abs(f(ra[st]) - f(rb[st])) > BLOCK:
                bad.append((k, st, ra.get(st), rb.get(st)))
                ok = False
    print(f'  {n} cells compared, {len(bad)} outside: {bad[:8]}')
    verdicts['R6'] = ok

    print('\nVERDICT ' + ' '.join(f'{k}={v if isinstance(v, str) else ("PASS" if v else "FAIL")}' for k, v in verdicts.items()))


if __name__ == '__main__':
    main()
