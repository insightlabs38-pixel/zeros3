#!/usr/bin/env python3
"""F35 compare: A/A bands, screening and confirmation deltas per FROZEN.md section 7.
usage: compare.py SCORED_DIR [screen|confirm|heldout] > out.txt ; also writes JSON next to stdout path if -o given"""
import json, os, sys, statistics as st

D = sys.argv[1]; MODE = sys.argv[2] if len(sys.argv) > 2 else 'screen'
def load(name):
    p = os.path.join(D, name, 'metrics.json')
    return json.load(open(p)) if os.path.exists(p) else None

PRIMARY = {c: [('LS', 'p99'), ('put_small', 'p99')] for c in ['S1', 'S2', 'S3', 'S4', 'S7', 'H1', 'H2', 'H3']}
PRIMARY.update({'S5': [('put_med', 'p50'), ('put_med', 'p99')], 'S8': [('put_med', 'p50'), ('put_med', 'p99')],
                'S6': [('put_small', 'p99'), ('fsync_per_put', None)]})
# metric -> (getter, floor, better direction -1 lower is better)
def g(m, k, q=None):
    v = m.get(k)
    if q: return v[q] if isinstance(v, dict) and v.get('n', 0) > 0 else None
    return v
OTHER = ['get_small', 'get_range', 'head', 'list', 'put_small', 'put_med', 'ingest', 'put_tiny', 'put_big']
def metrics(m):
    out = {}
    for k in ['LS'] + OTHER:
        for q in ['p50', 'p95', 'p99']:
            v = g(m, k, q)
            if v is not None: out[f'{k}.{q}'] = v
    for k in ['completed_per_s', 'cpu_s_per_gib', 'dev_per_payload', 'fsync_per_put', 'store_bytes_end', 'sched_gt1ms', 'maint_progress', 'drops']:
        if m.get(k) is not None: out[k] = m[k]
    out['root_commit'] = m.get('phases', {}).get('root_commit')
    out['root_group_size'] = m.get('phases', {}).get('root_group_size')
    return out
def floor(name):
    if name.endswith('.p95') or name.endswith('.p99'): return 0.10
    if name.endswith('.p50') or name in ('cpu_s_per_gib', 'completed_per_s'): return 0.05
    return 0.05
def rel(a, b):
    if a is None or b is None or b == 0: return None
    return (a - b) / b
def bands(cell):
    bs = {}
    for i in (1, 2, 3):
        a, b = load(f'{cell}_B_aa{i}a'), load(f'{cell}_B_aa{i}b')
        if not a or not b: continue
        ma, mb = metrics(a), metrics(b)
        for k in ma:
            r = rel(ma[k], mb.get(k))
            if r is None: continue
            bs.setdefault(k, []).append(abs(r))
    return {k: max(max(v), floor(k)) for k, v in bs.items()}
def guard(cell, arm, mb, mx, band):
    br, pareto = [], []
    if not mx.get('oracle_pass', False): br.append('oracle')
    if mx.get('errors', 0) > 0: br.append(f"errors {mx['errors']}")
    MB, MX = metrics(mb), metrics(mx)
    if MX.get('drops', 0) > MB.get('drops', 0) * (1 + band.get('drops', 0.05)) + 5: br.append('drops')
    r = rel(MX.get('completed_per_s'), MB.get('completed_per_s'))
    if r is not None and r < -0.02: br.append(f'throughput {r:+.1%}')
    r = rel(MX.get('cpu_s_per_gib'), MB.get('cpu_s_per_gib'))
    if r is not None and r > 0.05: br.append(f'cpu/GiB {r:+.1%}')
    r = rel(MX.get('dev_per_payload'), MB.get('dev_per_payload'))
    if r is not None and r > 0.05: br.append(f'dev/payload {r:+.1%}')
    r = rel(MX.get('store_bytes_end'), MB.get('store_bytes_end'))
    if r is not None and r > 0.02: br.append(f'store bytes {r:+.1%}')
    if cell == 'S4':
        r = rel(MX.get('maint_progress'), MB.get('maint_progress'))
        if r is not None and r < -0.10: br.append(f'maint progress {r:+.1%}')
    prim = {f'{k}.{q}' if q else k for k, q in PRIMARY[cell]}
    for c in OTHER:
        k = f'{c}.p99'
        if k in prim or k not in MX: continue
        r = rel(MX[k], MB.get(k)); bd = band.get(k, 0.10)
        if r is None: continue
        if r > 2 * bd: br.append(f'{k} {r:+.0%} (>2x band {bd:.0%})')
        elif r > bd: pareto.append(f'{k} {r:+.0%}')
    return br, pareto
def pairs(cell, arm, mode):
    if mode == 'screen': return [(f'{cell}_B_s{arm}', f'{cell}_{arm}_s1')]
    if mode == 'confirm': return [(f'{cell}_B_c{arm}{i}', f'{cell}_{arm}_c{i}') for i in (1, 2, 3)]
    return [(f'{cell}_B_h{i}', f'{cell}_{arm}_h{i}') for i in (1, 2, 3)]

out = {}
cells = sorted({n.split('_')[0] for n in os.listdir(D) if os.path.isdir(os.path.join(D, n))})
arms = ['C1', 'C2', 'P1', 'P2', 'P12', 'X']
for cell in cells:
    if cell not in PRIMARY: continue
    band = bands(cell)
    print(f'== {cell} bands: ' + ', '.join(f'{k} {band[k]:.0%}' for k, _ in [(f'{a}.{b}' if b else a, 0) for a, b in PRIMARY[cell]] for k in [k] if k in band))
    for arm in arms:
        ps = [(load(b), load(x)) for b, x in pairs(cell, arm, MODE)]
        ps = [(b, x) for b, x in ps if b and x]
        if not ps: continue
        res = {'pairs': len(ps), 'primary': {}, 'guard': [], 'pareto': [], 'mech': {}}
        for k, q in PRIMARY[cell]:
            name = f'{k}.{q}' if q else k
            ds = [rel(metrics(x).get(name), metrics(b).get(name)) for b, x in ps]
            ds = [d for d in ds if d is not None]
            if not ds: continue
            med = st.median(ds); bd = band.get(name, floor(name))
            same = all(d < 0 for d in ds) or all(d > 0 for d in ds)
            win = med < -bd and (MODE == 'screen' or (same and all(d < 0 for d in ds)))
            loss = med > bd and (MODE == 'screen' or same)
            res['primary'][name] = {'deltas': ds, 'median': med, 'band': bd, 'win': win, 'loss': loss,
                                    'base': [metrics(b).get(name) for b, x in ps], 'arm': [metrics(x).get(name) for b, x in ps]}
        for b, x in ps:
            br, pa = guard(cell, arm, b, x, band); res['guard'] += br; res['pareto'] += pa
        for name in ['sched_gt1ms', 'fsync_per_put', 'cpu_s_per_gib', 'root_commit', 'root_group_size', 'completed_per_s', 'dev_per_payload', 'store_bytes_end', 'maint_progress']:
            ds = [rel(metrics(x).get(name), metrics(b).get(name)) for b, x in ps]
            ds = [d for d in ds if d is not None]
            if ds: res['mech'][name] = st.median(ds)
        res['promote'] = any(v['win'] for v in res['primary'].values()) and not res['guard']
        out[f'{cell}/{arm}'] = res
        pr = '; '.join(f"{k} {v['median']:+.0%}{' WIN' if v['win'] else ''}{' LOSS' if v['loss'] else ''} [{', '.join(f'{d:+.0%}' for d in v['deltas'])}] (band {v['band']:.0%}, B {st.median(v['base']):.1f} -> {st.median(v['arm']):.1f})" for k, v in res['primary'].items())
        print(f"  {arm}: {pr}")
        print(f"      mech: " + ', '.join(f'{k} {v:+.0%}' for k, v in res['mech'].items()))
        if res['guard']: print(f"      GUARD: {res['guard']}")
        if res['pareto']: print(f"      pareto: {res['pareto']}")
        print(f"      => {'PROMOTE' if res['promote'] else 'no'}" if MODE == 'screen' else f"      => {'CONFIRMED WIN' if res['promote'] else 'not confirmed'}")
json.dump(out, open(os.path.join(D, f'compare_{MODE}.json'), 'w'), indent=1)
