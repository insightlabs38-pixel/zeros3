#!/usr/bin/env python3
"""Summarize one F31 run directory into one JSON object (stdout).
Load-window metrics use the server samples between the load_start and load_end marks."""
import json, sys, csv, re, os

def q(v, p):
    if not v: return None
    v = sorted(v); return v[min(len(v) - 1, int(p * len(v)))]

def summarize(d):
    L = [json.loads(l) for l in open(os.path.join(d, 'srv.jsonl')) if l.strip()]
    i0 = next((i for i, x in enumerate(L) if 'load_start' in x.get('marks', [])), 0)
    i1 = next((i for i, x in enumerate(L) if 'load_end' in x.get('marks', [])), len(L) - 1)
    W = L[i0:i1 + 1]; a, b = W[0], W[-1]; wall = b['t'] - a['t']
    cpu = (b['utime'] + b['stime']) - (a['utime'] + a['stime'])
    out = {'run': os.path.basename(d.rstrip('/')), 'wall': round(wall, 1), 'cpu_s': round(cpu, 1), 'cpu_util': round(cpu / wall, 2)}
    out['gc_cpu_s'] = round(b['cpu/classes/gc/total:cpu-seconds'] - a['cpu/classes/gc/total:cpu-seconds'], 2)
    out['gc_cycles'] = b['gc/cycles/total:gc-cycles'] - a['gc/cycles/total:gc-cycles']
    out['mutex_wait_s'] = round(b['sync/mutex/wait/total:seconds'] - a['sync/mutex/wait/total:seconds'], 3)
    sl = [x['sched_lat_p99'] for x in W[1:]]
    out['sched_p99_ms_med'] = round(1e3 * q(sl, .5), 3); out['sched_p99_ms_p90'] = round(1e3 * q(sl, .9), 3)
    out['throttled_s'] = round((b['cg_throttled_ns'] - a['cg_throttled_ns']) / 1e9, 2)
    for k in ('cpu', 'io', 'memory'):
        out['psi_%s_some_s' % k] = round((b['psi_%s_some' % k] - a['psi_%s_some' % k]) / 1e6, 2)
    out['rss_max_mb'] = max(x['rss_kb'] for x in W) >> 10
    out['gomem_max_mb'] = max(x['memory/classes/total:bytes'] - x['memory/classes/heap/released:bytes'] for x in W) >> 20
    out['live_max_mb'] = max(x['gc/heap/live:bytes'] for x in W) >> 20
    out['goroutines_max'] = max(x['sched/goroutines:goroutines'] for x in W)
    out['fds_max'] = max(x.get('fds', 0) for x in W); out['threads_max'] = max(x['threads'] for x in W)
    out['io_r_mb'] = (b['io_r'] - a['io_r']) >> 20; out['io_w_mb'] = (b['io_w'] - a['io_w']) >> 20
    out['majflt'] = b['majflt'] - a['majflt']
    if 'fsync_n' in b:  # sync study (zeros3lab.sync): every engine fsync counted and timed; dirSync coalescing
        out['fsync_n'] = b['fsync_n'] - a['fsync_n']; out['fsync_s'] = round((b['fsync_ns'] - a['fsync_ns']) / 1e9, 2)
        out['dsync_req'] = b['dsync_req'] - a['dsync_req']; out['dsync_exec'] = b['dsync_exec'] - a['dsync_exec']
    out['store_gb_start'] = round(a['store_bytes'] / 2**30, 3); out['store_gb_load_end'] = round(b['store_bytes'] / 2**30, 3)
    bt = sum((W[i]['t'] - W[i - 1]['t']) * W[i]['store_bytes'] for i in range(1, len(W)))
    out['byte_time_gbs'] = round(bt / 2**30, 1)
    out['maint_passes'] = b['maint_passes'] - a['maint_passes']; out['verifs'] = b['verifs'] - a['verifs']
    cc = (b['cc_hits'] - a['cc_hits'], b['cc_miss'] - a['cc_miss'])
    out['cc_hit'] = round(cc[0] / max(1, sum(cc)), 3)
    mc = (b['mc_hits'] - a['mc_hits'], b['mc_miss'] - a['mc_miss'])
    out['mc_hit'] = round(mc[0] / max(1, sum(mc)), 3)
    if 'opt' in b:
        out['opt_slices'] = b['opt'].get('slices', 0) - a.get('opt', {}).get('slices', 0)
        out['opt_conv'] = b['opt'].get('converged', 0)
    try: out['store_gb_final'] = round(int(open(os.path.join(d, 'store_bytes_end')).read()) / 2**30, 3)
    except Exception: pass
    # background progress inside the load window: maintenance passes finished, the first optimize slice, one verify
    import datetime
    def ts(x): return datetime.datetime.fromisoformat(x.replace('Z', '+00:00')[:26] + '+00:00' if '.' in x else x.replace('Z', '+00:00')).timestamp()
    rec = wr = 0; slices = []
    for ln in open(os.path.join(d, 'srv.log')):
        m = re.search(r'maintenance pass: (\{.*\})', ln)
        if m:
            j = json.loads(m.group(1))
            try: fin = ts(j['finished'])
            except Exception: continue
            if a['t'] <= fin <= b['t']:
                rec += j.get('bytes_reclaimed', 0); wr += j.get('bytes_written', 0)
        m = re.search(r'optimize slice: (\{.*\})', ln)
        if m:
            j = json.loads(m.group(1))
            if j.get('nodes', 0) > 0 and not j.get('error'): slices.append(j['seconds'])
    out['maint_reclaimed_mb'] = rec >> 20; out['maint_written_mb'] = wr >> 20
    out['maint_reclaim_mb_s'] = round((rec / 2**20) / wall, 1)
    if slices: out['opt_slice_s'] = round(slices[0], 1)
    vd = [float(m.split(':')[1]) for x in L for m in x.get('marks', []) if m.startswith('verify_done:')]
    tload0 = a['t']
    if vd: out['verify_s'] = round(vd[0], 1)
    out['verify_end_t'] = (vd[0] if vd else None)
    # client side
    rows = list(csv.DictReader(open(os.path.join(d, 'req.csv'))))
    cls = {}
    okb = 0; ok = 0
    for r in rows:
        c = cls.setdefault(r['cls'], {'lat': [], 'svc': [], 'drop': 0, 'err': 0})
        if r['drop'] == 'true': c['drop'] += 1; continue
        if r['err'] == 'true': c['err'] += 1; continue
        c['lat'].append(float(r['end_ms']) - float(r['intend_ms'])); c['svc'].append(float(r['end_ms']) - float(r['start_ms']))
        okb += int(r['bytes']); ok += 1
    lw = float(json.load(open(os.path.join(d, 'load.json')))['wall_s'])
    out['offered'] = len(rows); out['ok'] = ok; out['ok_per_s'] = round(ok / lw, 1)
    out['useful_mb'] = okb >> 20; out['useful_mb_per_cpu_s'] = round((okb / 2**20) / max(cpu, 1e-9), 1)
    al = []
    for k, c in sorted(cls.items()):
        al += c['lat']
        out[k] = {'n': len(c['lat']), 'drop': c['drop'], 'err': c['err'], 'p50': round(q(c['lat'], .5) or 0, 1),
                  'p95': round(q(c['lat'], .95) or 0, 1), 'p99': round(q(c['lat'], .99) or 0, 1), 'q_p99': round(q([x - y for x, y in zip(c['lat'], c['svc'])], .99) or 0, 1)}
    out['all'] = {'p50': round(q(al, .5), 1), 'p95': round(q(al, .95), 1), 'p99': round(q(al, .99), 1)}
    rd = [x for k in ('get_range', 'get_small', 'head', 'list') if k in cls for x in cls[k]['lat']]
    if out.get('verify_s'):
        lim = out['verify_s'] * 1000
        rv = [float(r['end_ms']) - float(r['intend_ms']) for r in rows if r['cls'] in ('get_range', 'get_small', 'head', 'list') and r['drop'] != 'true' and r['err'] != 'true' and float(r['intend_ms']) < lim]
        out['read_during_bg'] = {'n': len(rv), 'p50': round(q(rv, .5) or 0, 1), 'p99': round(q(rv, .99) or 0, 1)}
    out['read'] = {'p50': round(q(rd, .5), 1), 'p99': round(q(rd, .99), 1), 'p999': round(q(rd, .999), 1)}
    out['drops'] = sum(c['drop'] for c in cls.values()); out['errs'] = sum(c['err'] for c in cls.values())
    return out

if __name__ == '__main__':
    for d in sys.argv[1:]:
        print(json.dumps(summarize(d)))
