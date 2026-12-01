#!/usr/bin/env python3
"""DF17-A calibration report from calibration.tsv (calibrate.py output).

1. Visible pack allocation: planner prediction against measured packs.
2. Whole-store allocation: prediction plus an offset for the unmodeled
   non-pack files, fitted leaving each family out (the offset of the other
   families' median), scored on the held-out family.
3. Decisions: for every pair of lanes on the same family and log, does the
   predicted order match the measured order (pairs at least one 4 KiB block
   apart in measured allocation)?
4. Read model: modeled cold 4 KiB µs against measured cold and warm p50.

usage: calib_report.py calibration.tsv [DF17 native summaries...]
"""
import csv, itertools, statistics, sys


def f(x):
    try:
        return float(x)
    except (TypeError, ValueError):
        return None


def spearman(xs, ys):
    def rank(v):
        o = sorted(range(len(v)), key=lambda i: v[i])
        r = [0.0] * len(v)
        for k, i in enumerate(o):
            r[i] = k
        return r
    rx, ry = rank(xs), rank(ys)
    mx, my = statistics.mean(rx), statistics.mean(ry)
    num = sum((a - mx) * (b - my) for a, b in zip(rx, ry))
    den = (sum((a - mx) ** 2 for a in rx) * sum((b - my) ** 2 for b in ry)) ** 0.5
    return num / den if den else float('nan')


def main():
    rows = [r for r in csv.DictReader(open(sys.argv[1]), delimiter='\t') if f(r.get('visible_alloc'))]
    for r in rows:
        r['batch'] = r['log'].split('/')[0]
        r['pred'] = f(r['pred_layout']) or f(r['pred_bytes'])
        r['packs'] = f(r['visible_packs'])
        r['alloc'] = f(r['visible_alloc'])
    out = []
    p = out.append
    n = len(rows)
    errs = [(r['packs'] - r['pred']) / r['packs'] for r in rows]
    p(f'lanes {n} from {len(set(r["batch"] for r in rows))} batches, {len(set(r["family"] for r in rows))} families')
    for lim in (0.005, 0.02, 0.10):
        p(f'  pack prediction within {lim:.1%}: {sum(abs(e) < lim for e in errs)}/{n}')
    big = [r for r, e in zip(rows, errs) if abs(e) >= 0.02]
    p(f'  >=2% misses: {len(big)}; all over-predictions: {all(r["pred"] > r["packs"] for r in big)}; '
      f'largest store among them {max(r["packs"] for r in big):.0f} B')
    p(f'  signed pack error median {statistics.median(errs):+.4f}, mean |error| {statistics.mean(abs(e) for e in errs):.4f}')
    over = [r['pred'] - r['packs'] for r in big]
    p(f'  over-prediction on those: median {statistics.median(over):.0f} B, max {max(over):.0f} B')

    # 2. leave-one-family-out whole-store calibration
    fams = sorted(set(r['family'] for r in rows))
    p('\nwhole-store allocation, leave-one-family-out offset (non-pack files)')
    raw_err, cal_err = [], []
    for fam in fams:
        train = [r['alloc'] - r['pred'] for r in rows if r['family'] != fam]
        c = statistics.median(train)
        for r in rows:
            if r['family'] == fam:
                raw_err.append(abs(r['alloc'] - r['pred']) / r['alloc'])
                cal_err.append(abs(r['alloc'] - r['pred'] - c) / r['alloc'])
    p(f'  uncalibrated mean |error| {statistics.mean(raw_err):.4f}, median {statistics.median(raw_err):.4f}')
    p(f'  held-out-family calibrated mean |error| {statistics.mean(cal_err):.4f}, median {statistics.median(cal_err):.4f}, '
      f'within 1%: {sum(e < 0.01 for e in cal_err)}/{len(cal_err)}')
    nonpack = [r['alloc'] - r['packs'] for r in rows]
    p(f'  non-pack allocation: median {statistics.median(nonpack):.0f} B, range {min(nonpack):.0f}-{max(nonpack):.0f} B')
    spread = []
    for key, grp in itertools.groupby(sorted(rows, key=lambda r: (r['log'], r['family'])), key=lambda r: (r['log'], r['family'])):
        g = [r['alloc'] - r['packs'] for r in grp]
        if len(g) > 1:
            spread.append(max(g) - min(g))
    p(f'  non-pack spread across lanes of one family: median {statistics.median(spread):.0f} B, max {max(spread):.0f} B')

    # 3. decision agreement
    agree = disagree = ties = 0
    flips = []
    for key, grp in itertools.groupby(sorted(rows, key=lambda r: (r['log'], r['run'].split('/')[1] if '/' in r['run'] else '', r['family'])),
                                      key=lambda r: (r['log'], r['family'])):
        g = list(grp)
        for a, b in itertools.combinations(g, 2):
            da, dp = a['alloc'] - b['alloc'], a['pred'] - b['pred']
            if abs(da) < 4096:
                ties += 1
            elif da * dp > 0:
                agree += 1
            else:
                disagree += 1
                flips.append((key[1], a['lane'], b['lane'], da, dp))
    p(f'\nlane-pair decisions (measured >= 1 block apart): predicted order agrees {agree}, disagrees {disagree}, ties skipped {ties}')
    for fl in flips[:12]:
        p('  flip %s %s vs %s: measured %+.0f B, predicted %+.0f B' % fl)

    # 4. read model
    pr = [(f(r['pred_cold4k_us']), f(r.get('cold4k_p50_us')), f(r.get('warm4k_p50_us'))) for r in rows]
    cold = [(a, b) for a, b, _ in pr if a and b]
    warm = [(a, c) for a, _, c in pr if a and c]
    p('\nread model (modeled cold 4 KiB µs)')
    if cold:
        p(f'  vs measured isolated cold 4 KiB p50 ({len(cold)} lanes): spearman {spearman(*zip(*cold)):.3f}, '
          f'median measured/modeled {statistics.median(b / a for a, b in cold):.2f}')
    if warm:
        p(f'  vs measured warm 4 KiB p50 ({len(warm)} lanes): spearman {spearman(*zip(*warm)):.3f}, '
          f'median measured/modeled {statistics.median(b / a for a, b in warm):.2f}')
    # 5. transition writes
    w = [(f(r['pred_write']), f(r['io_write'])) for r in rows if f(r.get('pred_write')) and f(r.get('io_write')) and f(r.get('applied'))]
    if w:
        ratios = sorted(b / a for a, b in w)
        p(f'\ntransition writes, {len(w)} lanes that published: measured device writes / planned write bytes '
          f'median {statistics.median(ratios):.2f}, p10 {ratios[len(ratios) // 10]:.2f}, p90 {ratios[len(ratios) * 9 // 10]:.2f}; '
          f'spearman {spearman(*zip(*w)):.3f}')
    print('\n'.join(out))


if __name__ == '__main__':
    main()
