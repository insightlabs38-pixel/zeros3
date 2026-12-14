#!/usr/bin/env python3
# delta.py RUN...: per-run summary from status_start/end deltas and load.json
import json, sys, csv, os
def d(a, b):
    return b - a
for run in sys.argv[1:]:
    s0 = json.load(open(run + '/status_start.json')); s1 = json.load(open(run + '/status_end.json'))
    ld = json.load(open(run + '/load.json'))
    wall = s1['t'] - s0['t']
    puts = 0
    for k, v in ld.items():
        if k.startswith('put') or k == 'ingest':
            puts += v['n']
    sites = {}
    for k, v in s1['sites'].items():
        a = s0['sites'].get(k, {'n': 0, 'ns': 0})
        if v['n'] - a['n']:
            sites[k] = (v['n'] - a['n'], (v['ns'] - a['ns']) / 1e9)
    fs_n = sum(x[0] for x in sites.values()); fs_s = sum(x[1] for x in sites.values())
    dk = {k: s1['disk'].get(k, 0) - s0['disk'].get(k, 0) for k in s1['disk']}
    io = {k: s1['io'][k] - s0['io'][k] for k in s1['io']}
    cpu = (s1['utime_us'] + s1['stime_us'] - s0['utime_us'] - s0['stime_us']) / 1e6
    seg = {k: s1['seg'][k] - s0['seg'].get(k, 0) for k in s1['seg']}
    print(f"== {os.path.basename(run)} wall {wall:.1f}s puts {puts} fsync {fs_n} ({fs_n/max(puts,1):.2f}/put) fsync_s {fs_s:.2f} ({fs_s/wall:.2f} s/s) dirsync {s1['dirsync_exec']-s0['dirsync_exec']}/{s1['dirsync_req']-s0['dirsync_req']} cpu {cpu:.1f}s ({cpu/wall:.2f} cores)")
    print(f"   write_bytes {io['write_bytes']/2**20:.0f} MiB wchar {io['wchar']/2**20:.0f} MiB dev_wr {dk.get('wr_sect',0)*512/2**20:.0f} MiB dev_writes {dk.get('wr',0)} io_util {dk.get('io_ms',0)/1000/wall:.2f} wio_s {dk.get('wio_ms',0)/1000:.1f} seg {seg} packs {s1['packs']-s0['packs']}")
    for k, v in sorted(sites.items(), key=lambda x: -x[1][1]):
        print(f"   {k:45s} n={v[0]:6d} ({v[0]/max(puts,1):.2f}/put) {v[1]:7.2f}s mean {v[1]/v[0]*1e3:.2f}ms")
    for i, c in enumerate(['<1M', '1-2M', '2-32M', '>=32M']):
        a, b = s0['puts'][i], s1['puts'][i]
        n = b['n'] - a['n']
        if n:
            print(f"   put {c:6s} n={n} ingest {(b['ing_ns']-a['ing_ns'])/n/1e6:.2f}ms commit {(b['com_ns']-a['com_ns'])/n/1e6:.2f}ms")
    for k, v in sorted(ld.items()):
        if isinstance(v, dict) and 'p50' in v and k != 'all':
            print(f"   {k:10s} n={v['n']} drop={v.get('drop',0)} err={v.get('err',0)} p50 {v['p50']:.1f} p95 {v['p95']:.1f} p99 {v['p99']:.1f} ms")
    if 'phases' in s1:
        out = []
        for k, v in s1['phases'].items():
            a = s0['phases'].get(k, {'n': 0, 'ns': 0})
            n = v['n'] - a['n']
            if not n:
                continue
            if k == 'root_group_size':
                out.append(f"{k} {(v['ns']-a['ns'])/n:.2f}")
            else:
                h = [x - y for x, y in zip(v['hist'], a.get('hist', [0]*len(v['hist'])))]
                tot = sum(h); acc = 0; p99 = 0
                for i, c in enumerate(h):
                    acc += c
                    if acc >= 0.99 * tot:
                        p99 = (1 << i); break
                out.append(f"{k} n={n} mean {(v['ns']-a['ns'])/n/1e6:.2f}ms p99<{p99/1000:.1f}ms")
        print('   phases: ' + '; '.join(out))
    if 'sched' in s1:
        d = {k: s1['sched'][k] - s0['sched'].get(k, 0) for k in s1['sched']}
        tot = sum(d.values()) or 1
        print('   sched latency share: ' + ' '.join(f"<={k}us:{d[k]/tot:.4f}" for k in sorted(d, key=float)))
        g = {k: s1['gcpause'][k] - s0['gcpause'].get(k, 0) for k in s1['gcpause']}
        print('   gc pauses: ' + str({k: g[k] for k in sorted(g, key=float) if g[k]}) + f" num_gc {s1['num_gc']-s0['num_gc']}")
