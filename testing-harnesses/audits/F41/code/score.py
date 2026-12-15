#!/usr/bin/env python3
"""Score held-out runs per SPEC.md: per-round cand/pin and pinAA/pin ratios, medians, digest gate, bytes."""
import re, sys, statistics, collections
PH = ['fork', 'restore-s1', 'restore-s1-rerun', 'fork-via-snapshot', 'fork-delete-prune', 'snap-s2', 'snap-fork', 'reopen']
for path in sys.argv[1:]:
    runs = collections.defaultdict(dict)  # (round, arm) -> phase -> fields
    for line in open(path):
        f = dict(re.findall(r'(\w+)=(\S+)', line))
        m = re.search(r'label=(\S+) round=(\d+)', line)
        if not m or 'phase' not in f:
            continue
        runs[(int(m.group(2)), f['arm'])][f['phase']] = f
    print(f'== {path}')
    bad = [l for l in open(path) if 'FAIL' in l or 'panic' in l]
    digests = collections.defaultdict(set)
    for (r, a), ph in runs.items():
        for p, f in ph.items():
            if 'state' in f:
                digests[p].add(f['state'])
    gate = all(len(v) == 1 for v in digests.values()) and not bad
    print(f'  H3 gate: {"PASS" if gate else "FAIL"} digests={dict((k, len(v)) for k, v in digests.items())} fail_lines={len(bad)}')
    rounds = sorted({r for r, _ in runs})
    def dbytes(f):
        return int(f.get('dbytes', '0').lstrip('+'))
    for p in PH:
        rc, ra, pw, cw, rb = [], [], [], [], []
        for r in rounds:
            try:
                pin, cand, aa = runs[(r, 'pin')][p], runs[(r, 'cand')][p], runs[(r, 'pinAA')][p]
            except KeyError:
                continue
            P, C, A = float(pin['wall_ms']), float(cand['wall_ms']), float(aa['wall_ms'])
            rc.append(C / P); ra.append(A / P); pw.append(P); cw.append(C)
            if dbytes(pin):
                rb.append(dbytes(cand) / dbytes(pin))
        if not rc:
            continue
        print(f'  {p:18s} pin_ms={statistics.median(pw):9.1f} cand_ms={statistics.median(cw):8.1f} '
              f'cand/pin={statistics.median(rc):.3f} [{min(rc):.3f},{max(rc):.3f}] pinAA/pin={statistics.median(ra):.3f} [{min(ra):.3f},{max(ra):.3f}]'
              + (f' bytes cand/pin={statistics.median(rb):.4f}' if rb else ''))
        rq = [(runs[(r, a)][p].get('reqs_per_key')) for r in rounds[:1] for a in ('pin', 'cand') if p in runs[(r, a)]]
        if any(rq):
            print(f'  {"":18s} reqs_per_key pin={rq[0]} cand={rq[1] if len(rq) > 1 else "?"}')
