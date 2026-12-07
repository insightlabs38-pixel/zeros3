#!/usr/bin/env python3
"""conf_eval.py CONFDIR: apply HOLDOUT.md's frozen acceptance to the confirmation receipts.
Writes lane rows (RESULTS.tsv) to stdout and the rule verdicts to stderr-free sections after a
'#rules' line. Wall = meas wall_s; foreground lanes use the loadgen p50/p99 (ms) instead of wall.
Bytes = proxy request + response bytes. RSS = meas maxrss (CLI) or serve VmHWM (foreground)."""
import json, os, re, sys, glob, statistics as st
d = sys.argv[1]
def j1(p):
    try:
        return json.loads(open(p).readline())
    except Exception:
        return None
def kv(p):
    out = {}
    try:
        txt = open(p).read()
    except Exception:
        return out
    for k, v in re.findall(r'(\w+)=(-?\d+)', txt):
        out[k] = int(v)
    m = re.search(r'VmHWM:\s+(\d+)', txt)
    if m:
        out['hwm_kb'] = int(m.group(1))
    return out
rows = []
for tr in sorted(glob.glob(os.path.join(d, '*.trace'))):
    tag = os.path.basename(tr)[:-6]
    regime, rep, var, lane = tag.split('-', 3)
    t = j1(tr); m = j1(os.path.join(d, tag + '.meas')); c = kv(os.path.join(d, tag + '.check'))
    sm = [json.loads(l) for l in open(os.path.join(d, tag + '.sum'))] if os.path.exists(os.path.join(d, tag + '.sum')) else []
    r = dict(tag=tag, regime=regime, rep=int(rep[1:]), var=var, lane=lane, requests=t['requests'],
             bytes=t['resp_bytes'] + t['req_bytes'], resp=t['resp_bytes'], req=t['req_bytes'], conns=t['conns'],
             inflight=t['max_inflight'], faults=t.get('faults', {}))
    if m:
        r.update(rc=m['rc'], wall=m['wall_s'], cpu=m['user_s'] + m['sys_s'], rss_mib=m['maxrss_kb'] / 1024)
    else:
        r.update(rc=c.get('read_rc', -1), wall=None, cpu=None, rss_mib=c.get('hwm_kb', 0) / 1024)
    if sm:
        r.update(ops=sm[0]['ops'], exact=sm[0]['exact'], p50=sm[0]['p50'], p95=sm[0]['p95'], p99=sm[0]['p99'])
    # exactness: lanes with a check must read back exact and verify clean
    chk = os.path.exists(os.path.join(d, tag + '.check'))
    bad = []
    if chk:
        if c.get('bad', 0) or c.get('read_rc', 0) or c.get('verify_rc', 0) or c.get('verify_corrupt', 0) or c.get('verify_missing', 0) or c.get('verify_invalid', 0):
            bad.append('check')
        if 'ops' in r and r['exact'] != r['ops']:
            bad.append('fg-inexact')
    r['checked'] = chk
    r['exact_ok'] = not bad
    rows.append(r)
cols = ['tag', 'regime', 'rep', 'var', 'lane', 'rc', 'wall', 'cpu', 'rss_mib', 'requests', 'bytes', 'resp', 'req', 'conns', 'inflight', 'p50', 'p95', 'p99', 'checked', 'exact_ok', 'faults']
print('\t'.join(cols))
for r in rows:
    print('\t'.join(('%.3f' % r[k]) if isinstance(r.get(k), float) else str(r.get(k, '')) for k in cols))

def sel(regime, var, lane):
    return [r for r in rows if r['regime'] == regime and r['var'] == var and r['lane'] == lane]
def metric(r):
    return r['wall'] if r['wall'] is not None else r.get('p50')
print('#rules')
verdict = True
# R0 exactness gate (all regimes); fault regime: rc != 0 is allowed only if the check is exact (failed closed)
for r in rows:
    if not r['exact_ok'] or (r['regime'] != 'rf' and r['rc'] not in (0,)):
        print('R0 FAIL %s rc=%s exact_ok=%s' % (r['tag'], r['rc'], r['exact_ok'])); verdict = False
print('R0 exactness: %s (%d lanes, %d with an independent read-back/verify check)' % ('PASS' if verdict else 'FAIL', len(rows), sum(r['checked'] for r in rows)))
lanes = sorted({r['lane'] for r in rows if r['regime'] == 'r80'})
print('lane\tINC_med\tINC_range\tINC2_med\tCAND_med\tCAND_range\tspeedup\tallow\tbytes_ratio\trss_inc\trss_cand\tp99_inc\tp99_cand')
ok_all = True
for lane in lanes:
    I, I2, C = sel('r80', 'INC', lane), sel('r80', 'INC2', lane), sel('r80', 'CAND', lane)
    if not I or not C:
        continue
    mi, mc = st.median(map(metric, I)), st.median(map(metric, C))
    aa = [metric(x) for x in I + I2]
    spread = (max(aa) - min(aa)) / st.median(aa)
    allow = max(0.10, spread)
    br = st.median(x['bytes'] for x in C) / st.median(x['bytes'] for x in I)
    ri, rc = max(x['rss_mib'] for x in I + I2), max(x['rss_mib'] for x in C)
    sp = mi / mc
    rules = []
    if lane in ('recall', 'restore', 'verifydeep') and sp < 1.5:
        rules.append('R1 gain<1.5x')
    if mc > mi * (1 + allow):
        rules.append('R2 worse')
    if br > 1.10:
        rules.append('R3 bytes')
    if rc > ri + 72:
        rules.append('R4 rss')
    if 'p99' in C[0]:
        p99i, p99c = round(st.median(x['p99'] for x in I), 1), round(st.median(x['p99'] for x in C), 1)
        if p99c > p99i * (1 + allow):
            rules.append('R2 p99')
    else:
        p99i = p99c = ''
    ok_all &= not rules
    print('%s\t%.3f\t%.3f-%.3f\t%s\t%.3f\t%.3f-%.3f\t%.2fx\t%.0f%%\t%.3f\t%.0f\t%.0f\t%s\t%s\t%s' % (
        lane, mi, min(map(metric, I)), max(map(metric, I)), ('%.3f' % st.median(map(metric, I2))) if I2 else '-', mc,
        min(map(metric, C)), max(map(metric, C)), sp, allow * 100, br, ri, rc, p99i, p99c, 'PASS' if not rules else 'FAIL ' + ','.join(rules)))
print('R1-R4 at r80: %s' % ('PASS' if ok_all else 'FAIL'))
for regime in ('r20', 'rj', 'rf'):
    for lane in sorted({r['lane'] for r in rows if r['regime'] == regime}):
        I, C = sel(regime, 'INC', lane), sel(regime, 'CAND', lane)
        if I and C:
            print('%s\t%s\tINC %s rc=%s req=%d\tCAND %s rc=%s req=%d\t%.2fx' % (regime, lane, metric(I[0]), I[0]['rc'], I[0]['requests'],
                  metric(C[0]), C[0]['rc'], C[0]['requests'], metric(I[0]) / metric(C[0]) if metric(C[0]) else 0))
print('VERDICT %s' % ('ACCEPT' if verdict and ok_all else 'REJECT'))
