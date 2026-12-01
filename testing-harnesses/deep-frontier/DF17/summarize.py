#!/usr/bin/env python3
"""Summarize DF17 logs.

frontier: DF17_FRONTIER rows -> one TSV row per (family, joint, weight, algorithm)
native:   DF3OPT + DF8_CONTROL_ALLOC + DF8_SIGNED(_COLD) + DF17_REPLAN -> one row per (family, lane)

usage: summarize.py frontier OUT.tsv LOG...
       summarize.py native OUT.tsv LOG...
"""
import gzip, json, statistics, sys


def records(paths):
    for p in paths:
        op = gzip.open if p.endswith('.gz') else open
        with op(p, 'rt', errors='replace') as f:
            for ln in f:
                tag, _, body = ln.partition(' ')
                if tag.startswith('DF') and body.startswith('{'):
                    try:
                        yield tag, json.loads(body)
                    except ValueError:
                        pass


def write(out, rows):
    cols = []
    for r in rows:
        for k in r:
            if k not in cols:
                cols.append(k)
    with open(out, 'w') as f:
        f.write('\t'.join(cols) + '\n')
        for r in rows:
            f.write('\t'.join('' if r.get(c) is None else (f'{r[c]:.6g}' if isinstance(r[c], float) else str(r[c])) for c in cols) + '\n')


def frontier(paths):
    rows = []
    for tag, d in records(paths):
        if tag != 'DF17_FRONTIER':
            continue
        oracle_j = d['oracle']['objective'] if d.get('oracle_parts') else None
        for alg in ('global', 'heuristic', 'forbid', 'local', 'oracle'):
            if alg not in d:
                continue
            st = d[alg]
            rows.append({'family': d['family'], 'joint': d['joint'], 'weight': d['weight'], 'read_weight': d.get('read_weight', 2), 'alg': alg,
                         'visible_pred': st.get('layout_allocated_bytes') or st['bytes'], 'closure': st['bytes'],
                         'survivor_pred': st['survivor_bytes'], 'pinned': st['survivor_pinned'],
                         'sparse_us': st['sparse_us'], 'cold4k_us': st['cold_4k_us'], 'deltas': st['deltas'], 'pins': st['pins'],
                         'max_depth': st['max_depth'], 'objective': st['objective'],
                         'regret': None if oracle_j is None else (st['objective'] - oracle_j) / oracle_j,
                         'solve_ms': d[alg + '_ns'] / 1e6, 'options': d['options'], 'build_s': d['build_ns'] / 1e9,
                         'build_alloc_mb': d['build_alloc_bytes'] / 1e6})
    return rows


def native(paths):
    rows, by = [], {}
    for tag, d in records(paths):
        key = (d.get('family'), d.get('lane'))
        r = by.get(key)
        if r is None and tag in ('DF8_CONTROL_ALLOC', 'DF3OPT', 'DF17_REPLAN'):
            r = by[key] = {'family': key[0], 'lane': key[1]}
            rows.append(r)
        if tag == 'DF3OPT':
            st = d['plannable']
            pre = 'replan_' if d['state'] == 'replan' else ''
            r[pre + 'pred_visible'] = st.get('layout_allocated_bytes') or st['bytes']
            r[pre + 'pred_survivor'] = st['survivor_bytes']
            r[pre + 'cpu_s'] = d['cpu_ns'] / 1e9
            r[pre + 'heap_mib'] = d['heap_mib']
            if not pre:
                r['deltas'], r['pins'], r['max_depth'] = st['deltas'], st['pins'], st['max_depth']
                r['changes'] = ' '.join(f"{c['key'].split('/')[-1][:2]}{c['to']}" for c in d.get('changes') or [])
                o = d.get('oracle')
                r['oracle_regret'] = None if not o else (st['objective'] - o['objective']) / o['objective']
                r['stage_write'] = d['io'].get('write_bytes')
        elif tag == 'DF8_CONTROL_ALLOC':
            r[d['state']] = d['alloc']
            r[d['state'] + '_packs'] = d['packs']
        elif tag == 'DF8_SIGNED' and d.get('round') == 1:
            p = d['p50_p95_p99_ns']
            for k in ('range4', 'range64', 'whole'):
                r[f"{d['state']}_warm_{k}_p50_ms"] = p[k][0] / 1e6
                r[f"{d['state']}_warm_{k}_p99_ms"] = p[k][2] / 1e6
        elif tag == 'DF8_SIGNED_COLD' and r is not None:
            for cls, lat in d.get('latency_ns', {}).items():
                r.setdefault('_cold', {}).setdefault((d['state'], cls), []).extend(lat)
        elif tag == 'DF17_LANE' and r is not None:
            r['heap_peak_mib'] = d['heap_peak'] >> 20
            r['lane_s'] = d['elapsed_ns'] / 1e9
        elif tag == 'DF17_STORE':
            r = by.get(('store', d['lane']))
            if r is None:
                r = by[('store', d['lane'])] = {'family': 'store', 'lane': d['lane']}
                rows.append(r)
            r[d['state']] = d['alloc']
            r[d['state'] + '_packs'] = d['packs']
            if d['state'] in ('visible', 'replanned'):
                r[d['state'] + '_opt_cpu_s'] = d['cpu_ns'] / 1e9
                r[d['state'] + '_write'] = (d.get('io') or {}).get('write_bytes')
        elif tag == 'DF17_REPLAN':
            r['rp_' + d['state']] = d['alloc']
            if d['state'] == 'replanned':
                r['rp_form'] = d['form']
                r['rp_cpu_s'] = d['cpu_ns'] / 1e9
                r['rp_write'] = (d.get('io') or {}).get('write_bytes')
    for r in rows:
        for (state, cls), lat in sorted(r.pop('_cold', {}).items()):
            lat.sort()
            r[f'{state}_cold_{cls}_p50_ms'] = lat[len(lat) // 2] / 1e6
            r[f'{state}_cold_{cls}_p95_ms'] = lat[min(len(lat) - 1, len(lat) * 95 // 100)] / 1e6
    return rows


if __name__ == '__main__':
    mode, out, paths = sys.argv[1], sys.argv[2], sys.argv[3:]
    write(out, frontier(paths) if mode == 'frontier' else native(paths))
