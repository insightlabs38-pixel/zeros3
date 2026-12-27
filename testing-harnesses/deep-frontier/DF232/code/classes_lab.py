#!/usr/bin/env python3
"""classes_lab.py WORK RELEASES BIN [ROUNDS] [interleaved [GOLD]]: the cost of one root's stronger protection, as a class (DF232) and as the store's own m.

A served store takes every release of RELEASES into bucket bulk and the newest one into bucket gold (so gold shares its packs with
bulk), with segments of 4 MiB so that content reaches packs. Then, on copies of the store directory, three arms run `protect init`
and `protect sync` with the CLI:
  base   m=1 for all packs (what bulk asks for)
  store  m=3 for all packs (the incumbent way to give gold 3)
  class  m=1, and `protect class -root bucket:gold -m 3`
Every arm is then served with `-maintenance all` until two passes write nothing (the class arm's passes put gold's records apart).
raw/classes_lab.jsonl (first run, CLI sync without maintenance) is the class without placement.
With "interleaved", every file of every release goes in gzipped (incompressible small objects), the newest release's to gold, the
others' to bulk, one gold object after every eight of bulk: segments, and so packs, mix both. GOLD (a directory of one release)
takes the place of the newest release in gold, which then shares nothing with bulk.
Each line: arm, sync wall and CPU seconds, set bytes allocated, packs by geometry, the classes' scan time, and for the class arm the
receipt of `protect commitments -deep` (met, packs at class, shared packs) and its wall time. Arms alternate order by round.
"""
import datetime, hashlib, hmac, http.client, json, os, re, resource, shutil, socket, subprocess, sys, time

W, D, B = sys.argv[1], sys.argv[2], sys.argv[3]
R = int(sys.argv[4]) if len(sys.argv) > 4 else 2
MIXED = len(sys.argv) > 5 and sys.argv[5] == 'interleaved'
GOLD = sys.argv[6] if len(sys.argv) > 6 else None
AK, SK = 'AKIAZEROS3EXAMPLE01', 'zeros3exampleSecretKeyForM1TestingOnly01'
for v in ('AWS_ACCESS_KEY_ID', 'AWS_SECRET_ACCESS_KEY', 'AWS_SESSION_TOKEN', 'AWS_REGION', 'AWS_DEFAULT_REGION'):
    os.environ.pop(v, None)
key = lambda v: [int(x) if x.isdigit() else x for x in re.split(r'(\d+)', v)]


def req(port, m, path, body=b''):
    now = datetime.datetime.now(datetime.timezone.utc); d = now.strftime('%Y%m%dT%H%M%SZ'); e = hashlib.sha256(body).hexdigest(); host = f'127.0.0.1:{port}'
    sh = 'host;x-amz-content-sha256;x-amz-date'; cr = f'{m}\n{path}\n\nhost:{host}\nx-amz-content-sha256:{e}\nx-amz-date:{d}\n\n{sh}\n{e}'
    sc = f'{d[:8]}/us-east-1/s3/aws4_request'; ts = f'AWS4-HMAC-SHA256\n{d}\n{sc}\n{hashlib.sha256(cr.encode()).hexdigest()}'
    k = ('AWS4' + SK).encode()
    for x in (d[:8], 'us-east-1', 's3', 'aws4_request'):
        k = hmac.new(k, x.encode(), hashlib.sha256).digest()
    sig = hmac.new(k, ts.encode(), hashlib.sha256).hexdigest()
    c = http.client.HTTPConnection('127.0.0.1', port, timeout=600)
    c.request(m, path, body=body, headers={'x-amz-date': d, 'x-amz-content-sha256': e, 'Authorization': f'AWS4-HMAC-SHA256 Credential={AK}/{sc}, SignedHeaders={sh}, Signature={sig}'})
    r = c.getresponse(); b = r.read()
    if r.status >= 300:
        sys.exit(f'{m} {path}: {r.status} {b[:300]}')
    return b


def build(st):
    shutil.rmtree(st, ignore_errors=True)
    s = socket.socket(); s.bind(('127.0.0.1', 0)); port = s.getsockname()[1]; s.close()
    env = dict(os.environ, ZEROS3_SEGMENT_TARGET_MIB='4')
    p = subprocess.Popen([B, 'serve', '-store', st, '-addr', f'127.0.0.1:{port}', '-maintenance', 'off'], stdout=subprocess.DEVNULL, stderr=subprocess.STDOUT, env=env)
    while True:
        try:
            socket.create_connection(('127.0.0.1', port), 1).close(); break
        except OSError:
            time.sleep(.02)
    req(port, 'PUT', '/bulk'); req(port, 'PUT', '/gold')
    rels = sorted(os.listdir(D), key=key)
    if MIXED:
        import gzip, itertools, urllib.parse
        def files(top):
            for a, _, fs in sorted(os.walk(top)):
                for f in sorted(fs):
                    p = os.path.join(a, f)
                    yield os.path.relpath(p, top), gzip.compress(open(p, 'rb').read(), mtime=0)
        gold = files(GOLD or f'{D}/{rels[-1]}')
        bulk = itertools.chain.from_iterable(((f'{r}/{n}', b) for n, b in files(f'{D}/{r}')) for r in (rels if GOLD else rels[:-1]))
        n = 0
        for name, body in bulk:
            req(port, 'PUT', '/bulk/' + urllib.parse.quote(name), body); n += 1
            if n % 8 == 0:
                g = next(gold, None)
                if g:
                    req(port, 'PUT', '/gold/' + urllib.parse.quote(g[0]), g[1])
        for name, body in gold:
            req(port, 'PUT', '/gold/' + urllib.parse.quote(name), body)
        p.terminate(); p.wait()
        return
    for v in rels:
        subprocess.run([B, 'sync', '-endpoint', f'http://127.0.0.1:{port}', f'{D}/{v}', f's3://bulk/{v}/'], check=True, stdout=subprocess.DEVNULL)
    subprocess.run([B, 'sync', '-endpoint', f'http://127.0.0.1:{port}', f'{D}/{rels[-1]}', 's3://gold/'], check=True, stdout=subprocess.DEVNULL)
    p.terminate(); p.wait()


def cli(*a):
    t0 = time.time(); r0 = resource.getrusage(resource.RUSAGE_CHILDREN)
    out = subprocess.run([B, *a], capture_output=True, text=True)
    r1 = resource.getrusage(resource.RUSAGE_CHILDREN)
    return out, time.time() - t0, (r1.ru_utime - r0.ru_utime) + (r1.ru_stime - r0.ru_stime)


def serve_passes(st):
    s = socket.socket(); s.bind(('127.0.0.1', 0)); port = s.getsockname()[1]; s.close()
    p = subprocess.Popen([B, 'serve', '-store', st, '-addr', f'127.0.0.1:{port}', '-maintenance', 'all', '-maintenance-interval', '0'], stdout=subprocess.DEVNULL, stderr=subprocess.STDOUT)
    while True:
        try:
            socket.create_connection(('127.0.0.1', port), 1).close(); break
        except OSError:
            time.sleep(.02)
    M = '/_zeros3/v1/maintenance'; passes = split = written = idle = 0
    t0 = time.time()
    while idle < 2 and passes < 20:
        was = json.loads(req(port, 'GET', M))['passes']; req(port, 'POST', M)
        while True:
            r = json.loads(req(port, 'GET', M))
            if r['passes'] > was and not r['running']:
                break
            time.sleep(.01)
        last = r['last']; passes += 1
        split += last.get('class_split_packs', 0); written += last.get('bytes_written', 0)
        idle = idle + 1 if last.get('packs_written', 0) == 0 else 0
    wall = time.time() - t0
    f = open(f'/proc/{p.pid}/stat').read().rsplit(') ', 1)[1].split()
    p.terminate(); p.wait()
    return {'passes': passes, 'split_packs': split, 'rewritten_bytes': written, 'wall_s': round(wall, 3), 'server_cpu_s': (int(f[11]) + int(f[12])) / 100}


def arm(name, src, rnd):
    st = f'{W}/{name}'; shutil.rmtree(st, ignore_errors=True)
    subprocess.run(['cp', '-a', src, st], check=True)
    m = '3' if name == 'store' else '1'
    out, _, _ = cli('protect', 'init', '-store', st, '-m', m)
    if out.returncode:
        sys.exit(out.stderr)
    if name == 'class':
        out, _, _ = cli('protect', 'class', '-store', st, '-root', 'bucket:gold', '-m', '3')
        if out.returncode:
            sys.exit(out.stderr)
    out, wall, cpu = cli('protect', 'sync', '-store', st)
    if out.returncode:
        sys.exit(f'{name} sync: {out.stdout[-800:]} {out.stderr[-800:]}')
    rep = json.loads(out.stdout)
    served = serve_passes(st)
    status = json.loads(cli('protect', 'status', '-store', st)[0].stdout)
    line = {'arm': name, 'round': rnd, 'sync_wall_s': round(wall, 3), 'sync_cpu_s': round(cpu, 3), 'packs': status['packs'],
            'pack_bytes': status['pack_bytes'], 'set_allocated_bytes': status['set_allocated_bytes'],
            'overhead': round(status['set_allocated_bytes'] / max(1, status['pack_bytes']), 4), 'geometries': status['sets_by_geometry'],
            'classes_scan_us': (rep.get('classes') or {}).get('us', 0), 'classes': rep.get('classes'), 'served': served}
    if name == 'class':
        out, wall, cpu = cli('protect', 'commitments', '-store', st, '-deep')
        r = json.loads(out.stdout)
        g = r['roots'][0]
        line['receipt'] = {'exit': out.returncode, 'wall_s': round(wall, 3), 'met': g['met'], 'packs': g['packs'], 'at_class': g['packs_at_class'],
                           'verified': g['packs_verified'], 'shared': g['shared_packs'], 'loose': g['loose_bytes'], 'geometries': g['geometries']}
    print(json.dumps(line), flush=True)


src = f'{W}/source'
build(src)
for r in range(R):
    order = ['base', 'store', 'class']
    for name in (order if r % 2 == 0 else order[::-1]):
        arm(name, src, r)
