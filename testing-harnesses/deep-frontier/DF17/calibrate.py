#!/usr/bin/env python3
"""DF17-A: planner prediction versus native allocation, from archived DF receipts.

Every native lane in DF8-DF16 logged the optimizer's planned state (DF3OPT,
`plannable`) and then the store's measured allocation (DF8_CONTROL_ALLOC,
DF9_PACK). This pairs them per (log, test path, family, lane) and writes one
TSV row per lane. No engine run is needed; the inputs are hashed in the output.

usage: calibrate.py OUT.tsv LOG...
"""
import gzip, hashlib, json, sys

def lines(path):
    op = gzip.open if path.endswith('.gz') else open
    with op(path, 'rt', errors='replace') as f:
        yield from f

def main():
    out, paths = sys.argv[1], sys.argv[2:]
    rows, hashes = [], []
    for p in paths:
        hashes.append((p, hashlib.sha256(open(p, 'rb').read()).hexdigest()))
        run, plans = '', {}
        cur = {}
        for ln in lines(p):
            if ln.startswith('=== RUN'):
                run = ln.split()[-1]
                continue
            tag, _, body = ln.partition(' ')
            if tag not in ('DF3OPT', 'DF8_CONTROL_ALLOC', 'DF9_PACK', 'DF8_SIGNED', 'DF8_SIGNED_COLD'):
                continue
            try:
                d = json.loads(body)
            except ValueError:
                continue
            key = (run, d.get('family'), d.get('lane'))
            if tag == 'DF3OPT':
                if d.get('state', 'visible') != 'visible':
                    continue
                pl = d.get('plannable') or d.get('planned') or {}
                cur[key] = r = {
                    'log': p, 'run': run, 'family': d.get('family'), 'lane': d.get('lane'),
                    'pred_bytes': pl.get('bytes'), 'pred_layout': pl.get('layout_allocated_bytes'),
                    'pred_meta': pl.get('meta_bytes'), 'pred_components': pl.get('components'),
                    'pred_logical': pl.get('logical_component_bytes'),
                    'deltas': pl.get('deltas'), 'reps': pl.get('reps'), 'pins': pl.get('pins'), 'cdc': pl.get('cdc'),
                    'max_depth': pl.get('max_depth'), 'cpu_s': d.get('cpu_ns', 0) / 1e9,
                    'search_s': d.get('search_seconds'), 'cand_s': d.get('candidate_seconds'),
                    'heap_mib': d.get('heap_mib'), 'plan_alloc_gb': (d.get('planning_allocated_bytes') or 0) / 1e9,
                    'evals': d.get('evals'), 'options': d.get('options'),
                    'pred_cold4k_us': pl.get('cold_4k_us'), 'pred_cold64k_us': pl.get('cold_64k_us'),
                    'pred_write': pl.get('write_bytes'), 'io_write': (d.get('io') or {}).get('write_bytes'),
                    'io_wchar': (d.get('io') or {}).get('wchar'), 'applied': d.get('applied'),
                }
                rows.append(r)
            elif tag == 'DF8_CONTROL_ALLOC':
                r = cur.get(key)
                if r is not None:
                    st = d['state']
                    r[st + '_alloc'] = d['alloc']
                    r[st + '_packs'] = d['packs']
                    r[st + '_manifests'] = d.get('manifests')
            elif tag == 'DF8_SIGNED_COLD':
                r = cur.get(key)
                if r is not None and d.get('state') == 'visible':
                    for cls, lat in d.get('latency_ns', {}).items():
                        r.setdefault('_cold_' + cls, []).extend(lat)
            elif tag == 'DF8_SIGNED':
                r = cur.get(key)
                if r is not None and d.get('state') == 'visible' and d.get('round') == 1:
                    p50 = d['p50_p95_p99_ns']
                    r['warm4k_p50_us'] = p50['range4'][0] / 1e3
                    r['warm64k_p50_us'] = p50['range64'][0] / 1e3
            elif tag == 'DF9_PACK':
                r = cur.get(key)
                if r is not None and d.get('state') == 'visible':
                    for k in ('pack_payload_bytes', 'pack_record_headers', 'pack_index_bytes', 'pack_records', 'pack_extent'):
                        r['v_' + k] = d.get(k)
    for r in rows:
        for cls in ('range4', 'range64'):
            lat = sorted(r.pop('_cold_' + cls, []))
            if lat:
                r['cold%s_p50_us' % ('4k' if cls == 'range4' else '64k')] = lat[len(lat) // 2] / 1e3
                r['cold%s_n' % ('4k' if cls == 'range4' else '64k')] = len(lat)
    cols = []
    for r in rows:
        for k in r:
            if k not in cols:
                cols.append(k)
    with open(out, 'w') as f:
        f.write('\t'.join(cols) + '\n')
        for r in rows:
            f.write('\t'.join('' if r.get(c) is None else (f'{r[c]:.4g}' if isinstance(r[c], float) else str(r[c])) for c in cols) + '\n')
    with open(out + '.inputs', 'w') as f:
        for p, h in hashes:
            f.write(f'{h}  {p}\n')
    print(f'{len(rows)} planned lanes, {sum(1 for r in rows if "visible_alloc" in r)} with native allocation', file=sys.stderr)

if __name__ == '__main__':
    main()
