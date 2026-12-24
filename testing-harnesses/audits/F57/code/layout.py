#!/usr/bin/env python3
"""layout.py SAVE: allocated bytes of pack sets and of generations (roots + metadata packs) per domain, as the pin left
the saved store and after one candidate `protect sync` with domains 4 and 5 declared cold (recover.py prepare)."""
import os, sys, json, tempfile, shutil
sys.path.insert(0, os.path.dirname(__file__))
import recover
def du(d, meta):
    n = f = 0
    for dp, _, fs in os.walk(d):
        if ('/meta' in dp) != meta or dp.endswith('/tmp'): continue
        for x in fs:
            if x.endswith(('.zps', '.zpg')):
                n += os.stat(os.path.join(dp, x)).st_blocks * 512; f += 1
    return n, f
def show(tag, work):
    row = {'arm': tag}
    for i in range(6):
        d = os.path.join(work, 'domains', str(i))
        row[f'd{i}'] = {'sets': du(d, False), 'meta': du(d, True)}
    tot = lambda k, c: sum(row[f'd{i}'][k][0] for i in c)
    row['summary'] = {'sets_warm': tot('sets', range(4)), 'sets_cold': tot('sets', (4, 5)), 'meta_warm': tot('meta', range(4)),
                      'meta_cold': tot('meta', (4, 5)), 'meta_files_cold': sum(row[f'd{i}']['meta'][1] for i in (4, 5))}
    return row
save = sys.argv[1]
base = tempfile.mkdtemp(prefix='f57lay-')
for arm in ('pin', 'cand'):
    w = os.path.join(base, arm); os.makedirs(w)
    pre = recover.prepare(save, arm, w)
    if arm == 'pin':
        pre = recover.run('pin', ['protect', 'sync', '-store', os.path.join(w, 'store')], w)
    r = show(arm, w); r['save'] = os.path.basename(save.rstrip('/')); r['sync_rc'] = pre['rc']
    print(json.dumps(r))
shutil.rmtree(base)
