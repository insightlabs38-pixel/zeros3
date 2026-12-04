#!/usr/bin/env python3
"""DF37 FROZEN.md rules R1-R6 over lane receipts (jsonl from TestDF31BenchServiceContinuity).
usage: rules.py FILE... ; input label = file name (hold-H1.jsonl -> H1); medians over repeats."""
import json, sys, statistics as st
from collections import defaultdict

lanes = defaultdict(lambda: defaultdict(list))
for path in sys.argv[1:]:
    label = path.rsplit('/', 1)[-1].split('.')[0].replace('hold-', '')
    for line in open(path):
        r = json.loads(line)
        lanes[label][r['lane']].append(r)

def med(rs, f):
    return st.median(f(r) for r in rs)

ok_all = True
for inp, L in sorted(lanes.items()):
    print(f'== {inp}: ' + ', '.join(f'{k} x{len(v)}' for k, v in sorted(L.items())))
    for k, rs in sorted(L.items()):
        print(f'  {k:13s} alloc {med(rs, lambda r: r["alloc_after"])/1e6:7.2f} MB  wall {med(rs, lambda r: r["maint_wall_s"]):6.1f} s'
              f'  passes {med(rs, lambda r: r["passes"]):4.1f}  p99 {med(rs, lambda r: r["during"]["get_p99_ms"]):6.2f} ms'
              f'  stall {med(rs, lambda r: r["during"]["longest_stall_ms"]):5.0f} ms  fail {sum(r["during"]["failed"] for r in rs)}'
              f'  written {med(rs, lambda r: r["maint_bytes_written"])/1e6:6.2f} MB  put {med(rs, lambda r: r["remote_put_bytes"])/1e6:6.2f} MB'
              f'  objs {med(rs, lambda r: r["remote_objects"])}')
    run, off, exc = L.get('runner'), L.get('runner-off'), L.get('exclusive')
    if not (run and off and exc):
        print('  NOT RUN: missing lanes'); ok_all = False; continue
    res = {}
    bad = sum(r['bad_reads'] for k in L for r in L[k])
    failed = sum(r['during']['failed'] + r['after']['failed'] for k in ('runner', 'runner-off', 'online-quiet') for r in L.get(k, []))
    res['R1 exactness'] = (bad == 0 and failed == 0, f'inadmissible {bad}, failed online {failed}')
    a_run, a_off, a_exc = (med(x, lambda r: r['alloc_after']) for x in (run, off, exc))
    if a_off <= 1.10 * a_exc:
        res['R2 storage'] = (a_run <= 1.02 * a_off, f'no debt case: runner/off {a_run/a_off:.3f} (<= 1.02); off/exclusive {a_off/a_exc:.3f}')
    else:
        res['R2 storage'] = (a_run <= 1.10 * a_exc and a_run <= 0.90 * a_off, f'runner/exclusive {a_run/a_exc:.3f} (<= 1.10), runner/off {a_run/a_off:.3f} (<= 0.90)')
    w_run, w_off, p_off = med(run, lambda r: r['maint_wall_s']), med(off, lambda r: r['maint_wall_s']), med(off, lambda r: r['passes'])
    if p_off >= 3:
        res['R3 drain'] = (w_run <= 0.75 * w_off, f'runner/off wall {w_run:.1f}/{w_off:.1f} = {w_run/w_off:.3f} (<= 0.75)')
    else:
        res['R3 drain'] = (w_run <= w_off + 2, f'off needs {p_off} passes: runner {w_run:.1f} <= off {w_off:.1f} + 2')
    q_run, q_off = med(run, lambda r: r['during']['get_p99_ms']), med(off, lambda r: r['during']['get_p99_ms'])
    s_run = med(run, lambda r: r['during']['longest_stall_ms'])
    res['R4 foreground'] = (q_run <= max(1.5 * q_off, q_off + 5) and s_run <= 250, f'p99 {q_run:.2f} vs off {q_off:.2f}; stall {s_run:.0f} ms')
    b_run, b_off = med(run, lambda r: r['maint_bytes_written']), med(off, lambda r: r['maint_bytes_written'])
    u_run, u_off = med(run, lambda r: r['remote_put_bytes']), med(off, lambda r: r['remote_put_bytes'])
    res['R5 work'] = (b_run <= 1.25 * max(b_off, 1) and u_run <= 1.25 * max(u_off, 1), f'written {b_run/max(b_off,1):.3f}x, remote put {u_run/max(u_off,1):.3f}x')
    mism = [(k, r['remote_objects'], r.get('remote_bucket_objects')) for k in L for r in L[k] if r.get('remote_bucket_objects') != r['remote_objects']]
    res['R6 remote'] = (not mism, f'unreferenced/missing objects: {mism}' if mism else 'bucket objects == referenced in every lane')
    for k, (ok, why) in res.items():
        ok_all &= ok
        print(f'  {k:14s} {"PASS" if ok else "FAIL"}  {why}')
print('ALL PASS' if ok_all else 'NOT ALL PASS')
