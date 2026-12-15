#!/usr/bin/env python3
# absum.py FILE: medians per arm of abloose.sh / abimport.sh output.
import json, sys, collections, statistics as st
rows = [json.loads(l) for l in open(sys.argv[1])]
if rows and 'tag' in rows[0]:  # loose migration
    fg = collections.defaultdict(list); ps = collections.defaultdict(list); lag = collections.defaultdict(list)
    run = collections.defaultdict(list); drain = collections.defaultdict(list)
    for x in rows:
        r = x['r']
        if x['tag'] == 'DF105LOOSEFG': fg[(r['phase'], x['arm'])].append(r)
        elif x['tag'] == 'DF105PASS': ps[(r['pass'], x['arm'])].append(r)
        elif x['tag'] == 'DF105RUNNER': run[x['arm']].append(r)
        elif x['tag'] == 'DF105RPASS':
            if r['rmdirs'] and r['dirs'] == 0: drain[x['arm']].append(r['t_ms'])
        elif x['tag'] == 'DF105LAG': lag[x['arm']].append(r['max_ms'])
    print('phase arm n_runs | GET n p50 p99 p999 max (ms, medians over runs)')
    for k in sorted(fg):
        v = fg[k]; m = lambda f: round(st.median(y[f] for y in v), 3)
        print(k, len(v), '|', m('n'), m('p50'), m('p99'), m('p999'), m('max'), '  p99s', [round(y['p99'], 2) for y in v])
    print('pass arm | wall cpu packed narrowed dropped rmdirs written alloc_freed (medians)')
    for k in sorted(ps):
        v = ps[k]; m = lambda f: st.median(y.get(f, 0) for y in v)
        print(k, '|', m('wall_ms'), m('cpu_ms'), m('packed'), m('narrowed'), m('dropped'), m('rmdirs'), m('written'), m('alloc_freed'))
    for a, v in sorted(run.items()):
        print('runner', a, [(y['passes'], y['continued'], y['skipped'], y['cpu_ms'], y['dirs0'], y['dirs_left']) for y in v], '(passes continued skipped cpu_ms dirs0 dirs_left)', 'drained at ms', drain.get(a))
    print('generator lag max ms', {k: round(st.median(v), 2) for k, v in lag.items()})
else:  # import
    d = collections.defaultdict(list)
    for x in rows:
        r = x['r']; d[(r['ns'] or 'dev', r['base'], r['flush_us'], r['la'], x['arm'])].append(r)
    print('ns base flush_us la arm | n wall_ms cpu_ms syncs (medians)')
    for k in sorted(d):
        v = d[k]; m = lambda f: round(st.median(y[f] for y in v), 1)
        print(k, '|', len(v), m('wall_ms'), m('cpu_ms'), m('syncs'))
    # fsync attribution by call site (rep medians), DF105_SITES=1
    import os
    if os.environ.get('DF105_SITES'):
        lab = [('publishUnit', 'root unit'), ('casEnsureShardDirs', 'CAS shard dirs'), ('casPublishClaimed', 'CAS dir sync'), ('syncDirShared', 'CAS dir sync'),
               ('casFlushFiles', 'CAS file fsync'), ('appendFrame', 'journal frame'), ('publishManifest', 'manifest segment'),
               ('agWrite', 'authority record group'), ('componentSink', 'component segment'),
               ('newSegment', 'segment roll'), ('segSink', 'component segment')]
        agg = collections.defaultdict(lambda: collections.defaultdict(list))
        for x in rows:
            r = x['r']; c = collections.Counter()
            for site, n in r['sites'].items():
                c[next((l for k, l in lab if k in site), 'other')] += n
            for l in set(c) | set(agg[(r['ns'] or 'dev', r['base'], r['flush_us'], x['arm'])]):
                agg[(r['ns'] or 'dev', r['base'], r['flush_us'], x['arm'])][l].append(c[l] / max(r['imports'], 1))
        print('fsyncs per import by site (medians)')
        for k in sorted(agg):
            if k[2] == 0:
                print(k, {l: round(st.median(v), 2) for l, v in sorted(agg[k].items())})
