#!/usr/bin/env python3
"""Controller overhead and accounting from the last sample of each GOV/MEM/COUP run (runs/*/srv.jsonl.gz)."""
import gzip, json, glob, os
for d in sorted(glob.glob('/home/user/f31/runs/*/srv.jsonl.gz')):
    run = d.split('/')[-2]
    if not any(a in run for a in ('GOV', 'MEM', 'COUP')): continue
    last = None
    for l in gzip.open(d, 'rt'):
        last = l
    x = json.loads(last); o = {'run': run}
    g = x.get('gov')
    if g and g.get('ticks'):
        o['gov'] = dict(tick_us=round(g['tick_ns'] / g['ticks'] / 1e3, 1), ticks=g['ticks'], admits=g['admits'], waited=g['waited'],
                        wait_s=[round(w / 1e9, 2) for w in g['wait_ns']], forced=g['forced'], decs=g['decs'], incs=g['incs'], paused=g['paused'],
                        mean_cap=round(g['capsum'] / g['ticks'], 2))
    m = x.get('mem')
    if m and m.get('ticks'):
        o['mem'] = dict(tick_us=round(m['tick_ns'] / m['ticks'] / 1e3, 1), ticks=m['ticks'], ghost_hits=m['ghost_hits'], pressure_ticks=m['pressure'],
                        revoked_mb=m['revoked'] >> 20, peak_mb=[p >> 20 for p in m['peak']], final_grant_mb=[p >> 20 for p in m['grant']], nofit=m['nofit'])
    print(json.dumps(o))
