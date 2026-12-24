#!/usr/bin/env python3
"""E1: a series of QCOW2 images (successive releases) captured into ZeroS3 by each arm; one JSON line per step.
usage: e1_releases.py OUT.jsonl WORK ROUNDS PIN CAND IMG...   (images in release order)
Arms (fresh store each, images in order):
  pin-new    qemu-img convert to a staged raw file, then `volume import` of it as a new volume (the pin's path)
  pin-aa     the same again (A/A)
  pin-write  first image as pin-new; later ones staged and written over the head with `volume write` (pin, once)
  cand-new   `volume import -format qcow2` (in place), a new volume per image
  cand-into  `volume import -format qcow2 -into VOL` (next generation)
  cand-rcp   cand-into with -bucket/-key (exact image recipe), then the recipe's rebuild of every image
Rounds interleave the arms; per round the arm order rotates. Settling (repack -recompress, gc) runs once per arm in
round 1. Every generation's SHA-256 is compared with the staged raw image (qemu-img convert), the oracle."""
import json, os, shutil, subprocess, sys, time, hashlib
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from meas import timed, du

OUT, WORK, ROUNDS, PIN, CAND = sys.argv[1], sys.argv[2], int(sys.argv[3]), sys.argv[4], sys.argv[5]
IMGS = sys.argv[6:]
ENV = {k: v for k, v in os.environ.items() if not k.startswith('AWS_')}
SRV = os.path.join(os.path.dirname(os.path.abspath(__file__)), 'srv.sh')
os.makedirs(WORK, exist_ok=True)
log = open(OUT, 'a')

def emit(d):
    d['t'] = time.strftime('%Y-%m-%dT%H:%M:%SZ', time.gmtime())
    log.write(json.dumps(d) + '\n'); log.flush()

def oracle(img):
    """sha256 of the logical disk, from qemu-img's raw conversion (cached per image)"""
    p = img + '.oracle'
    if os.path.exists(p):
        return open(p).read().strip()
    raw = os.path.join(WORK, 'oracle.raw')
    subprocess.run(['qemu-img', 'convert', '-O', 'raw', img, raw], check=True)
    h = hashlib.sha256()
    with open(raw, 'rb') as f:
        while b := f.read(1 << 22):
            h.update(b)
    os.remove(raw)
    open(p, 'w').write(h.hexdigest())
    return h.hexdigest()

def fsum(p):
    """streamed: reading a whole image into this process would raise the peak RSS that wait4 reports for every later child"""
    h = hashlib.sha256()
    with open(p, 'rb') as f:
        while b := f.read(1 << 22):
            h.update(b)
    return h.hexdigest()

def vols(bin, st):
    r = subprocess.run([bin, 'volume', 'list', '-store', st], capture_output=True, text=True, env=ENV, check=True)
    return [v['volume'] for v in json.loads(r.stdout)]

def digest(bin, st, vol, gen):
    r = subprocess.run([bin, 'volume', 'digest', '-store', st, '-gen', str(gen), vol], capture_output=True, text=True, env=ENV, check=True)
    return json.loads(r.stdout)['sha256']

def mkbucket(bin, st, bucket):
    port = '127.0.0.1:9177'
    p = subprocess.Popen([SRV, bin, st, port], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    for _ in range(100):
        r = subprocess.run(['curl', '-s', '-o', '/dev/null', '-w', '%{http_code}', '--aws-sigv4', 'aws:amz:us-east-1:s3', '--user',
                            'AKIAZEROS3EXAMPLE01:zeros3exampleSecretKeyForM1TestingOnly01', '-X', 'PUT', '-H',
                            'x-amz-content-sha256: e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855',
                            f'http://{port}/{bucket}'], capture_output=True, text=True)
        if r.stdout == '200':
            break
        time.sleep(0.1)
    p.terminate(); p.wait()

def arm(name, rnd, settle):
    st = os.path.join(WORK, f'st-{name}')
    shutil.rmtree(st, ignore_errors=True)
    bin = PIN if name.startswith('pin') else CAND
    if name == 'cand-rcp':
        os.makedirs(st); mkbucket(bin, st, 'rcp')
    vol, before = None, 0
    for i, img in enumerate(IMGS):
        rec = dict(arm=name, round=rnd, step=i, image=os.path.basename(img), image_bytes=os.path.getsize(img))
        steps = []
        if name.startswith('pin'):
            stage = os.path.join(WORK, 'stage.raw')
            c = timed(['qemu-img', 'convert', '-O', 'raw', img, stage]); steps.append(c)
            rec['stage_written'] = c['written']
            if name == 'pin-write' and i > 0:
                with open(stage, 'rb') as f:
                    r = timed([bin, 'volume', 'write', '-store', st, '-offset', '0', vol], stdin=f, env=ENV)
            else:
                r = timed([bin, 'volume', 'import', '-store', st, stage], env=ENV)
            os.remove(stage)
        else:
            cmd = [bin, 'volume', 'import', '-store', st, '-format', 'qcow2']
            if name in ('cand-into', 'cand-rcp') and i > 0:
                cmd += ['-into', vol]
            if name == 'cand-rcp':
                cmd += ['-bucket', 'rcp', '-key', f'{i}.zqr']
            r = timed(cmd + [img], env=ENV)
            if r['rc'] == 0:
                o = json.loads(r['out'])
                rec['commit'] = o.get('commit'); rec['recipe'] = o.get('recipe')
        steps.append(r)
        if r['rc'] != 0:
            rec['error'] = r['err']; emit(rec); return
        rec.update(wall=round(sum(x['wall'] for x in steps), 3), cpu=round(sum(x['cpu'] for x in steps), 3),
                   rss_mb=max(x['rss_mb'] for x in steps), written=sum(x['written'] for x in steps),
                   import_wall=r['wall'], import_cpu=r['cpu'])
        vs = vols(bin, st)
        if vol is None or name in ('pin-new', 'pin-aa', 'cand-new'):
            vol = [v for v in vs if v != vol][-1] if name in ('pin-new', 'pin-aa', 'cand-new') and i > 0 else vs[-1]
        gen = 1 if name in ('pin-new', 'pin-aa', 'cand-new') else i + 1
        if rnd == 1:
            rec['exact'] = digest(bin, st, vol, gen) == oracle(img)
        after = du(st); rec['store_bytes'] = after; rec['added'] = after - before; before = after
        emit(rec)
    if name == 'cand-rcp':
        for i, img in enumerate(IMGS):
            out = os.path.join(WORK, 'rebuilt.img')
            r = timed([bin, 'volume', 'export', '-store', st, '-bucket', 'rcp', '-key', f'{i}.zqr', '-out', out, vol], env=ENV)
            ok = r['rc'] == 0 and fsum(out) == fsum(img)
            emit(dict(arm=name, round=rnd, step=i, what='rebuild', wall=r['wall'], cpu=r['cpu'], rss_mb=r['rss_mb'], exact=ok, err=r['err'][-300:]))
            if os.path.exists(out): os.remove(out)
    if settle:
        s = timed([bin, 'repack', '-store', st, '-apply', '-recompress'], env=ENV)
        g = timed([bin, 'gc', '-store', st], env=ENV)
        emit(dict(arm=name, round=rnd, what='settle', wall=s['wall'] + g['wall'], cpu=s['cpu'] + g['cpu'], store_bytes=du(st)))

ARMS = ['pin-new', 'cand-new', 'cand-into', 'pin-aa', 'cand-rcp']
for rnd in range(1, ROUNDS + 1):
    order = ARMS[rnd - 1:] + ARMS[:rnd - 1]
    if rnd == 1:
        order = order + ['pin-write']
    for a in order:
        arm(a, rnd, settle=(rnd == 1))
