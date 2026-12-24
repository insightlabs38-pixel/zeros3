#!/usr/bin/env python3
"""E3/E4: protection sets, pin vs candidate, interleaved ABBA.
encode: protect init (local, -m M) on a copy of the store, then `protect sync` timed; set files hashed (must be equal).
domains: protect init with D domain directories on this one disk (-allow-shared-device; mechanism, not availability),
m=2, sync; then the store's pack files and the files of 2 domains are deleted and `protect repair` timed (it rebuilds
the packs by decoding, publishes each after proof, ends with verify -deep); rebuilt packs hashed against the originals.
local-damage: local sets, 1 MiB overwritten in every pack of at least 4 MiB, `protect repair` timed.
usage: e3_protect.py PRISTINE WORK OUT.jsonl ROUNDS ARM=BIN ..."""
import json, os, sys, time, glob, shutil, subprocess, hashlib

def env():
    return {k: v for k, v in os.environ.items() if not k.startswith('AWS_')}

def run(cmd):
    t0 = time.time()
    p = subprocess.Popen(cmd, stdout=subprocess.PIPE, stderr=subprocess.PIPE, env=env())
    out, err = p.communicate()
    _, st, ru = os.wait4(p.pid, 0) if False else (0, p.returncode, None)
    return out, err, time.time() - t0, p.returncode

def timed(cmd):
    t0 = time.time()
    p = subprocess.Popen(cmd, stdout=subprocess.PIPE, stderr=subprocess.PIPE, env=env())
    out = p.stdout.read(); err = p.stderr.read()
    _, status, ru = os.wait4(p.pid, 0)
    return out, err, time.time() - t0, ru.ru_utime + ru.ru_stime, ru.ru_maxrss / 1024, os.waitstatus_to_exitcode(status)

def tree_hash(d, pat):
    h = hashlib.sha256()
    for f in sorted(glob.glob(os.path.join(d, pat), recursive=True)):
        if os.path.isfile(f):
            h.update(os.path.relpath(f, d).encode()); h.update(open(f, 'rb').read())
    return h.hexdigest()[:16]

def packs(store):
    return sorted(glob.glob(os.path.join(store, 'packs', '*.pack')))

def fresh(pristine, work):
    shutil.rmtree(work, ignore_errors=True)
    shutil.copytree(pristine, os.path.join(work, 'store'), symlinks=True)
    return os.path.join(work, 'store')

def encode(arm, b, pristine, work, m):
    s = fresh(pristine, work)
    o, e, *_ = timed([b, 'protect', 'init', '-store', s, '-m', str(m)])
    assert _[-1] == 0, e
    out, err, wall, cpu, rss, code = timed([b, 'protect', 'sync', '-store', s])
    assert code == 0, err
    return {'cell': f'encode-local-m{m}', 'arm': arm, 'wall_s': round(wall, 3), 'cpu_s': round(cpu, 3), 'maxrss_mb': round(rss, 1),
            'set_hash': tree_hash(s, 'protect/**/*.zps'), 'set_mb': round(sum(os.path.getsize(f) for f in glob.glob(os.path.join(s, 'protect', '**', '*.zps'), recursive=True)) / 1e6, 1)}

def domains(arm, b, pristine, work, d):
    s = fresh(pristine, work)
    doms = [os.path.join(work, f'dom{i}') for i in range(d)]
    for x in doms:
        os.makedirs(x)
    args = [b, 'protect', 'init', '-store', s, '-m', '2', '-allow-shared-device']
    for x in doms:
        args += ['-domain', x]
    o, e, *_ = timed(args); assert _[-1] == 0, e
    o, e, *_ = timed([b, 'protect', 'sync', '-store', s]); assert _[-1] == 0, e
    orig = {os.path.basename(p): hashlib.sha256(open(p, 'rb').read()).hexdigest() for p in packs(s)}
    for p in packs(s):
        os.remove(p)
    for x in doms[:2]:  # two domains lost
        for f in glob.glob(os.path.join(x, '**', '*.zps'), recursive=True):
            os.remove(f)
    out, err, wall, cpu, rss, code = timed([b, 'protect', 'repair', '-store', s])
    back = {os.path.basename(p): hashlib.sha256(open(p, 'rb').read()).hexdigest() for p in packs(s)}
    return {'cell': f'repair-domains{d}-m2', 'arm': arm, 'wall_s': round(wall, 3), 'cpu_s': round(cpu, 3), 'maxrss_mb': round(rss, 1),
            'exit': code, 'packs_back': sum(back.get(k) == v for k, v in orig.items()), 'packs': len(orig), 'tail': err.decode()[-200:] if code else ''}

def local_damage(arm, b, pristine, work):
    s = fresh(pristine, work)
    o, e, *_ = timed([b, 'protect', 'init', '-store', s]); assert _[-1] == 0, e
    o, e, *_ = timed([b, 'protect', 'sync', '-store', s]); assert _[-1] == 0, e
    orig, hit = {}, 0
    for p in packs(s):
        orig[os.path.basename(p)] = hashlib.sha256(open(p, 'rb').read()).hexdigest()
        n = os.path.getsize(p)
        if n >= 4 << 20:
            with open(p, 'r+b') as f:
                f.seek(n // 3); f.write(os.urandom(1 << 20)); f.flush(); os.fsync(f.fileno())
            hit += 1
    out, err, wall, cpu, rss, code = timed([b, 'protect', 'repair', '-store', s])
    back = {os.path.basename(p): hashlib.sha256(open(p, 'rb').read()).hexdigest() for p in packs(s)}
    return {'cell': 'repair-local-1MiB', 'arm': arm, 'wall_s': round(wall, 3), 'cpu_s': round(cpu, 3), 'maxrss_mb': round(rss, 1),
            'exit': code, 'damaged': hit, 'packs_back': sum(back.get(k) == v for k, v in orig.items()), 'packs': len(orig), 'tail': err.decode()[-200:] if code else ''}

pristine, work, out, rounds = sys.argv[1], sys.argv[2], sys.argv[3], int(sys.argv[4])
arms = [a.split('=', 1) for a in sys.argv[5:]]
cells = os.environ.get('CELLS', 'enc2,enc4,dom8,local').split(',')
with open(out, 'a') as f:
    for r in range(rounds):
        for cell in cells:
            for name, b in arms + arms[::-1]:
                if cell == 'enc2': rec = encode(name, b, pristine, work, 2)
                elif cell == 'enc4': rec = encode(name, b, pristine, work, 4)
                elif cell == 'dom8': rec = domains(name, b, pristine, work, 8)
                elif cell == 'local': rec = local_damage(name, b, pristine, work)
                rec['round'] = r
                f.write(json.dumps(rec) + '\n'); f.flush(); print(json.dumps(rec), flush=True)
