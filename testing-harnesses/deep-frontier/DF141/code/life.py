#!/usr/bin/env python3
"""Cost of keeping sets during ingest and online maintenance: whole builds, interleaved. The time of the builder's own final verify and
inventories is in every arm. usage: life.py PINLAB CANDLAB TMP ROUNDS HIST_REDIS HIST_SERIES [STORES ARMS] > raw/life.jsonl"""
import json, os, shutil, subprocess, sys, time
pin, cand, tmp, rounds = sys.argv[1], sys.argv[2], sys.argv[3], int(sys.argv[4])
STORES, ARMS = (sys.argv[7].split(','), sys.argv[8].split(',')) if len(sys.argv) > 7 else (['redis', 'series', 'syn2'], ['pin', 'none', 'local', 'd3', 'pin2'])
SYN = dict(objects=800, median=262144, sigma=1.2, cap=50331648, steps=4, modify=.15, delete=.05, add=.05, seed=2)
for r in range(rounds):
    for name, src in (('redis', dict(real_dir=sys.argv[5])), ('series', dict(real_dir=sys.argv[6])), ('syn2', dict(syn=SYN))):
        for arm in ARMS if name in STORES else ():
            shutil.rmtree(tmp, ignore_errors=True); os.makedirs(tmp)
            c = dict(name=name, out=tmp, keep=3, seals=4, snap_every=2, **src)
            if arm == 'local': c['protect'] = dict(M=-1)
            if arm == 'd3': c['protect'] = dict(M=-1, SharedDevice=True, Domains=[f'{tmp}/dom{i}' for i in range(3)])
            t = time.time(); p = subprocess.Popen([pin if arm.startswith('pin') else cand, '-test.run', 'TestF47Build', '-test.timeout', '0'], env=dict(os.environ, F47_CFG=json.dumps(c)), stdout=subprocess.DEVNULL)
            _, st, ru = os.wait4(p.pid, 0); assert st == 0, (name, arm)
            L = [json.loads(l) for l in open(tmp + '/build.jsonl')]; P = [x for l in L for x in l.get('Protect') or []]
            print(json.dumps(dict(store=name, round=r, arm=arm, wall=round(time.time() - t, 2), cpu=round(ru.ru_utime + ru.ru_stime, 2), write_mb=round(ru.ru_oublock * 512 / 1e6), final_pack_mb=round(L[-1]['PackBytes'] / 1e6, 1),
                sync_s=round(sum(x['us'] for x in P) / 1e6, 2), encoded_pack_mb=round(sum(x['encoded']['pack_bytes'] for x in P) / 1e6, 1), set_mb=round(sum(x['encoded']['written_bytes'] for x in P) / 1e6, 1), retired=sum(x['retired_sets'] for x in P), uncovered_end=P[-1]['uncovered_packs'] if P else None)), flush=True)
shutil.rmtree(tmp)
