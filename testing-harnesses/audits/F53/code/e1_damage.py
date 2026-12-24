#!/usr/bin/env python3
"""E1 damage parity: a copy of the store with bytes flipped in every third pack (header area, middle, last record
area; each write fsynced), scrubbed by pin and candidate with one worker; the reports must be equal (with several workers the 256 issues a report lists depend on which pack finished first, in the pin as well).
usage: e1_damage.py STORE WORK PIN CAND"""
import json, os, sys, glob, shutil, subprocess, random
store, work, pin, cand = sys.argv[1:5]
shutil.rmtree(work, ignore_errors=True); shutil.copytree(store, work)
env = {k: v for k, v in os.environ.items() if not k.startswith('AWS_')}
r = random.Random(53)
packs = sorted(glob.glob(work + '/packs/*.pack'))
hit = []
for p in packs[::3]:
    n = os.path.getsize(p)
    with open(p, 'r+b') as f:
        for off in (64 + r.randrange(max(1, n // 8)), n // 2 + r.randrange(max(1, n // 8)), max(0, n - 200 - r.randrange(max(1, n // 8)))):
            f.seek(off); b = f.read(1); f.seek(off); f.write(bytes([b[0] ^ 0x10]))
        f.flush(); os.fsync(f.fileno())
    hit.append(os.path.basename(p))
out = {}
for name, b in (('pin', pin), ('cand', cand)):
    res = subprocess.run([b, 'scrub', '-store', work, '-workers', '1'], capture_output=True, env=env)
    rep = json.loads(res.stdout)
    out[name] = rep
    rep.pop('cached_pack_bytes', None)
same = out['pin'] == out['cand']
print(json.dumps({'store': store, 'packs': len(packs), 'damaged_packs': len(hit), 'pin_issues': out['pin']['issue_count'],
                  'cand_issues': out['cand']['issue_count'], 'reports_equal_but_cached_field': same}))
