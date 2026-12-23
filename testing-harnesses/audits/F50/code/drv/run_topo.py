"""F50 driver: one run of one topology arm on loopback. Research harness only.

Starts P owner processes (one store directory each), optional reference-log replicas, runs the lab client's
load, then measures every owner's CPU, device writes and peak RSS, stops them, measures allocated bytes,
optionally settles each store (gc, compact, repack) and measures again, restarts and verifies every
acknowledged object exactly. With a cut, checks the cut online and restores every cut snapshot into a fresh
store through a bundle (independent of the source store) and compares each key with the cut oracle.
Prints one JSON line."""
import argparse, hashlib, json, os, shutil, signal, socket, subprocess, sys, time

ap = argparse.ArgumentParser()
ap.add_argument('--bin', required=True)
ap.add_argument('--lab', default='/home/user/f50tools/f50lab')
ap.add_argument('--spec', required=True)
ap.add_argument('--parts', type=int, default=1)
ap.add_argument('--route', default='bucket')
ap.add_argument('--conc', type=int, default=16)
ap.add_argument('--label', required=True)
ap.add_argument('--work', default='/home/user/scratch/work')
ap.add_argument('--replog', default='', help='"", ref or payload')
ap.add_argument('--followers', type=int, default=2)
ap.add_argument('--cut-at', type=int, default=0)
ap.add_argument('--cut-group', action='store_true')
ap.add_argument('--settle', type=int, default=0)
ap.add_argument('--verify', type=int, default=1)
ap.add_argument('--restore-cut', type=int, default=1)
ap.add_argument('--srvflags', default='')
ap.add_argument('--keep', action='store_true')
ap.add_argument('--map', default='')
a = ap.parse_args()

TCK = os.sysconf('SC_CLK_TCK')
run = os.path.join(a.work, a.label)
shutil.rmtree(run, ignore_errors=True)
os.makedirs(run)
env = dict(os.environ, GOMAXPROCS=os.environ.get('GOMAXPROCS', '4'))
CRED = ['-access-key', 'AKIAZEROS3EXAMPLE01', '-secret-key', 'zeros3exampleSecretKeyForM1TestingOnly01', '-region', 'us-east-1']

def cpu(pid):
    with open('/proc/%d/stat' % pid) as f:
        v = f.read().rsplit(')', 1)[1].split()
    return (int(v[11]) + int(v[12])) * 1000.0 / TCK

def wbytes(pid):
    for l in open('/proc/%d/io' % pid):
        if l.startswith('write_bytes'):
            return int(l.split()[1])
    return 0

def hwm(pid):
    for l in open('/proc/%d/status' % pid):
        if l.startswith('VmHWM'):
            return int(l.split()[1]) * 1024
    return 0

def alloc(d):
    if os.path.isfile(d):
        return os.lstat(d).st_blocks * 512
    tot = 0
    for root, dirs, fs in os.walk(d):
        for f in fs:
            try:
                tot += os.lstat(os.path.join(root, f)).st_blocks * 512
            except FileNotFoundError:
                pass
    return tot

def wait_port(port):
    for _ in range(600):
        try:
            socket.create_connection(('127.0.0.1', port), 0.2).close()
            return
        except OSError:
            time.sleep(0.05)
    raise SystemExit('port %d never opened' % port)

LIVE = []
import atexit
@atexit.register
def _cleanup():
    for p in LIVE:
        if p.poll() is None:
            p.kill()

def port_free(port):
    try:
        socket.create_connection(('127.0.0.1', port), 0.2).close()
    except OSError:
        return
    raise SystemExit('port %d already in use: a stale process is listening' % port)

def start(i, tag):
    port_free(9101 + i)
    store = os.path.join(run, 'p%d' % i)
    p = subprocess.Popen([a.bin, 'serve', '-store', store, '-addr', '127.0.0.1:%d' % (9101 + i)] + CRED + a.srvflags.split(),
                         stdout=subprocess.DEVNULL, stderr=open(os.path.join(run, 'serve-p%d-%s.log' % (i, tag)), 'w'), env=env)
    LIVE.append(p)
    wait_port(9101 + i)
    return p

def lab(args):
    r = subprocess.run([a.lab, '-endpoints', ','.join('http://127.0.0.1:%d' % (9101 + i) for i in range(a.parts)), '-route', a.route,
                        '-conc', str(a.conc), '-label', a.label] + (['-map', a.map] if a.map else []) + args, capture_output=True, text=True, env=env)
    if r.stderr.strip():
        sys.stderr.write(r.stderr[-3000:])
    out = json.loads(r.stdout.strip().splitlines()[-1]) if r.stdout.strip() else {'failed': True}
    if r.returncode != 0:
        out['failed'] = True
    return out

res = {'label': a.label, 'parts': a.parts, 'route': a.route, 'conc': a.conc, 'spec': os.path.basename(a.spec), 'replog': a.replog,
       'bin': os.path.basename(a.bin), 'srvflags': a.srvflags, 'map': a.map}
reps = []
largs = ['-mode', 'load', '-spec', a.spec, '-oracle', os.path.join(run, 'oracle.json')]
if a.replog:
    for j in range(a.followers):
        port_free(9201 + j)
        reps.append(subprocess.Popen([a.lab, '-mode', 'replica', '-listen', '127.0.0.1:%d' % (9201 + j), '-file', os.path.join(run, 'replica%d.log' % j)],
                                     stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL))
        LIVE.append(reps[-1])
        wait_port(9201 + j)
    largs += ['-replog', ','.join([os.path.join(run, 'leader.log')] + ['127.0.0.1:%d' % (9201 + j) for j in range(a.followers)])]
    if a.replog == 'payload':
        largs += ['-replog-payload']
if a.cut_at:
    largs += ['-cut-at', str(a.cut_at), '-cut-out', os.path.join(run, 'cut.json')] + (['-cut-group'] if a.cut_group else [])

srv = [start(i, 'load') for i in range(a.parts)]
c0 = [cpu(p.pid) for p in srv]
w0 = [wbytes(p.pid) for p in srv]
ld = lab(largs)
res.update({'load_' + k: v for k, v in ld.items() if k not in ('label', 'partitions', 'route', 'conc')})
res['srv_cpu_ms'] = [round(cpu(p.pid) - c, 1) for p, c in zip(srv, c0)]
res['srv_write_bytes'] = [wbytes(p.pid) - w for p, w in zip(srv, w0)]
res['srv_rss_hwm'] = [hwm(p.pid) for p in srv]
if a.cut_at and os.path.exists(os.path.join(run, 'cut.json')):
    res['cut_check'] = lab(['-mode', 'checkcut', '-oracle', os.path.join(run, 'cut.json')])
for p in srv:
    p.send_signal(signal.SIGTERM)
for p in srv:
    p.wait(timeout=300)
for p in reps:
    p.kill()
if a.replog:
    res['replog_alloc'] = [alloc(os.path.join(run, f)) for f in sorted(os.listdir(run)) if f.endswith('.log') and ('leader' in f or 'replica' in f)]
res['alloc_ingest'] = [alloc(os.path.join(run, 'p%d' % i)) for i in range(a.parts)]
if a.settle:
    t = time.time()
    for i in range(a.parts):
        st = os.path.join(run, 'p%d' % i)
        for cmd in (['gc', '-store', st, '-apply'], ['compact', '-store', st], ['repack', '-store', st, '-apply', '-recompress']):
            r = subprocess.run([a.bin] + cmd, capture_output=True, text=True)
            if r.returncode != 0:
                sys.stderr.write(r.stderr[-1500:])
                raise SystemExit('settle failed')
    res['settle_wall_s'] = round(time.time() - t, 2)
    res['alloc_settled'] = [alloc(os.path.join(run, 'p%d' % i)) for i in range(a.parts)]
    KEEP = ('unique_reachable_chunk_bytes', 'pack_file_bytes', 'journal_file_bytes', 'manifest_file_bytes', 'actual_store_file_bytes',
            'version_count', 'logical_version_bytes', 'packed_stored_bytes', 'chunk_store_file_bytes')
    res['stats_settled'] = []
    for i in range(a.parts):
        r = subprocess.run([a.bin, 'stats', '-store', os.path.join(run, 'p%d' % i), '-json'], capture_output=True, text=True)
        st = json.loads(r.stdout) if r.returncode == 0 else {}
        res['stats_settled'].append({k: st.get(k) for k in KEEP})
if a.verify:
    srv = [start(i, 'verify') for i in range(a.parts)]
    res['verify'] = lab(['-mode', 'verify', '-oracle', os.path.join(run, 'oracle.json')])
    for p in srv:
        p.send_signal(signal.SIGTERM)
    for p in srv:
        p.wait(timeout=300)
if a.cut_at and a.restore_cut and os.path.exists(os.path.join(run, 'cut.json')):
    cut = json.load(open(os.path.join(run, 'cut.json')))
    t = time.time()
    bad = n = 0
    for i in range(a.parts):
        ep = 'http://127.0.0.1:%d' % (9101 + i)
        dest = os.path.join(run, 'restored-p%d' % i)
        for bk, sid in sorted(cut['snapshots'].get(ep, {}).items()):
            bf = os.path.join(run, 'b-%s.zs3b' % sid)
            for cmd in (['bundle', 'export', '-store', os.path.join(run, 'p%d' % i), '-snapshot', sid, '-out', bf],
                        ['bundle', 'import', '-store', dest, '-in', bf]):
                r = subprocess.run([a.bin] + cmd, capture_output=True, text=True)
                if r.returncode != 0:
                    sys.stderr.write(r.stderr[-1500:])
                    raise SystemExit('cut restore failed')
            os.remove(bf)
            want = {k[len(bk) + 1:]: v for k, v in cut['oracle'].items() if k.startswith(bk + '/')}
            for key, sha in want.items():
                if a.route == 'key':
                    continue  # key routing: the bucket is spread; checked online by checkcut
                r = subprocess.run([a.bin, 'snapshot', 'cat', '-store', dest, sid, key], capture_output=True)
                n += 1
                if r.returncode != 0 or hashlib.sha256(r.stdout).hexdigest() != sha:
                    bad += 1
    res['cut_restore'] = {'checked': n, 'bad': bad, 'wall_s': round(time.time() - t, 2)}
print(json.dumps(res))
if not a.keep:
    shutil.rmtree(run, ignore_errors=True)
