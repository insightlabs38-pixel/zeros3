#!/usr/bin/env python3
"""E4: the repair stage alone (protectRepairFiles, no deep verify) of a store that lost every pack file and the set
files of L of D domains (m=2, so each pack's columns in those domains are decoded from k = D-2 others).
Lab test binaries built from code/lab/zeros3_f53lab_test.go.txt on each engine. ABBA, fresh copy of a template each run.
usage: e4_repair.py PRISTINE WORK D OUT.jsonl ROUNDS ARM=LABBIN ...   (PIN binary prepares the template)"""
import json, os, sys, time, glob, shutil, subprocess, hashlib
env = {k: v for k, v in os.environ.items() if not k.startswith('AWS_')}
pristine, work, D, out, rounds = sys.argv[1], sys.argv[2], int(sys.argv[3]), sys.argv[4], int(sys.argv[5])
arms = [a.split('=', 1) for a in sys.argv[6:]]
pin = '/home/user/bin/zeros3-pin'
W, T = work + '/live', work + '/template'
shutil.rmtree(work, ignore_errors=True); os.makedirs(W)
shutil.copytree(pristine, W + '/store')
doms = [f'{W}/dom{i}' for i in range(D)]
[os.makedirs(d) for d in doms]
a = [pin, 'protect', 'init', '-store', W + '/store', '-m', '2', '-allow-shared-device']
for d in doms: a += ['-domain', d]
assert subprocess.run(a, env=env, capture_output=True).returncode == 0
assert subprocess.run([pin, 'protect', 'sync', '-store', W + '/store'], env=env, capture_output=True).returncode == 0
orig = {os.path.basename(p): hashlib.sha256(open(p, 'rb').read()).hexdigest() for p in glob.glob(W + '/store/packs/*.pack')}
for p in glob.glob(W + '/store/packs/*.pack'): os.remove(p)
for d in doms[:2]:
    for f in glob.glob(d + '/**/*.zps', recursive=True): os.remove(f)
shutil.copytree(W, T, symlinks=True)
with open(out, 'a') as f:
    for r in range(rounds):
        for name, b in arms + arms[::-1]:
            shutil.rmtree(W); shutil.copytree(T, W, symlinks=True)
            p = subprocess.run([b, '-test.run', 'TestF53LabRepair', '-test.count=1'], env=dict(env, F53_STORE=W + '/store'), capture_output=True, cwd=work)
            line = next((l for l in p.stdout.decode().splitlines() if l.startswith('{')), None)
            rec = json.loads(line) if line else {'error': p.stdout.decode()[-300:] + p.stderr.decode()[-300:]}
            back = {os.path.basename(x): hashlib.sha256(open(x, 'rb').read()).hexdigest() for x in glob.glob(W + '/store/packs/*.pack')}
            rec.update({'cell': f'repair-stage-domains{D}-m2', 'arm': name, 'round': r, 'packs_exact': sum(back.get(k) == v for k, v in orig.items()), 'packs': len(orig)})
            f.write(json.dumps(rec) + '\n'); f.flush(); print(json.dumps(rec), flush=True)
