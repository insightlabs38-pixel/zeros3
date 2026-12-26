#!/usr/bin/env python3
# HOLDOUT.md: heldout.py ZEROS3 XDELTA3 OPENVCDIFF CONTENTS WORK [ROUNDS] > heldout.jsonl. One line per pair, arm and round.
import atexit, hashlib, json, os, shutil, subprocess, sys, time
Z, X, OV, C, W = sys.argv[1:6]; ROUNDS = int(sys.argv[6]) if len(sys.argv) > 6 else 3
os.environ.update(AWS_ACCESS_KEY_ID='minioadmin', AWS_SECRET_ACCESS_KEY='minioadmin')
A, B = 'http://127.0.0.1:19101', 'http://127.0.0.1:19102'
shutil.rmtree(W, ignore_errors=True); os.makedirs(W + '/t'); os.chdir(W)
def run(*a, out=None, inp=None):
    r = subprocess.run(a, stdout=open(out, 'wb') if out else subprocess.PIPE, stderr=subprocess.PIPE, stdin=open(inp, 'rb') if inp else None)
    if r.returncode: raise SystemExit(f'{a}: {r.stderr.decode()[-600:]}')
    return r.stdout
def curl(*a, out=None): return run('curl', '-sSf', '--aws-sigv4', 'aws:amz:us-east-1:s3', '--user', 'minioadmin:minioadmin', *a, out=out)
def serve(store, port):
    p = subprocess.Popen([Z, 'serve', '-store', store, '-addr', f'127.0.0.1:{port}', '-access-key', 'minioadmin', '-secret-key', 'minioadmin'], stdout=subprocess.DEVNULL, stderr=open(f'log{port}', 'ab'))
    atexit.register(p.kill)
    for _ in range(200):
        if subprocess.run(['curl', '-s', '-o', '/dev/null', f'http://127.0.0.1:{port}/']).returncode == 0: return p
        time.sleep(.05)
    raise SystemExit('no server')
def stop(p): p.terminate(); p.wait()
def sha(f):
    h = hashlib.sha256()
    with open(f, 'rb') as g:
        while b := g.read(1 << 20): h.update(b)
    return h.hexdigest()
def du(d): return sum(os.lstat(os.path.join(r, f)).st_blocks * 512 for r, _, l in os.walk(d) for f in l)
def lo(): return next(int(l.split()[1]) for l in open('/proc/net/dev') if l.strip().startswith('lo:'))
def uid(b): j = json.loads(b); return j.get('tree') or j.get('volume')
def get(e, r, f):  # a root's content into a file
    if r.startswith('s3://'): curl(e + r[4:], out=f)
    elif r.startswith('volume:'): run(Z, 'volume', 'export', '-endpoint', e, *(['-gen', r.split('@')[1]] if '@' in r else []), '-out', f, r[7:].split('@')[0])
    else:
        t, p = r[5:].split('/', 1); t, _, g = t.partition('@')
        run(Z, 'tree', 'cat', '-endpoint', e, *(['-gen', g] if g else []), t, p, out=f)
def put(e, f, r):
    if r.startswith('s3://'): curl('-T', f, e + r[4:])
    elif r.startswith('volume:'):
        run(Z, 'volume', 'resize', '-endpoint', e, '-size', str(os.path.getsize(f)), r[7:]); run(Z, 'volume', 'write', '-endpoint', e, '-offset', '0', r[7:], inp=f)
    else: t, p = r[5:].split('/', 1); run(Z, 'tree', 'put', '-endpoint', e, f, t, p)
f = lambda n: os.path.join(C, n)
def runs(a, b):  # changed ranges
    out = []
    with open(a, 'rb') as x, open(b, 'rb') as y:
        at = 0
        while q := y.read(65536):
            if q != x.read(65536):
                if out and out[-1][1] == at: out[-1][1] = at + len(q)
                else: out.append([at, at + len(q)])
            at += len(q)
    return out
# the stores
pa = serve('A', 19101)
curl('-X', 'PUT', A + '/b')
for n in ('tar1', 'tar2', 'so1', 'so2'): curl('-T', f(n), f'{A}/b/{n}')
stop(pa)
vol = uid(run(Z, 'volume', 'import', '-store', 'A', f('img1')))
pa = serve('A', 19101)
for lo0, hi in runs(f('img1'), f('img2')):
    with open(f('img2'), 'rb') as y, open('t/part', 'wb') as z: y.seek(lo0); z.write(y.read(hi - lo0))
    run(Z, 'volume', 'write', '-endpoint', A, '-offset', str(lo0), vol, inp='t/part')
tr = uid(run(Z, 'tree', 'create', '-endpoint', A))
run(Z, 'tree', 'put', '-endpoint', A, f('db1'), tr, 'db'); run(Z, 'tree', 'put', '-endpoint', A, f('db2'), tr, 'db')
pb = serve('B0', 19102)
curl('-X', 'PUT', B + '/b'); curl('-T', f('img1'), B + '/b/img'); curl('-T', f('db1'), B + '/b/db')
bt = uid(run(Z, 'tree', 'create', '-endpoint', B))
run(Z, 'tree', 'put', '-endpoint', B, f('tar1'), bt, 'tar'); run(Z, 'tree', 'put', '-endpoint', B, f('so1'), bt, 'so')
bv = uid(run(Z, 'compose', '-endpoint', B, 's3://b/db', 'volume:new'))
stop(pb)
pairs = {'tar': ('s3://b/tar1', 's3://b/tar2', f'tree:{bt}/tar', f'tree:{bt}/tar', 'tar'), 'so': ('s3://b/so1', 's3://b/so2', f'tree:{bt}/so', f'tree:{bt}/so', 'so'),
         'img': (f'volume:{vol}@1', f'volume:{vol}', 's3://b/img', 's3://b/img2', 'img'), 'db': (f'tree:{tr}@2/db', f'tree:{tr}@3/db', f'volume:{bv}', f'volume:{bv}', 'db')}
for r in range(ROUNDS):
    for name, (a1, a2, base, dst, c) in pairs.items():
        arms = ['whole', 'xdelta3', 'patch']
        for arm in arms[r % 3:] + arms[:r % 3]:
            shutil.rmtree('B', ignore_errors=True); run('cp', '-a', 'B0', 'B'); before = du('B')
            pb = serve('B', 19102); time.sleep(.3)
            shutil.rmtree('t'); os.mkdir('t'); n0, t0, info = lo(), time.time(), {}
            if arm == 'whole': get(A, a2, 't/n'); t1 = time.time(); put(B, 't/n', dst); size = os.path.getsize('t/n')
            elif arm == 'xdelta3':
                get(A, a1, 't/o'); get(A, a2, 't/n'); run(X, '-f', '-e', '-B', str(1 << 30), '-s', 't/o', 't/n', 't/p'); t1 = time.time()
                get(B, base, 't/b'); run(X, '-f', '-d', '-B', str(1 << 30), '-s', 't/b', 't/p', 't/m'); put(B, 't/m', dst); size = os.path.getsize('t/p')
            else:
                info = json.loads(run(Z, 'patch', 'create', '-endpoint', A, '-base', a1, '-out', 't/p', a2)); t1 = time.time()
                rep = json.loads(run(Z, 'patch', 'apply', '-endpoint', B, '-base', base, 't/p', dst)); size = os.path.getsize('t/p')
                info = {k: info.get(k) for k in ('windows', 'literal_bytes', 'matched_bytes', 'read_bytes', 'hashed_bytes')} | {'reused': rep['reused_bytes'], 'copied': rep.get('copied_bytes')}
            t2, wire, tmp = time.time(), lo() - n0, du('t')
            get(B, dst, 'got'); ok = sha('got') == sha(f(c + '2')); os.remove('got')
            if arm == 'patch' and r == 0:
                run(X, '-f', '-d', '-B', str(1 << 30), '-s', f(c + '1'), 't/p', 'got'); info['xdelta3_reads'] = sha('got') == sha(f(c + '2'))
                run(Z, 'patch', 'create', '-endpoint', A, '-base', a1, '-plain', '-out', 't/q', a2)
                info['open_vcdiff_reads'] = subprocess.run([OV, f(c + '1'), 't/q', 'got']).returncode == 0 and sha('got') == sha(f(c + '2')); info['plain_bytes'] = os.path.getsize('t/q'); os.remove('got')
            stop(pb)
            print(json.dumps(dict(pair=name, arm=arm, round=r, exact=ok, travels=size, make_s=round(t1 - t0, 3), apply_s=round(t2 - t1, 3), wire=wire, client_tmp=tmp, store_added=du('B') - before, **info)), flush=True)
# the incremental archive of the first pair, which needs the same snapshot at the other end
curl('-X', 'PUT', A + '/s'); ids = []
for n in ('tar1', 'tar2'):
    curl('-T', f(n), A + '/s/tar')
    ids.append(json.loads(run(Z, 'snapshot', 'create', '-endpoint', A, '-json', 's3://s')))
ids = [i.get('snapshot_id') or i.get('snapshot_uuid') or i.get('id') or i.get('snapshot') for i in ids]
stop(pa)
run(Z, 'archive', 'create', '-store', 'A', '-snapshot', ids[0], '-out', 't/a1'); run(Z, 'archive', 'create', '-store', 'A', '-snapshot', ids[1], '-base', 't/a1', '-out', 't/a2')
print(json.dumps(dict(pair='tar', arm='incremental archive', travels=os.path.getsize('t/a2'), full=os.path.getsize('t/a1'))))
