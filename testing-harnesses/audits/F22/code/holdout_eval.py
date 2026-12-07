#!/usr/bin/env python3
"""Evaluate the frozen F22 holdout (HOLDOUT.md) from receipts.

usage: holdout_eval.py AB.jsonl NAME [--barrier BARRIER.jsonl] [--rec-only] [--out OUT.md]

Written before any holdout data. Definitions follow HOLDOUT.md:
- bytes/PUT  = (put-phase + drain-phase block sectors written) x 512 / acked PUTs
- flushes/PUT = (put-phase + drain-phase flushes) / acked PUTs (same window as bytes)
- p50 = put-phase p50 latency (ms)
- acked PUTs = put ops - put errors
- mismatches/errors = put verify bad+errors, put phase errors, get verify bad+errors,
  get phase errors, over every rep and lane
- medians of the three reps per arm and lane
- L3 -rec = median over A/L1 reps of (segments size at the end of the put phase -
  16 B segment header (packHeaderSize)) / acked PUTs, rounded; barrier runs use -frame 132 and -n 1698.
- H7 bytes/commit = per_commit.blk_bytes + per_commit.drain_bytes (same window).
"""
import json, statistics as st, sys

a = sys.argv[1:]
src, name = a[0], a[1]
barrier = None
out = None
rec_only = False
i = 2
while i < len(a):
    if a[i] == '--barrier':
        barrier = a[i + 1]; i += 2
    elif a[i] == '--out':
        out = a[i + 1]; i += 2
    elif a[i] == '--rec-only':
        rec_only = True; i += 1
    else:
        sys.exit('bad arg ' + a[i])

put, get = {}, {}
for line in open(src):
    r = json.loads(line)
    lab = r['label']
    if r['scenario'] == 'put':
        arm, rep, c = lab[len(name) + 1:].split('-')
        put[(arm, c, rep)] = r
    elif r['scenario'] == 'get':
        arm, rep, c, _g = lab[len(name) + 1:].split('-')
        get[(arm, c, rep)] = r


def metrics(r):
    ph = r['phases']
    p = ph[0]
    assert p['phase'] == 'put'
    d = ph[1] if len(ph) > 1 and ph[1]['phase'] == 'drain-syncfs' else None
    acked = p['ops'] - p['errors']
    sect = p['disk']['SectorsW'] + (d['disk']['SectorsW'] if d else 0)
    fl = p['disk']['Flushes'] + (d['disk']['Flushes'] if d else 0)
    seg = p.get('alloc', {}).get('by_class', {}).get('segments', [0, 0, 0])[1]
    return dict(acked=acked, bytes=sect * 512 / acked, flushes=fl / acked, p50=p['lat_ms']['p50'],
                seg_per_put=(seg - 16) / acked if seg else None, ops=p['ops'])


def bad(r):
    v = r.get('verify') or {}
    n = v.get('bad', 0) + v.get('errors', 0)
    for p in r['phases']:
        n += p.get('errors', 0)
    return n


arms, lanes, reps = 'ABC', ['c1', 'c16'], ['r1', 'r2', 'r3']
med = {}
lines = []
missing = [(x, c, rp) for x in arms for c in lanes for rp in reps if (x, c, rp) not in put or (x, c, rp) not in get]
total_bad = sum(bad(r) for r in put.values()) + sum(bad(r) for r in get.values())
for x in arms:
    for c in lanes:
        ms = [metrics(put[(x, c, rp)]) for rp in reps if (x, c, rp) in put]
        if not ms:
            continue
        med[(x, c)] = {k: st.median([m[k] for m in ms]) for k in ('bytes', 'flushes', 'p50')}
        med[(x, c)]['reps'] = [round(m['bytes']) for m in ms]
        med[(x, c)]['acked'] = [m['acked'] for m in ms]
        segs = [m['seg_per_put'] for m in ms if m['seg_per_put']]
        med[(x, c)]['seg_per_put'] = st.median(segs) if segs else None

rec = round(med[('A', 'c1')]['seg_per_put'])
if rec_only:
    print(rec)
    sys.exit(0)

A1, B1, C1 = med[('A', 'c1')], med[('B', 'c1')], med[('C', 'c1')]
A16, B16 = med[('A', 'c16')], med[('B', 'c16')]
H = {}
H['H1'] = (B1['bytes'] <= 0.90 * A1['bytes'], f"B/A L1 bytes/PUT = {B1['bytes']:.0f}/{A1['bytes']:.0f} = {B1['bytes']/A1['bytes']:.4f} (<= 0.90)")
H['H2'] = (abs(C1['bytes'] / A1['bytes'] - 1) <= 0.03, f"C/A L1 bytes/PUT = {C1['bytes']:.0f}/{A1['bytes']:.0f} = {C1['bytes']/A1['bytes']:.4f} (within +-3%)")
H['H3'] = (B16['bytes'] <= 1.03 * A16['bytes'], f"B/A L2 bytes/PUT = {B16['bytes']:.0f}/{A16['bytes']:.0f} = {B16['bytes']/A16['bytes']:.4f} (<= 1.03)")
H['H4'] = (abs(B1['flushes'] / A1['flushes'] - 1) <= 0.05, f"B/A L1 flushes/PUT = {B1['flushes']:.4f}/{A1['flushes']:.4f} = {B1['flushes']/A1['flushes']:.4f} (within +-5%)")
H['H5'] = (B1['p50'] <= 1.05 * A1['p50'], f"B/A L1 p50 = {B1['p50']:.3f}/{A1['p50']:.3f} ms = {B1['p50']/A1['p50']:.4f} (<= 1.05)")
H['H6'] = (total_bad == 0 and not missing, f"mismatches+errors = {total_bad}; missing runs = {len(missing)}")
if barrier:
    pc = {}
    for line in open(barrier):
        r = json.loads(line)
        pc.setdefault(r['mode'], []).append(r['per_commit']['blk_bytes'] + r['per_commit']['drain_bytes'])
    cur, srf, comb = (st.median(pc[m]) for m in ('cur', 'prezero-srf', 'combined-prezero'))
    ok = abs(cur / A1['bytes'] - 1) <= 0.10 and comb < srf < cur
    H['H7'] = (ok, f"control cur {cur:.0f} vs A L1 {A1['bytes']:.0f} = {cur/A1['bytes']:.4f} (within +-10%); order combined-prezero {comb:.0f} < prezero-srf {srf:.0f} < cur {cur:.0f}")
else:
    H['H7'] = (None, 'NOT RUN')

p = lambda k: 'PASS' if H[k][0] else ('NOT RUN' if H[k][0] is None else 'FAIL')
if H['H6'][0] is False:
    dec = 'REJECT'
elif all(H[k][0] for k in ('H1', 'H2', 'H3', 'H4', 'H5', 'H6')):
    dec = 'INTEGRATE_CANDIDATE'
elif not H['H1'][0] and H['H2'][0] and H['H6'][0]:
    dec = 'HOLD'
else:
    dec = 'HOLD (rule outcome not covered by HOLDOUT.md decision rule; reported, not repaired)'
lines.append(f"# {name}: frozen holdout evaluation\n")
lines.append('| arm | lane | bytes/PUT (median) | reps | flushes/PUT | p50 ms | acked |')
lines.append('|---|---|---|---|---|---|---|')
for (x, c), m in sorted(med.items(), key=lambda t: (t[0][1], t[0][0])):
    lines.append(f"| {x} | {c} | {m['bytes']:.0f} | {', '.join(map(str, m['reps']))} | {m['flushes']:.4f} | {m['p50']:.3f} | {m['acked']} |")
lines.append('')
lines.append(f"L3 -rec (A/L1 segment bytes per PUT, median): {rec}")
lines.append('')
for k in sorted(H):
    lines.append(f"- {k}: {p(k)}: {H[k][1]}")
lines.append(f"\nDecision (HOLDOUT.md rule): {dec}")
txt = '\n'.join(lines) + '\n'
print(txt)
if out:
    open(out, 'w').write(txt)
