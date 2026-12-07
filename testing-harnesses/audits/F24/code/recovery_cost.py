#!/usr/bin/env python3
"""Build RECOVERY_COST.tsv from raw/d7/cost.jsonl (offline opens and tools) and raw/d7/deep.jsonl (checkpoint
lifecycle, online maintenance pass memory, address-space limits).
usage: recovery_cost.py RAW_DIR OUT_TSV"""
import os, sys, json, ast

RAW, OUT = sys.argv[1], sys.argv[2]
cols = ['objects', 'store_bytes', 'journal_bytes', 'measurement', 'wall_s', 'cpu_s', 'peak_rss_mib', 'process_read_bytes',
        'process_write_bytes', 'outcome', 'notes', 'evidence']
store = {}
rows = []
NOTE = {
    'open': 'first open after a clean stop; the namespace checkpoint the server published during the fill is present (ckpt bytes in raw)',
    'open-2': 'repeat of open (warm page cache)', 'open-replay-forced': 'serve -namespace-checkpoint=false: whole-journal replay with a checkpoint present', 'sample-check': 'expected-map sample read-back after the reopen', 'tail-check': 'every acknowledged tail write read back after the kill and reopen', 'verify-final': 'verify (offline) at the end of the size',
    'namespace-checkpoint': 'CLI namespace-checkpoint: writes journal/namespace-v4.zck',
    'open-ckpt': 'open adopting the namespace checkpoint',
    'open-ckpt-2': 'repeat of open-ckpt',
    'journal-inspect': 'journal inspect -json',
    'verify': 'verify (offline)', 'verify--deep': 'verify -deep (offline, rehashes every chunk)',
    'gc': 'offline gc dry run', 'open-ckpt-damaged': 'one byte flipped mid checkpoint: not adopted, full replay',
    'check-after-damaged-ckpt': 'ledger sample check after that open',
    'open-ckpt-missing': 'checkpoint file removed: full replay',
    'open-after-kill': 'first open after SIGKILL during a 200000-object tail fill (lazy watermark)',
    'open-after-kill-2': 'second open after the kill',
}
for l in open(os.path.join(RAW, 'd7', 'cost.jsonl')):
    d = json.loads(l)
    n = d['n']
    if d['what'] == 'store':
        store[n] = (d.get('bytes'), d.get('journal_bytes'))
        continue
    io = d.get('io') or {}
    sb, jb = store.get(n, (None, None))
    out = 'rc=%s' % d.get('rc') if 'rc' in d else ''
    if d.get('listened') is not None:
        out += ' listened=%s' % d['listened']
    if d.get('check'):
        out += ' check=' + str(d['check'])[:80]
    if d.get('acked_tail') is not None:
        out += ' acknowledged tail writes=%s' % d['acked_tail']
    rows.append([n, sb, jb, d['what'], d.get('wall_s'), d.get('cpu_s'),
                 round(d['maxrss_kib'] / 1024, 1) if d.get('maxrss_kib') else None, io.get('rchar'), io.get('wchar'), out.strip(),
                 NOTE.get(d['what'], ''), 'raw/d7/cost.jsonl'])
for i, l in enumerate(open(os.path.join(RAW, 'd7', 'deep.jsonl'))):
    d = json.loads(l)
    n, w = d['n'], d['what']
    sb, jb = store.get(n, (None, None))
    ev = f'raw/d7/deep.jsonl:{i + 1}'
    if w.endswith('-lifecycle'):
        nx = d.get('next_open') or {}
        rows.append([n, sb, jb, w, d.get('listen_s'), None, round(float(d['server_hwm_kib']) / 1024, 1), None, None,
                     f"fresh checkpoint published {d.get('fresh_ckpt_after_s')} s after start ({d.get('ckpt_bytes')} bytes); next open {nx.get('wall_s')} s, {round(nx.get('maxrss_kib', 0) / 1024, 1)} MiB",
                     'serve with a damaged or missing namespace checkpoint: time to listen, then self-healing', ev])
    elif w.startswith('online-gc-pass-keep'):
        rep = d.get('report') or ''
        superseded = float(d.get('post_wall_s') or 0) < 0.05
        rows.append([n, sb, jb, w, d.get('post_wall_s'), None, round(float(d['hwm_peak_kib']) / 1024, 1), None, None,
                     'pass report logged',
                     ('SUPERSEDED: peak sampled before the background pass ran (POST returns 202 at once); see the next row of the same name'
                      if superseded else 'online maintenance pass (POST /_zeros3/v1/maintenance, gc) on a serving store: server VmHWM while the pass runs; wall = until the pass report'),
                     ev])
    elif w.startswith('online-gc-pass-as'):
        rows.append([n, sb, jb, w, d.get('secs'), None, None, None, None,
                     f"up={d.get('up')} alive_after={d.get('alive_after')} exit={d.get('exit')} fatal={d.get('fatal')}; reopen sample check {d.get('reopen_check')}, verify rc {d.get('verify_rc')}",
                     'same pass with prlimit --as=' + w.split('-as')[1] + ' MiB on the server (address space, not RSS)', ev])
    elif w == 'deep-sample-check':
        rows.append([n, sb, jb, w, None, None, None, None, None, d.get('check'), 'independent fill-map sample after the passes', ev])
with open(OUT, 'w') as f:
    f.write('\t'.join(cols) + '\n')
    for r in rows:
        f.write('\t'.join('' if v is None else str(v).replace('\t', ' ') for v in r) + '\n')
print(len(rows), 'rows')
