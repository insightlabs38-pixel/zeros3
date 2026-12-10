#!/usr/bin/env python3
"""detect-report.py ROOT_EV AUTH_TSV RACE_TSV SETDIR... > detection.tsv

One row per mutant: verdict from eval-mutant.sh, C1 cost measured (process CPU, wall), and the selected share of
  root:  test seconds of a full strict root run at the pin (ROOT_EV, t1run evidence)  -- measured incumbent
  authority / authority-race:  test seconds of the DF64 lanes (t1run summary tsv)    -- modeled: selection applied
         to those lanes was never run, the share says what C1 would keep of them.
Cost is per-test CPU summed over results (cached passes keep their original CPU); wall only for fully fresh,
uncut runs. A last row per set sums the measured CPU of C1 runs and of the incumbent (one full root run per mutant).
"""
import json, os, sys


def tsv_seconds(path):
    out = {}
    for line in open(path):
        if line.startswith('#'):
            continue
        f = line.rstrip('\n').split('\t')
        if len(f) >= 3:
            try:
                out[f[1]] = float(f[2])
            except ValueError:
                pass
    return out


def main():
    root_ev = json.load(open(sys.argv[1]))
    root = {r['test']: r.get('seconds', 0.0) for r in root_ev['results']}
    tcpu = lambda ev: sum(r.get('cpu_seconds', 0) or 0 for r in ev['results'])
    root_cpu = tcpu(root_ev)  # per-test CPU: comparable even when a run reused cached passes
    root_wall = root_ev['wall_seconds']
    lanes = {'auth': tsv_seconds(sys.argv[2]), 'race': tsv_seconds(sys.argv[3])}
    tot = {'root': sum(root.values()), **{k: sum(v.values()) for k, v in lanes.items()}}
    print('# set\tmutant\tverdict\tselected\troot_share\tauth_share_modeled\trace_share_modeled\tc1_test_cpu\tc1_wall\t'
          'incumbent_test_cpu\tincumbent_wall\tc1_fail\tcomp_fail')
    for setdir in sys.argv[4:]:
        name = os.path.basename(setdir.rstrip('/'))
        sums = [0, 0.0, 0.0, 0.0, 0.0]
        for m in sorted(os.listdir(setdir)):
            rt = os.path.join(setdir, m, 'result.tsv')
            if not os.path.exists(rt):
                continue
            f = open(rt).read().rstrip('\n').split('\t')
            kv = dict(x.split('=', 1) for x in f[2:] if '=' in x)
            sel = set()
            c1 = os.path.join(setdir, m, 'c1.txt')
            if os.path.exists(c1):
                sel = {l.strip() for l in open(c1) if l.strip()}
            share = lambda d, k: '%.1f%%' % (100 * sum(d.get(t, 0) for t in sel) / tot[k]) if tot[k] else '-'
            c1cpu, c1wall, reused = 0.0, float(kv.get('c1_wall', 0) or 0), 0
            evp = os.path.join(setdir, m, 'c1-ev.json')
            if os.path.exists(evp):  # the complement run only answers whether the incumbent detects
                ev = json.load(open(evp))
                c1cpu, reused = tcpu(ev), ev.get('reused', 0)
            if reused or kv.get('c1_capped') == '1':
                c1wall = float('nan')  # wall of a run that reused cached passes or was cut is not a cost
            print('\t'.join([name, m, f[1], str(len(sel)), share(root, 'root'), share(lanes['auth'], 'auth'),
                             share(lanes['race'], 'race'), '%.0f' % c1cpu, ('%.0f' % c1wall if c1wall == c1wall else 'n/a'), '%.0f' % root_cpu,
                             '%.0f' % root_wall, kv.get('c1_fail', '-'), kv.get('comp_fail', '-')]))
            sums[0] += 1; sums[1] += c1cpu; sums[2] += c1wall if c1wall == c1wall else 0; sums[3] += root_cpu; sums[4] += root_wall
        if sums[0]:
            print('\t'.join([name, 'TOTAL', '-', '-', '%.1f%% of incumbent cpu' % (100 * sums[1] / sums[3]), '-', '-',
                             '%.0f' % sums[1], '%.0f' % sums[2], '%.0f' % sums[3], '%.0f' % sums[4], '-', '-']))


if __name__ == '__main__':
    main()
