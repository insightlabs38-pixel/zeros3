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
_B = int(os.environ.get('D3BASE', '19430'))
BPORT, PPORT, CPORT = _B, _B + 1, _B + 2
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
    setup()
    make_garb()
    make_bks()
    maxk = int(os.environ.get('MAXK', '10'))
    for spec in sys.argv[2:]:
        nm, kind = spec.rsplit('-', 1)
        base, cmd, resume, post, pre, tk = LANES[nm]
        sysset, path = (BARRIER, '') if kind == 'barrier' else (NET, 'socket:')
        lane(spec, base, cmd, sysset, path, resume=resume, post=post, pre=pre, takeover=tk, maxk=maxk)


# ---- injected endpoint faults and lost acknowledgements ----------------------------------------------------------
def frow(name, **kw):
    r = {'case': name, **kw}
    with open(os.path.join(W, 'faults.matrix.jsonl'), 'a') as f:
        f.write(json.dumps(r) + '\n')
    print(json.dumps(r)[:700], flush=True)
    return r


def ids_registered():
    r = z('remote', 'backup', 'list', '-store', STORE, '-json')
    try:
        j = json.loads(r.stdout)
        return [b['id'] for b in j.get('backups') or j.get('roots') or []], j.get('registry_generation')
    except (ValueError, KeyError, TypeError):
        return None, r.stdout[-200:] + r.stderr[-200:]


def lostack_bkcreate():
    fresh('off')
    clean_bk()
    setnet('lostack-registry', [{'method': 'PUT', 'match': 'meta/registry.json', 'nth': 1, 'action': 'drop-after'}])
    a = z('remote', 'backup', 'create', '-store', STORE, '-dest', os.path.join(W, 'bk'))
    setnet('idle')
    ids1, gen1 = ids_registered()
    b = z('remote', 'backup', 'create', '-store', STORE, '-dest', os.path.join(W, 'bk2'))
    ids2, gen2 = ids_registered()
    res = {'first_rc': a.returncode, 'first_out': (a.stdout + a.stderr)[-260:], 'after_first': [ids1, gen1],
           'second_rc': b.returncode, 'after_second': [ids2, gen2]}
    res['destroy'] = destroy()
    res['orphans'] = orphans()
    res['restore_bk2'] = restore_check(os.path.join(W, 'bk2'), 'la2')
    res['restore_bk'] = restore_check(os.path.join(W, 'bk'), 'la1') if os.path.exists(os.path.join(W, 'bk', 'BACKUP.json')) else 'no artifact'
    res['unsafe'] = (res['restore_bk2']['rc'] != 0 or bad_oracle(res['restore_bk2'].get('oracle', {}))) or \
        (isinstance(res['restore_bk'], dict) and res['restore_bk']['rc'] == 0 and bad_oracle(res['restore_bk'].get('oracle', {})))
    return frow('lostack-bkcreate', **res)


def lostack_release():
    fresh('bks')
    ida, idb = json.load(open(os.path.join(W, 'bks.ids')))
    setnet('lostack-registry', [{'method': 'PUT', 'match': 'meta/registry.json', 'nth': 1, 'action': 'drop-after'}])
    a = z('remote', 'backup', 'release', '-store', STORE, '-id', ida, '-apply')
    setnet('idle')
    ids1, gen1 = ids_registered()
    b = z('remote', 'backup', 'release', '-store', STORE, '-id', ida, '-apply')
    ids2, gen2 = ids_registered()
    res = {'first_rc': a.returncode, 'first_out': (a.stdout + a.stderr)[-260:], 'after_first': [ids1, gen1],
           'second_rc': b.returncode, 'second_out': (b.stdout + b.stderr)[-200:], 'after_second': [ids2, gen2]}
    res['destroy'] = destroy()
    res['restore_B'] = restore_check(os.path.join(W, 'bkB'), 'lrB')
    res['restore_A'] = restore_check(os.path.join(W, 'bkA'), 'lrA')
    res['unsafe'] = res['restore_B']['rc'] != 0 or bad_oracle(res['restore_B'].get('oracle', {})) or \
        (res['restore_A']['rc'] == 0 and bad_oracle(res['restore_A'].get('oracle', {})))
    return frow('lostack-release', **res)


def lostack_takeover():
    fresh('garb', takeover=False)
    setnet('lostack-registry', [{'method': 'PUT', 'match': 'meta/registry.json', 'nth': 1, 'action': 'drop-after'}])
    a = z('remote', 'manage', '-store', STORE, '-takeover', '-previous-owner-stopped', '-apply')
    setnet('idle')
    s1 = status()
    c1 = collect('0s')
    b = z('remote', 'manage', '-store', STORE, '-takeover', '-previous-owner-stopped', '-apply')
    s2 = status()
    c2 = collect('0s')
    o = oracle(STORE, [LED], pruned=True)
    res = {'first_rc': a.returncode, 'first_out': (a.stdout + a.stderr)[-260:], 'status1': s1, 'collect1': {'rc': c1['rc'], 'out': c1.get('out', '')[-160:]},
           'second_rc': b.returncode, 'status2': s2, 'collect2': {'rc': c2['rc']}, 'orphans': orphans(), 'oracle': o, 'unsafe': bad_oracle(o)}
    return frow('lostack-takeover', **res)


def lostack_payload(op):
    """Lost acknowledgement of a payload PUT during offload, or of a DELETE during collect."""
    if op == 'offload':
        fresh('cold')
        rules = [{'method': 'PUT', 'match': '/packs/', 'nth': 3, 'action': 'drop-after'}]
        cmd = ['remote', 'offload', '-store', STORE, '-apply', '-json']
    else:
        fresh('garb')
        rules = [{'method': 'DELETE', 'match': '/packs/', 'nth': 2, 'action': 'drop-after'}]
        cmd = ['remote', 'collect', '-store', STORE, '-grace', '0s', '-apply', '-json']
    setnet(f'lostack-{op}', rules)
    a = z(*cmd)
    setnet('idle')
    b = z(*cmd)
    o = oracle(STORE, [LED], pruned=(op == 'collect'))
    res = {'first_rc': a.returncode, 'first_out': (a.stdout + a.stderr)[-200:], 'second_rc': b.returncode, 'orphans': orphans(), 'oracle': o,
           'unsafe': bad_oracle(o)}
    return frow(f'lostack-{op}', **res)


READ_FAULTS = {
    's503': [{'method': 'GET', 'every': 3, 'action': 'status:503'}],
    's500': [{'method': 'GET', 'every': 4, 'action': 'status:500'}],
    'truncate': [{'method': 'GET', 'every': 4, 'action': 'truncate:1000'}],
    'badrange': [{'method': 'GET', 'every': 5, 'action': 'bad-range'}],
    'ignorerange': [{'method': 'GET', 'every': 5, 'action': 'ignore-range'}],
    'corrupt': [{'method': 'GET', 'every': 6, 'action': 'corrupt:100'}],
    'drop': [{'method': 'GET', 'every': 4, 'action': 'drop'}],
    'missing': [{'method': 'GET', 'match': '/packs/', 'every': 7, 'action': 'status:404'}],
}


def read_faults():
    """Each injected read fault against restore -mode local (reads every body), recall and verify -deep: success must
    be exact, failure must be explicit."""
    make_bks()
    for nm, rules in READ_FAULTS.items():
        fresh('off')
        setnet(f'read-{nm}', rules)
        dest = os.path.join(W, f'rs-f-{nm}')
        shutil.rmtree(dest, ignore_errors=True)
        r = z('remote', 'backup', 'restore', '-artifact', os.path.join(W, 'bkB'), '-dest', dest, '-mode', 'local')
        v = z('verify', '-store', STORE, '-deep', '-json')
        try:
            vj = json.loads(v.stdout)
            vv = {k: vj.get(k) for k in ('missing', 'corrupt', 'invalid')}
        except ValueError:
            vv = {'out': (v.stdout + v.stderr)[-200:]}
        rc = z('remote', 'recall', '-store', STORE, '-apply', '-json')
        setnet('idle')
        res = {'restore_rc': r.returncode, 'restore_out': (r.stdout + r.stderr)[-200:], 'verify_rc': v.returncode, 'verify': vv,
               'recall_rc': rc.returncode, 'recall_out': (rc.stdout + rc.stderr)[-200:]}
        unsafe = []
        if r.returncode == 0:
            o = oracle(dest, [LED])
            res['restore_oracle'] = o
            if bad_oracle(o):
                unsafe.append('restore succeeded with wrong content')
        o2 = oracle(STORE, [LED])
        res['store_oracle'] = o2
        if bad_oracle(o2):
            unsafe.append('store after recall under faults')
        res['unsafe'] = unsafe
        frow(f'read-{nm}', **res)


def creds_and_identity():
    # no credentials: recall and verify -deep must fail explicitly; serving an offloaded object must not return bytes
    fresh('off')
    env = {k: v for k, v in ENV.items() if not k.startswith('ZEROS3_REMOTE_')}
    a = z('remote', 'recall', '-store', STORE, '-apply', '-json', env=env)
    v = z('verify', '-store', STORE, '-deep', '-json', env=env)
    c = z('remote', 'collect', '-store', STORE, '-grace', '0s', '-apply', '-json', env=env)
    frow('no-credentials', recall_rc=a.returncode, recall_out=(a.stdout + a.stderr)[-200:], verify_rc=v.returncode,
         verify_out=(v.stdout + v.stderr)[-200:], collect_rc=c.returncode, collect_out=(c.stdout + c.stderr)[-200:], orphans=orphans())
    # registry missing / garbage / root manifest corrupted: collect must delete nothing at all
    for case in ('registry-missing', 'registry-garbage', 'root-corrupt', 'wrong-repository'):
        fresh('bks')
        keys, _ = backend_listing()
        reg = [k for k in keys if k.endswith('meta/registry.json')][0]
        roots = [k for k in keys if '/meta/roots/' in k]
        if case == 'registry-missing':
            bcall('raw', '-m', 'DELETE', '-p', f'/f24remote/{reg}')
        elif case == 'registry-garbage':
            g = os.path.join(W, 'garbage.json')
            open(g, 'w').write('{"format":1,"repository_id":"00","generation":99}')
            bcall('raw', '-m', 'PUT', '-p', f'/f24remote/{reg}', '-body', g)
        elif case == 'root-corrupt':
            g = os.path.join(W, 'root.tmp')
            bcall('raw', '-m', 'GET', '-p', f'/f24remote/{roots[0]}', '-o', g)
            b = bytearray(open(g, 'rb').read())
            b[len(b) // 2] ^= 0x01
            open(g, 'wb').write(bytes(b))
            bcall('raw', '-m', 'PUT', '-p', f'/f24remote/{roots[0]}', '-body', g)
        elif case == 'wrong-repository':
            # the registry of another repository (the cold snapshot's, before any backup) replaces this one
            g = os.path.join(W, 'reg-other.json')
            bcall('raw', '-m', 'GET', '-p', f'/f24remote/{reg}', '-o', g)
            j = json.load(open(g))
            j['repository_id'] = 'f24' + os.urandom(13).hex()
            json.dump(j, open(g, 'w'))
            bcall('raw', '-m', 'PUT', '-p', f'/f24remote/{reg}', '-body', g)
        before = orphans()
        d = destroy()
        after = orphans()
        rB = restore_check(os.path.join(W, 'bkB'), f'id-{case}', mode='reader')
        frow(case, destroy=d, before=before, after=after, deleted_payload=before['payload_keys'] - after['payload_keys'],
             restore_reader=rB, unsafe=(before['payload_keys'] - after['payload_keys']) > 0)


def multipart_orphans():
    """A pack above the 16 MiB part size is uploaded in parts; cut the offload at socket writes inside the upload and
    count incomplete multipart uploads the endpoint keeps; then rerun and collect."""
    base = os.path.join(W, 'store.mp')
    if not os.path.exists(base):
        fresh('cold')
        stop_all()
        start_remote()
        s = L.Serve(ZBIN, STORE, W)
        big = os.path.join(W, 'big.bin')
        open(big, 'wb').write(random.Random(5).randbytes(40 << 20))
        L.c24(W, 'raw', '-m', 'PUT', '-p', '/f24/zz-big', '-body', big, timeout=300)
        s.term()
        z('tier', 'move', '-store', STORE, '-from', 'hot', '-to', 'cold', '-all', '-apply', '-json')
        snapshot('mp')
    for k in (40, 120, 200, 300, 400):
        fresh('mp')
        lg = os.path.join(W, f'mp.k{k}.cut')
        r = z('remote', 'offload', '-store', STORE, '-apply', '-json', cut=['-sys', NET, '-path', 'socket:', '-log', lg, '-at', str(k), '-mode', 'kill'])
        n, acted, fin = L.cutlog_reached(lg)
        o1 = orphans()
        r2 = z('remote', 'offload', '-store', STORE, '-apply', '-json')
        o2 = orphans()
        c = collect('0s')
        o3 = orphans()
        o = oracle(STORE, [LED])
        frow(f'mpu-k{k}', reached=acted, rc=r.returncode, after_cut=o1, rerun_rc=r2.returncode, after_rerun=o2,
             collect_rc=c['rc'], collect_aborted=(c.get('out') or ''), after_collect=o3, oracle=o, unsafe=bad_oracle(o))


def big_exact(store):
    """The 40 MiB object written outside the ledger (zz-big) read back through a fresh serve and compared byte for byte."""
    s = L.Serve(ZBIN, store, W, log=os.path.join(W, 'serve.log'))
    out = os.path.join(W, 'big.get')
    if os.path.exists(out):
        os.remove(out)
    r = L.c24(W, 'raw', '-m', 'GET', '-p', '/f24/zz-big', '-o', out, timeout=300)
    s.term()
    ok = os.path.exists(out) and L.sha_file(out) == L.sha_file(os.path.join(W, 'big.bin'))
    return {'exact': ok, 'raw': r.stdout.strip()[:80]}


def multipart_orphans2():
    """Corrected multipart case (v1 cut only the early small packs and its oracle counted the harness's own zz-big
    PUT as invented): cuts spread over every socket write of an uncut offload, the incomplete multipart uploads the
    endpoint keeps are counted after each cut, and zz-big is compared byte for byte after rerun and collect."""
    fresh('mp')
    n, rc0 = count_matches(['remote', 'offload', '-store', STORE, '-apply', '-json'], NET, 'socket:')
    print(f'== mpu2: {n} socket writes in an uncut offload (rc {rc0})', flush=True)
    for frac in (0.1, 0.3, 0.5, 0.6, 0.7, 0.8, 0.9, 0.97):
        k = max(1, int(n * frac))
        fresh('mp')
        lg = os.path.join(W, f'mp2.k{k}.cut')
        r = z('remote', 'offload', '-store', STORE, '-apply', '-json', cut=['-sys', NET, '-path', 'socket:', '-log', lg, '-at', str(k), '-mode', 'kill'])
        _, acted, fin = L.cutlog_reached(lg)
        o1 = orphans()
        r2 = z('remote', 'offload', '-store', STORE, '-apply', '-json')
        o2 = orphans()
        c = collect('0s')
        o3 = orphans()
        o = oracle(STORE, [LED])
        viol = {k2: v for k2, v in (o.get('violations') or {}).items() if k2 != 'invented_key' or v != 1}
        b = big_exact(STORE)
        frow(f'mpu2-k{k}', of=n, reached=acted, rc=r.returncode, after_cut=o1, rerun_rc=r2.returncode, after_rerun=o2,
             collect_rc=c['rc'], collect=c, after_collect=o3, oracle=o, big=b,
             note='invented_key zz-big is the harness PUT outside the ledger; checked byte for byte instead',
             unsafe=bool(viol) or o.get('open') != 'ok' or bool(o.get('verify_bad')) or not b['exact'])


if __name__ == '__main__' and sys.argv[1] == 'faults':
    setup()
    make_garb()
    make_bks()
    for f in sys.argv[2:]:
        {'lostack-bkcreate': lostack_bkcreate, 'lostack-release': lostack_release, 'lostack-takeover': lostack_takeover,
         'lostack-offload': lambda: lostack_payload('offload'), 'lostack-collect': lambda: lostack_payload('collect'),
         'read': read_faults, 'identity': creds_and_identity, 'mpu': multipart_orphans, 'mpu2': multipart_orphans2}[f]()
    stop_all()
