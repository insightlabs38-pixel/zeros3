#!/usr/bin/env python3
"""summarize.py OUTDIR: one row per family and arm from scored build/read logs (TSV on stdout)."""
import sys, re, glob, os
d = sys.argv[1]
def kv(line):
    return dict(x.split('=', 1) for x in line.split('\t') if '=' in x)
rows = []
for b in sorted(glob.glob(d + '/build-*.txt')):
    fam, arm = re.match(r'build-(.+)-([A-Z0-9a-z]+)\.txt$', os.path.basename(b)).groups()
    r = {'fam': fam, 'arm': arm}
    for l in open(b, errors='replace'):
        l = l.rstrip('\n')
        if l.startswith('F39STAGE\tput'): r['logical'] = kv(l)['logical']
        elif l.startswith('F39STAGE\toptimize'):
            k = kv(l); r['opt_cpu'] = k['cpu']; r['opt_wall'] = k['wall']; r['applied'] = k['applied']
        elif l.startswith('F39STAGE\tonline'): k = kv(l); r['online'] = k['disk']; r['plan'] = k['plan']
        elif l.startswith('F39STAGE\tmaint+compact'): r['compact'] = kv(l)['disk']
        elif l.startswith('F39CHECK'): k = kv(l); r['exact'] = '%s/%s' % (k['exact'], k['reads']); r['verify'] = k['verify_deep']
        elif l.startswith('F45RSS'): r['build_rss_mb'] = '%.0f' % (int(l.split()[1].split('=')[1]) / 1024)
    rd = b.replace('/build-', '/read-')
    if os.path.exists(rd):
        for l in open(rd, errors='replace'):
            if l.startswith('F39READ'):
                f = l.rstrip('\n').split('\t'); cls, ps = f[1], f[2]; k = kv(l)
                if ps == 'warm' or cls == 'whole':
                    r['%s_%s_p50' % (cls, ps)] = k['p50_us']; r['%s_%s_cpu' % (cls, ps)] = k['cpu_s']
                    r['%s_%s_wall' % (cls, ps)] = k['wall_s']; r['%s_%s_bytes' % (cls, ps)] = k['bytes']
            elif l.startswith('F45RSS'): r['read_rss_mb'] = '%.0f' % (int(l.split()[1].split('=')[1]) / 1024)
    rows.append(r)
cols = ['fam', 'arm', 'logical', 'applied', 'opt_cpu', 'opt_wall', 'build_rss_mb', 'online', 'compact', 'plan', 'exact', 'verify']
extra = sorted({k for r in rows for k in r} - set(cols))
print('\t'.join(cols + extra))
for r in rows:
    print('\t'.join(r.get(c, '') for c in cols + extra))
