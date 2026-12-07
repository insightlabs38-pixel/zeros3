#!/usr/bin/env python3
"""Domain 3: remote managed repositories and restore, through real processes.

Topology (loopback only, all disposable): a second `zeros3 serve` is the
S3-compatible endpoint (BPORT); f24net (F23's netproxy plus injected
drop-after/corrupt actions) sits in front (PPORT data, CPORT control); the
store under test is driven by `zeros3 remote ...` CLI commands (cut by f24cut
at the k-th local publication syscall or the k-th socket write) and read back
through `zeros3 serve` (LPORT) by the f24c ledger oracle, then `verify -deep`.
Remote credentials are generated per scratch dir and authenticate nothing else.

Usage: d3_remote.py setup | lane NAME ...   (W, ZBIN from env)"""
import os, sys, json, shutil, subprocess, time, random, glob, urllib.request
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
os.environ.setdefault('PORT', '19433')
import lanes as L

ZBIN = os.environ.get('ZBIN', '/home/user/bin/zeros3-df49')
W = os.environ.get('W', '/home/user/w/d3')
BIN = '/home/user/bin'
BPORT, PPORT, CPORT = 19430, 19431, 19432
REG = 'us-east-1'
BARRIER = 'fsync,fdatasync,renameat,renameat2,unlinkat,linkat,ftruncate,mkdirat'


def rkeys():
    p = os.path.join(W, '.rkeys')
    if not os.path.exists(p):
        os.makedirs(W, exist_ok=True)
        with open(p, 'w') as f:
            f.write(f'RAK=AKF24R{os.urandom(6).hex()}\nRSK={os.urandom(20).hex()}\n')
        os.chmod(p, 0o600)
    return dict(l.strip().split('=', 1) for l in open(p) if '=' in l)


RK = rkeys()
ENV = dict(os.environ, ZEROS3_REMOTE_ACCESS_KEY_ID=RK['RAK'], ZEROS3_REMOTE_SECRET_ACCESS_KEY=RK['RSK'])


def portup(p):
    import socket
    s = socket.socket()
    s.settimeout(0.2)
    try:
        return s.connect_ex(('127.0.0.1', p)) == 0
    finally:
        s.close()


class Proc:
    def __init__(self, args, log, port, env=None):
        for _ in range(200):
            if not portup(port):
                break
            time.sleep(0.05)
        else:
            raise RuntimeError(f'port {port} busy (stray process)')
        self.p = subprocess.Popen(args, stdout=open(log, 'ab'), stderr=subprocess.STDOUT, env=env or ENV)
        for _ in range(400):
            if portup(port):
                break
            if self.p.poll() is not None:
                raise RuntimeError(f'{args[0]} exited')
            time.sleep(0.03)
        self.port = port

    def stop(self):
        if self.p.poll() is None:
            self.p.terminate()
            try:
                self.p.wait(30)
            except subprocess.TimeoutExpired:
                self.p.kill()
                self.p.wait()
        for _ in range(200):
            if not portup(self.port):
                break
            time.sleep(0.05)


def backend(dirp):
    p = Proc([ZBIN, 'serve', '-store', dirp, '-addr', f'127.0.0.1:{BPORT}', '-access-key', RK['RAK'], '-secret-key', RK['RSK'],
              '-region', REG], os.path.join(W, 'backend.log'), BPORT)
    return p


def proxy():
    return Proc([BIN + '/f24net', '-listen', f'127.0.0.1:{PPORT}', '-control', f'127.0.0.1:{CPORT}', '-upstream',
                 f'http://127.0.0.1:{BPORT}', '-log', os.path.join(W, 'proxy.jsonl')], os.path.join(W, 'proxy.log'), CPORT)


def setnet(label, rules=()):
    body = json.dumps({'label': label, 'rtt_ms': 0, 'up_mbit': 0, 'down_mbit': 0, 'jitter_ms': 0, 'rules': list(rules)}).encode()
    urllib.request.urlopen(urllib.request.Request(f'http://127.0.0.1:{CPORT}/set', data=body, method='POST'), timeout=10).read()


def bcall(*args, timeout=60):
    """f24c against the backend endpoint with the remote keys (inspection only)."""
    return subprocess.run([L.F24C, '-endpoint', f'http://127.0.0.1:{BPORT}', '-ak', RK['RAK'], '-sk', RK['RSK'], *args],
                          capture_output=True, text=True, timeout=timeout)


def z(*args, timeout=900, cut=None, env=None):
    a = [ZBIN, *args]
    if cut:
        a = [L.F24CUT, *cut, '--', *a]
    cwd = os.path.join(W, 'cwd')
    os.makedirs(cwd, exist_ok=True)
    return subprocess.run(a, capture_output=True, text=True, timeout=timeout, env=env or ENV, cwd=cwd)


def backend_listing():
    """Keys and in-progress multipart uploads the endpoint holds (inspection through its own S3 API)."""
    out = os.path.join(W, 'blist.xml')
    keys, token = [], None
    while True:
        q = 'list-type=2&max-keys=1000' + (f'&continuation-token={token}' if token else '')
        if os.path.exists(out):
            os.remove(out)
        bcall('raw', '-m', 'GET', '-p', '/f24remote', '-q', q, '-o', out)
        x = open(out, errors='replace').read() if os.path.exists(out) else ''
        import re
        keys += re.findall(r'<Key>([^<]*)</Key>', x)
        m = re.search(r'<NextContinuationToken>([^<]*)</NextContinuationToken>', x)
        if not m:
            break
        token = m.group(1)
    if os.path.exists(out):
        os.remove(out)
    bcall('raw', '-m', 'GET', '-p', '/f24remote', '-q', 'uploads', '-o', out)
    x = open(out, errors='replace').read() if os.path.exists(out) else ''
    import re
    ups = re.findall(r'<UploadId>([^<]*)</UploadId>', x)
    return keys, ups


SETUP_DONE = os.path.join(W, 'setup.done')


def setup():
    """A store with ledgered content, all packs cold, a managed repository, offloaded; snapshots
    store.cold (configured, not offloaded) and store.off (offloaded) with their endpoints."""
    if os.path.exists(SETUP_DONE):
        return
    for d in ('store', 'backend'):
        shutil.rmtree(os.path.join(W, d), ignore_errors=True)
    os.makedirs(os.path.join(W, 'backend'))
    b = backend(os.path.join(W, 'backend'))
    bcall('raw', '-m', 'PUT', '-p', '/f24remote')
    st = os.path.join(W, 'store')
    led = os.path.join(W, 'base.ledger')
    if os.path.exists(led):
        os.remove(led)
    s = L.Serve(ZBIN, st, W)
    L.c24(W, 'raw', '-m', 'PUT', '-p', '/f24', check=False)
    r = L.c24(W, 'work', '-b', 'f24', '-ledger', led, '-seed', '2430', '-ops', '40', '-keys', '24', '-workers', '4',
              '-mix', 'small:30,medium:14,large:10,mpu:3,copy:6,delete:8,edit:12,text:8', timeout=900)
    s.term()
    print('work', r.stdout.strip().splitlines()[-1:] if r.stdout else r.stderr[-300:])
    print(z('tier', 'move', '-store', st, '-from', 'hot', '-to', 'cold', '-all', '-apply', '-json').stdout[-300:])
    p = proxy()
    setnet('idle')
    print(z('remote', 'init', '-store', st, '-endpoint', f'http://127.0.0.1:{PPORT}', '-bucket', 'f24remote', '-prefix', 'f24',
            '-region', REG).stdout[-300:])
    r = z('remote', 'manage', '-store', st, '-init', '-apply')
    print('manage', r.returncode, (r.stdout + r.stderr)[-300:])
    p.stop()
    b.stop()
    for d in ('store', 'backend'):
        shutil.rmtree(os.path.join(W, d + '.cold'), ignore_errors=True)
        shutil.copytree(os.path.join(W, d), os.path.join(W, d + '.cold'), symlinks=True)
    b = backend(os.path.join(W, 'backend'))
    p = proxy()
    setnet('idle')
    r = z('remote', 'offload', '-store', st, '-apply', '-json')
    print('offload', r.returncode, r.stdout[-400:], r.stderr[-300:])
    p.stop()
    b.stop()
    for d in ('store', 'backend'):
        shutil.rmtree(os.path.join(W, d + '.off'), ignore_errors=True)
        shutil.copytree(os.path.join(W, d), os.path.join(W, d + '.off'), symlinks=True)
    open(SETUP_DONE, 'w').write('ok\n')


if __name__ == '__main__':
    os.makedirs(W, exist_ok=True)
    if sys.argv[1] == 'setup':
        setup()


# ---- lanes --------------------------------------------------------------------------------------------------
os.environ.update(ZEROS3_REMOTE_ACCESS_KEY_ID=RK['RAK'], ZEROS3_REMOTE_SECRET_ACCESS_KEY=RK['RSK'])
NET = 'write,writev'
STORE = os.path.join(W, 'store')
PROCS = []


def stop_all():
    while PROCS:
        PROCS.pop().stop()


def start_remote(bdir=None):
    PROCS.append(backend(bdir or os.path.join(W, 'backend')))
    PROCS.append(proxy())
    setnet('idle')


def fresh(kind, takeover=True):
    """store.<kind> and backend.<kind> copied into place, endpoint up; the copy is a new directory, so the
    owner takes over (the repository fence names the original directory's inode)."""
    stop_all()
    for d in ('store', 'backend'):
        shutil.rmtree(os.path.join(W, d), ignore_errors=True)
        shutil.copytree(os.path.join(W, f'{d}.{kind}'), os.path.join(W, d), symlinks=True)
    start_remote()
    if takeover:
        r = z('remote', 'manage', '-store', STORE, '-takeover', '-previous-owner-stopped', '-apply')
        if r.returncode != 0:
            return 'takeover rc=%d %s' % (r.returncode, (r.stdout + r.stderr)[-200:])
    return None


def snapshot(kind):
    """Copy the current store and (stopped) backend as store.<kind>/backend.<kind>."""
    stop_all()
    for d in ('store', 'backend'):
        shutil.rmtree(os.path.join(W, f'{d}.{kind}'), ignore_errors=True)
        shutil.copytree(os.path.join(W, d), os.path.join(W, f'{d}.{kind}'), symlinks=True)
    start_remote()


def status():
    r = z('remote', 'status', '-store', STORE, '-json')
    try:
        j = json.loads(r.stdout)
        return {'rc': r.returncode, 'remote_objects': j.get('remote_objects'), 'remote_packs': j.get('remote_packs'),
                'local_cold_packs': j.get('local_cold_packs'), 'gen': (j.get('managed') or {}).get('registry_generation'),
                'epoch': (j.get('managed') or {}).get('owner_epoch')}
    except ValueError:
        return {'rc': r.returncode, 'err': (r.stdout + r.stderr)[-200:]}


def oracle(store, ledgers, pruned=False):
    """Ledger oracle through a fresh serve plus verify -deep (reads remote bodies through the proxy)."""
    r = L.check_store(ZBIN, store, W, ledgers, pruned=pruned)
    return {k: r.get(k) for k in ('open', 'open_msg', 'check', 'violations', 'verify_bad', 'verify') if k in r}


def bad_oracle(o):
    return o.get('open') != 'ok' or bool(o.get('violations')) or bool(o.get('verify_bad'))


def collect(grace='0s'):
    r = z('remote', 'collect', '-store', STORE, '-grace', grace, '-apply', '-json')
    try:
        j = json.loads(r.stdout)
        return {'rc': r.returncode, **{k: j.get(k) for k in ('deleted', 'deleted_objects', 'deleted_bytes', 'kept', 'refused', 'error') if k in j}}
    except ValueError:
        return {'rc': r.returncode, 'out': (r.stdout + r.stderr)[-240:]}


def count_matches(cmd, sysset, path=''):
    lg = os.path.join(W, 'count.cut')
    cut = ['-sys', sysset, '-log', lg] + (['-path', path] if path else [])
    r = z(*cmd, cut=cut)
    n, _, fin = L.cutlog_reached(lg)
    return n, r.returncode


def lane(name, base, cmd, sysset, path='', ks=None, resume=None, post=None, maxk=10, seed=24, pre=None, takeover=True):
    """Cut `cmd` at the k-th matching syscall, resume, then run `post` checks. One JSON row per cut."""
    out = open(os.path.join(W, f'{name}.matrix.jsonl'), 'a')
    err = fresh(base, takeover)
    if pre:
        pre()
    n, rc0 = count_matches(cmd(), sysset, path)
    print(f'== {name}: {n} matching syscalls in an uncut run (rc {rc0}) {err or ""}', flush=True)
    if ks is None:
        rnd = random.Random(seed)
        ks = sorted(set([1, 2, n] + rnd.sample(range(1, n + 1), min(maxk, n)))) if n else []
    for k in ks:
        row = {'lane': name, 'base': base, 'k': k, 'of': n, 'cmd': ' '.join(cmd()[:3])}
        e = fresh(base, takeover)
        if e:
            row['fresh'] = e
        if pre:
            pre()
        lg = os.path.join(W, f'{name}.k{k}.cut')
        cut = ['-sys', sysset, '-log', lg, '-at', str(k), '-mode', 'kill'] + (['-path', path] if path else [])
        r = z(*cmd(), cut=cut)
        nn, acted, fin = L.cutlog_reached(lg)
        row.update(reached=L.short(acted, STORE), final=fin, rc=r.returncode, out=(r.stdout + r.stderr)[-200:])
        rr = z(*(resume or cmd)())
        row['resume'] = {'rc': rr.returncode, 'out': (rr.stdout + rr.stderr)[-240:]}
        if post:
            row.update(post(row))
        row['bad'] = bool(row.get('unsafe'))
        out.write(json.dumps(row) + '\n')
        out.flush()
        print(f"  {name} k={k} reached={row['reached']} rc={row['rc']} resume={row['resume']['rc']} unsafe={row.get('unsafe')} "
              f"{json.dumps({x: row.get(x) for x in ('status', 'collect', 'orphans', 'uploads')})[:300]}", flush=True)
    stop_all()

LED = os.path.join(W, 'base.ledger')


def orphans():
    """Payload objects in the bucket that the store does not reference (packs/ and bundles/ keys minus remote_objects)."""
    keys, ups = backend_listing()
    payload = [k for k in keys if '/packs/' in k or '/bundles/' in k]
    st = status()
    return {'payload_keys': len(payload), 'referenced': st.get('remote_objects'), 'uploads': len(ups),
            'orphans': (len(payload) - st['remote_objects']) if isinstance(st.get('remote_objects'), int) else None}


def destroy():
    """Make every non-current version and dead body garbage on the owner, then collect with no grace."""
    a = z('versions', 'prune', '-store', STORE, '-bucket', 'f24', '-keep-last', '0', '-apply')
    b = z('gc', '-store', STORE, '-apply')
    c = collect('0s')
    return {'prune_rc': a.returncode, 'gc_rc': b.returncode, 'collect': c}


def post_offload(row):
    o = oracle(STORE, [LED])
    res = {'status': status(), 'before_collect': orphans(), 'oracle': o}
    res['collect'] = collect('0s')
    o2 = oracle(STORE, [LED])
    res['after_collect'] = orphans()
    res['oracle_after_collect'] = o2
    res['unsafe'] = [x for x, v in (('oracle', o), ('oracle_after_collect', o2)) if bad_oracle(v)]
    return res


def post_collect(row):
    o = oracle(STORE, [LED], pruned=True)
    res = {'status': status(), 'orphans': orphans(), 'oracle': o}
    res['unsafe'] = ['oracle'] if bad_oracle(o) else []
    return res


def restore_check(art, tag, mode='local'):
    dest = os.path.join(W, f'rs-{tag}')
    shutil.rmtree(dest, ignore_errors=True)
    r = z('remote', 'backup', 'restore', '-artifact', art, '-dest', dest, '-mode', mode)
    res = {'rc': r.returncode, 'out': (r.stdout + r.stderr)[-200:]}
    if r.returncode == 0:
        res['oracle'] = oracle(dest, [LED])
    return res


def post_backup_create(row):
    res = {'list': z('remote', 'backup', 'list', '-store', STORE, '-json').stdout[-200:]}
    for a in ('bk', 'bk2'):
        p = os.path.join(W, a)
        res[f'verify_{a}'] = z('remote', 'backup', 'verify', '-artifact', p).returncode if os.path.exists(p) else None
    res['destroy'] = destroy()
    res['orphans'] = orphans()
    res['restore_bk2'] = restore_check(os.path.join(W, 'bk2'), 'bk2')
    res['restore_bk'] = restore_check(os.path.join(W, 'bk'), 'bk') if os.path.exists(os.path.join(W, 'bk')) else None
    unsafe = []
    rb = res['restore_bk2']
    if rb['rc'] != 0 or bad_oracle(rb.get('oracle', {})):
        unsafe.append('protected backup bk2 did not restore exactly')
    rk = res['restore_bk']
    if rk and rk['rc'] == 0 and bad_oracle(rk.get('oracle', {})):
        unsafe.append('interrupted backup bk restored with wrong content')
    res['unsafe'] = unsafe
    return res


def clean_bk():
    for a in ('bk', 'bk2'):
        shutil.rmtree(os.path.join(W, a), ignore_errors=True)


def make_garb():
    """store.garb: offloaded, then every historical version pruned and gc'd, so the bucket holds dead bodies."""
    if os.path.exists(os.path.join(W, 'store.garb')):
        return
    fresh('off')
    a = z('versions', 'prune', '-store', STORE, '-bucket', 'f24', '-keep-last', '0', '-apply')
    b = z('gc', '-store', STORE, '-apply')
    print('garb: prune', a.returncode, 'gc', b.returncode, orphans(), flush=True)
    snapshot('garb')
    stop_all()


def make_bks():
    """store.bks: offloaded with two protected backups (artifacts bkA, bkB outside the store)."""
    if os.path.exists(os.path.join(W, 'store.bks')):
        return
    fresh('off')
    ids = []
    for a in ('bkA', 'bkB'):
        shutil.rmtree(os.path.join(W, a), ignore_errors=True)
        r = z('remote', 'backup', 'create', '-store', STORE, '-dest', os.path.join(W, a))
        ids.append(json.load(open(os.path.join(W, a, 'BACKUP.json')))['backup_id'])
        print('bks', a, r.returncode, ids[-1], flush=True)
    json.dump(ids, open(os.path.join(W, 'bks.ids'), 'w'))
    snapshot('bks')
    stop_all()


def post_release(row):
    ida, idb = json.load(open(os.path.join(W, 'bks.ids')))
    res = {'list': z('remote', 'backup', 'list', '-store', STORE, '-json').stdout[-160:], 'destroy': destroy(), 'orphans': orphans()}
    res['restore_B'] = restore_check(os.path.join(W, 'bkB'), 'B')
    res['restore_A'] = restore_check(os.path.join(W, 'bkA'), 'A')
    unsafe = []
    if res['restore_B']['rc'] != 0 or bad_oracle(res['restore_B'].get('oracle', {})):
        unsafe.append('protected backup B did not restore exactly')
    if res['restore_A']['rc'] == 0 and bad_oracle(res['restore_A'].get('oracle', {})):
        unsafe.append('released backup A restored with wrong content')
    res['unsafe'] = unsafe
    return res


def post_takeover(row):
    res = {'status': status(), 'collect': collect('0s'), 'orphans': orphans()}
    o = oracle(STORE, [LED], pruned=True)
    res['oracle'] = o
    res['unsafe'] = ['oracle'] if bad_oracle(o) else []
    return res


LANES = {
    'offload': ('cold', lambda: ['remote', 'offload', '-store', STORE, '-apply', '-json'], None, post_offload, None, True),
    'recall': ('off', lambda: ['remote', 'recall', '-store', STORE, '-apply', '-json'], None, post_offload, None, True),
    'collect': ('garb', lambda: ['remote', 'collect', '-store', STORE, '-grace', '0s', '-apply', '-json'], None, post_collect, None, True),
    'bkcreate': ('off', lambda: ['remote', 'backup', 'create', '-store', STORE, '-dest', os.path.join(W, 'bk')],
                 lambda: ['remote', 'backup', 'create', '-store', STORE, '-dest', os.path.join(W, 'bk2')], post_backup_create, clean_bk, True),
    'bkrelease': ('bks', lambda: ['remote', 'backup', 'release', '-store', STORE, '-id', json.load(open(os.path.join(W, 'bks.ids')))[0], '-apply'],
                  None, post_release, None, True),
    'takeover': ('garb', lambda: ['remote', 'manage', '-store', STORE, '-takeover', '-previous-owner-stopped', '-apply'], None, post_takeover, None, False),
}

if __name__ == '__main__' and sys.argv[1] == 'lane':
    make_garb()
    make_bks()
    maxk = int(os.environ.get('MAXK', '10'))
    for spec in sys.argv[2:]:
        nm, kind = spec.rsplit('-', 1)
        base, cmd, resume, post, pre, tk = LANES[nm]
        sysset, path = (BARRIER, '') if kind == 'barrier' else (NET, 'socket:')
        lane(spec, base, cmd, sysset, path, resume=resume, post=post, pre=pre, takeover=tk, maxk=maxk)
