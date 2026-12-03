#!/usr/bin/env python3
"""Summarise the frozen holdout runs (HOLDOUT.md) and evaluate C1-C5.
usage: sumholdout.py RAWDIR   (cost.jsonl, engine_cold.txt, engine_cold_read.jsonl, ot.jsonl)"""
import json, os, re, sys

d = sys.argv[1]
eng, cold, coldr, ot = {}, {}, {}, {}
for l in open(os.path.join(d, 'cost.jsonl')):
    r = json.loads(l)
    am = r['after_maint']
    alloc = sum(c['alloc'] for c in am['classes'].values())
    eng[(r['family'], r['lane'])] = dict(alloc=alloc, objects=r['objects'], logical=r['logical'],
                                         get50=r['read_after_maint']['get_p50_us'], put_wb=r['put_write_bytes'])
for l in open(os.path.join(d, 'engine_cold.txt')):
    m = re.search(r'/([^/ ]+)-(v1|bin) cold_alloc=(\d+) verify=(\S+)', l)
    cold[(m.group(1), m.group(2))] = dict(alloc=int(m.group(3)), verify=m.group(4))
for l in open(os.path.join(d, 'engine_cold_read.jsonl')):
    r = json.loads(l)
    coldr[(r['family'], r['lane'])] = r['read']
for l in open(os.path.join(d, 'ot.jsonl')):
    r = json.loads(l)
    ra = r['read_after_maint']
    ot[(r['family'], r['label'])] = dict(alloc=r['after_maint']['alloc'], get50=ra['get_p50_us'], get99=ra['get_p99_us'],
                                         verify=ra['verify_objects'], heap=ra['open_heap_delta'], open=ra['open_s'],
                                         put_wb=r['put_write_bytes'], objects=r['objects'])
res = {}
fams = sorted({f for f, _ in eng}, key=['H-npm', 'H-json', 'H-ver', 'H-json2'].index)
for f in fams:
    e1, eb = eng[(f, 'v1')], eng[(f, 'bin')]
    c1, cb = cold[(f, 'v1')], cold[(f, 'bin')]
    r1 = coldr[(f, 'v1')]
    print(f'{f}: objects {e1["objects"]} logical {e1["logical"]:,}')
    print(f'  engine v1 hot {e1["alloc"]:>11,}  bin hot {eb["alloc"]:>11,}  cold v1 {c1["alloc"]:>11,} (GET p50 {r1["get_p50_us"]:.1f} us, verify {c1["verify"]})  cold bin {cb["alloc"]:>11,} (GET p50 {coldr[(f,"bin")]["get_p50_us"]:.1f})')
    for lab in ['lzrc-perobj-dict', 'flate-perobj', 'lzrc16k-dict', 'flate64k', 'lzrc64k-dict']:
        o = ot.get((f, lab))
        if not o:
            print(f'  OT {lab:17} MISSING')
            continue
        print(f'  OT {lab:17} {o["alloc"]:>11,}  vs cold v1 {o["alloc"]/c1["alloc"]-1:+.1%} vs cold bin {o["alloc"]/cb["alloc"]-1:+.1%} vs hot v1 {o["alloc"]/e1["alloc"]-1:+.1%}  GET p50 {o["get50"]:.1f} p99 {o["get99"]:.1f} us  open {o["open"]*1e3:.2f} ms heap {o["heap"]:,}  verified {o["verify"]}')
    p, fl, b64 = ot.get((f, 'lzrc-perobj-dict')), ot.get((f, 'flate-perobj')), ot.get((f, 'lzrc64k-dict'))
    c = {}
    small = f in ('H-npm', 'H-json', 'H-json2')  # C1/C2 as frozen (H-json2 supplementary, D1)
    if p and small:
        c['C1'] = dict(vs_cold_v1=p['alloc']/c1['alloc']-1, vs_cold_bin=p['alloc']/cb['alloc']-1,
                       get_ratio=p['get50']/r1['get_p50_us'])
        c['C1']['pass'] = c['C1']['vs_cold_v1'] <= -0.20 and c['C1']['vs_cold_bin'] <= -0.15 and c['C1']['get_ratio'] <= 1.5
    if fl and small:
        c['C2'] = dict(vs_hot_v1=fl['alloc']/e1['alloc']-1)
        c['C2']['pass'] = c['C2']['vs_hot_v1'] <= -0.15
    if fl and f == 'H-ver':
        c['C3'] = dict(vs_hot_v1=fl['alloc']/e1['alloc']-1)
        c['C3']['pass'] = abs(c['C3']['vs_hot_v1']) <= 0.03
    if p and b64 and small:
        c['C4'] = dict(gain=1-b64['alloc']/p['alloc'], get_ratio=b64['get50']/p['get50'])
        c['C4']['pass'] = c['C4']['gain'] >= 0.10 and c['C4']['get_ratio'] <= 3
    c['C5'] = all(o['verify'] == o['objects'] or o['verify'] > 0 for (ff, _), o in ot.items() if ff == f) and c1['verify'] == 'ok' and cb['verify'] == 'ok'
    res[f] = c
    for k, v in c.items():
        print('  ', k, json.dumps(v, default=lambda x: round(x, 4)))
json.dump(res, open(os.path.join(d, 'holdout_eval.json'), 'w'), indent=1, default=lambda x: round(x, 4))
