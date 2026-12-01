#!/usr/bin/env python3
"""DF17 native lifecycle report from summarize.py native output.

Per family and lane: visible and pruned-survivor allocation (and their
change against the `oldest` incumbent), the survivor after replanning and
what replanning wrote, warm and cold 4 KiB p50, planner CPU and heap, and
the planner's survivor prediction against the measured pruned packs.

usage: native_report.py native.tsv
"""
import csv, sys


def f(x):
    try:
        return float(x)
    except (TypeError, ValueError):
        return None


def pct(a, b):
    return '' if a is None or b in (None, 0) else f'{a / b - 1:+.1%}'


def main():
    rows = list(csv.DictReader(open(sys.argv[1]), delimiter='\t'))
    by = {(r['family'], r['lane']): r for r in rows}
    fams = list(dict.fromkeys(r['family'] for r in rows))
    hdr = ('family', 'lane', 'visible', 'dV', 'pruned', 'dP', 'replanned', 'rp_write_MB', 'warm4k_ms', 'warm64k_ms',
           'pruned_cold4k_ms', 'pruned_warm4k_ms', 'opt_cpu_s', 'heap_mib', 'pred_surv_err')
    print('\t'.join(hdr))
    pred = []
    for fam in fams:
        base = by.get((fam, 'oldest'), {})
        for lane in ('cdc', 'oldest', 'forbid', 'w0.5', 'w1'):
            r = by.get((fam, lane))
            if not r:
                continue
            v, p = f(r.get('visible')), f(r.get('pruned'))
            err = ''
            if f(r.get('pred_survivor')) and f(r.get('pruned_packs')):
                e = (f(r['pred_survivor']) - f(r['pruned_packs'])) / f(r['pruned_packs'])
                err = f'{e:+.2%}'
                pred.append(e)
            rp = f(r.get('rp_write'))
            print('\t'.join(str(x) for x in (
                fam, lane, r.get('visible', ''), pct(v, f(base.get('visible'))) if lane != 'oldest' else '',
                r.get('pruned', ''), pct(p, f(base.get('pruned'))) if lane != 'oldest' else '',
                r.get('rp_replanned', ''), '' if rp is None else f'{rp / 1e6:.1f}',
                (r.get('visible_warm_range4_p50_ms') or '')[:5], (r.get('visible_warm_range64_p50_ms') or '')[:5],
                (r.get('pruned_cold_range4_p50_ms') or '')[:5], (r.get('pruned_warm_range4_p50_ms') or '')[:5],
                (r.get('cpu_s') or '')[:6], r.get('heap_peak_mib', ''), err)))
    if pred:
        a = sorted(abs(e) for e in pred)
        print(f'\nsurvivor prediction vs pruned packs: {len(a)} lanes, median |error| {a[len(a) // 2]:.2%}, '
              f'max {a[-1]:.2%}, within 1%: {sum(x < 0.01 for x in a)}')


if __name__ == '__main__':
    main()
