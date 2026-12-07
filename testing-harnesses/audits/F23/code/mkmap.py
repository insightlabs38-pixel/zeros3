#!/usr/bin/env python3
"""mkmap.py RAWDIR [CONFDIR] -> NETWORK_MAP.tsv on stdout.
Joins each lane's .meas (wall, CPU, max RSS, rc) with its .trace (proxy summary:
requests, verbs, bytes, connections, in-flight) and .dup (fetched/unique bytes) if present.
Dev rows come from raw/screen-dev/lanes, raw/verify-dev, raw/repl-dev, raw/fg-dev (foreground: .sum latency rows); holdout rows from raw/holdout/conf."""
import json, os, sys, glob

def j1(p):
    try:
        with open(p) as f:
            return json.loads(f.readline())
    except Exception:
        return None

def hwm(*paths):
    for p in paths:
        try:
            for l in open(p):
                if l.startswith('VmHWM:'):
                    return int(l.split()[1]) // 1024
        except Exception:
            pass
    return ''

def sums(p):
    out = []
    try:
        for l in open(p):
            out.append(json.loads(l))
    except Exception:
        pass
    return out

def rows(d, setname, splitter):
    tags = sorted({os.path.basename(m).rsplit('.', 1)[0] for m in glob.glob(os.path.join(d, '*.meas')) + glob.glob(os.path.join(d, '*.sum'))})
    for tag in tags:
        meas = j1(os.path.join(d, tag + '.meas')); tr = j1(os.path.join(d, tag + '.trace')); dup = j1(os.path.join(d, tag + '.dup'))
        if tr is None:
            continue
        regime, variant, lane = splitter(tag)
        verbs = ','.join('%s:%d' % kv for kv in sorted(tr['verbs'].items()))
        base = [setname, regime, lane, variant, tag]
        if meas:
            base += [meas['rc'], '%.2f' % meas['wall_s'], '%.2f' % (meas['user_s'] + meas['sys_s']), meas['maxrss_kb'] // 1024]
        else:  # foreground lane: the store under test is a serve process; RSS is its VmHWM
            base += ['', '', '', hwm(os.path.join(d, tag + '.rss'), os.path.join(d, tag + '.check'))]
        base += [tr['requests'], verbs, tr['resp_bytes'], tr['req_bytes'],
                 dup['unique'] if dup else '', ('%.3f' % dup['ratio']) if dup else '',
                 tr['conns'], tr['max_inflight'], ','.join('%s:%d' % kv for kv in sorted(tr['faults'].items()))]
        ss = sums(os.path.join(d, tag + '.sum'))
        if not ss:
            yield base + [''] * 6
        for sm in ss:
            yield base + [sm['class'], sm['ops'], sm['exact'], sm['p50'], sm['p95'], sm['p99']]

def dev_split(tag):
    # screen lanes: r80-recall (incumbent), p80-recall (P1), o80-a0/a1 (offload lookahead 0/1, P3 binary)
    # verify: vd-* incumbent, q* P1 only, s* P1+P2; repl: r80-<lane> incumbent
    a, _, lane = tag.partition('-')
    if a[0] in 'rpqs' and a[1:].isdigit():
        # p = first P1 build (scan windows only); q = final P1 (adds the forward header stream); s = P1+P2
        var = {'r': 'INC', 'p': 'P1-scan-only', 'q': 'P1', 's': 'P1+P2'}[a[0]]
        return 'r' + a[1:], var, lane if a[0] in 'rp' else 'verifydeep'
    if a[0] == 'o':
        return 'r' + a[1:], {'a0': 'P3-ahead0', 'a1': 'P3-ahead1'}[lane], 'offload'
    if a == 'vd':
        return 'r80', 'INC', 'verifydeep-' + lane
    return '', '', tag

def conf_split(tag):
    regime, rep, var, lane = tag.split('-', 3)
    return regime + '-' + rep, var, lane

hdr = ['set', 'regime', 'lane', 'variant', 'tag', 'rc', 'wall_s', 'cpu_s', 'maxrss_mib', 'requests', 'verbs',
       'resp_bytes', 'req_bytes', 'unique_resp_bytes', 'fetch_ratio', 'conns', 'max_inflight', 'faults',
       'op_class', 'ops', 'exact_ops', 'p50_ms', 'p95_ms', 'p99_ms']
raw = sys.argv[1]
print('\t'.join(hdr))
for d in ('screen-dev/lanes', 'verify-dev', 'repl-dev', 'fg-dev'):
    for r in rows(os.path.join(raw, d), 'dev', dev_split):
        print('\t'.join(map(str, r)))
if len(sys.argv) > 2:
    for r in rows(sys.argv[2], 'holdout', conf_split):
        print('\t'.join(map(str, r)))
