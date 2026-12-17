#!/usr/bin/env python3
"""DF112 lab summary: one row per lab output (F38-format lines). Allocation is the s3 snapshot (after optimize,
maintenance and compact) without the disposable plan cache; reads are p50 / p90 microseconds."""
import sys, re, os
def kv(line):
    return dict(x.split('=', 1) for x in line.rstrip('\n').split('\t') if '=' in x)
print('run\tlogical\talloc_s1\talloc_s3\tforms\topt_cpu\topt_wbytes\tapplied\tr4k_first\tr4k_warm\tmeta4k\tcross4k\tr64k\twhole_p50\tcheck')
for p in sys.argv[1:]:
    L = open(p).read().splitlines(); row = {}
    for l in L:
        f = l.split('\t')
        if f[0] == 'F38STAGE' and f[1] == 'put': row['logical'] = kv(l)['logical']
        if f[0] == 'F38STAGE' and f[1] == 'optimize': d = kv(l); row['cpu'] = d['cpu']; row['wb'] = d['write_bytes']; row['app'] = d['applied']
        if f[0] == 'F38SNAP': d = kv(l); row['a' + f[1]] = d['phys_noplan']; row['forms'] = re.search(r'forms=(.*)', l).group(1)
        if f[0] == 'F38READ':
            d = kv(l); row[f[1]] = d['p50_us'] + ('/' + d['p90_us'] if 'p90_us' in d else '')
        if f[0] == 'F38CHECK': row['check'] = 'ok'
        if l.startswith('--- FAIL') or 'panic' in l: row['check'] = 'FAIL'
    print('\t'.join([os.path.basename(p)[:-4], row.get('logical', '-'), row.get('as1', '-'), row.get('as3', '-'), row.get('forms', '-').replace(' ', ','),
        row.get('cpu', '-'), row.get('wb', '-'), row.get('app', '-'), row.get('range4k_first', '-'), row.get('range4k_warm', '-'),
        row.get('meta4k', '-'), row.get('cross4k', '-'), row.get('range64k', '-'), row.get('whole', '-').split('/')[0], row.get('check', '-')]))
