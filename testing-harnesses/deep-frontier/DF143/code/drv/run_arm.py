"""F49 driver: one ingest/maintain/restore/settle run of one arm against a fresh loopback server.
Prints one JSON line (merged client and server measurements). Research harness only."""
import json, os, signal, socket, subprocess, sys, time, shutil, argparse

ap = argparse.ArgumentParser()
ap.add_argument('--bin', required=True)
ap.add_argument('--client', default='./bin/client')
ap.add_argument('--spec', required=True)
ap.add_argument('--arm', required=True)
ap.add_argument('--batch', type=int, default=16)
ap.add_argument('--roll', type=int, default=8 << 20)
ap.add_argument('--work', default='./work')
ap.add_argument('--label', default='')
ap.add_argument('--port', type=int, default=9100)
ap.add_argument('--settle', type=int, default=1)
ap.add_argument('--ranges', type=int, default=100)
ap.add_argument('--keep', action='store_true')
ap.add_argument('--keepver', type=int, default=-1)
ap.add_argument('--srvflags', default='')
ap.add_argument('--queries', default='')
a = ap.parse_args()

store = os.path.join(a.work, 'store-%s' % a.label)
logdir = os.path.join(a.work, 'log-%s' % a.label)
for d in (store, logdir):
    shutil.rmtree(d, ignore_errors=True)
os.makedirs(logdir)
TCK = os.sysconf('SC_CLK_TCK')

def cpu(pid):
    with open('/proc/%d/stat' % pid) as f:
        v = f.read().rsplit(')', 1)[1].split()
    return (int(v[11]) + int(v[12])) * 1000.0 / TCK

def wrote(pid):
    for l in open('/proc/%d/io' % pid):
        if l.startswith('write_bytes'):
            return int(l.split()[1])

def hwm(pid):
    for l in open('/proc/%d/status' % pid):
        if l.startswith('VmHWM'):
            return int(l.split()[1]) * 1024
    return 0

def alloc(d):
    tot = files = logical = 0
    parts = {}
    for root, dirs, fs in os.walk(d):
        for f in fs:
            p = os.path.join(root, f)
            try:
                st = os.lstat(p)
            except FileNotFoundError:
                continue
            b = st.st_blocks * 512
            tot += b; files += 1; logical += st.st_size
            top = os.path.relpath(p, d).split(os.sep)[0]
            parts[top] = parts.get(top, 0) + b
    return tot, files, logical, parts

def client(mode, extra=()):
    cmd = [a.client, '-endpoint', 'http://127.0.0.1:%d' % a.port, '-spec', a.spec, '-arm', a.arm, '-batch', str(a.batch),
           '-roll', str(a.roll), '-mode', mode, '-logdir', logdir, '-label', a.label, '-nranges', str(a.ranges)] + list(extra)
    r = subprocess.run(cmd, capture_output=True, text=True)
    if r.returncode != 0:
        sys.stderr.write(r.stderr)
        raise SystemExit('client failed: %s' % mode)
    if r.stderr.strip():
        sys.stderr.write(r.stderr[-2000:])
    return json.loads(r.stdout.strip().splitlines()[-1])

env = dict(os.environ, GOMAXPROCS=os.environ.get('GOMAXPROCS', '4'))
def start_server(tag):
    p = subprocess.Popen([a.bin, 'serve', '-store', store, '-addr', '127.0.0.1:%d' % a.port, '-maintenance', 'all', '-maintenance-interval', '0', '-access-key', 'AKIAZEROS3EXAMPLE01', '-secret-key', 'zeros3exampleSecretKeyForM1TestingOnly01', '-region', 'us-east-1', '-maintenance-keep-versions', str(a.keepver)] + a.srvflags.split(),
                         stdout=subprocess.DEVNULL, stderr=open(os.path.join(a.work, 'serve-%s-%s.log' % (a.label, tag)), 'w'), env=env)
    for _ in range(300):
        try:
            socket.create_connection(('127.0.0.1', a.port), 0.2).close(); break
        except OSError:
            time.sleep(0.05)
    return p
srv = subprocess.Popen([a.bin, 'serve', '-store', store, '-addr', '127.0.0.1:%d' % a.port, '-maintenance', 'all', '-maintenance-interval', '0', '-access-key', 'AKIAZEROS3EXAMPLE01', '-secret-key', 'zeros3exampleSecretKeyForM1TestingOnly01', '-region', 'us-east-1', '-maintenance-keep-versions', str(a.keepver)] + a.srvflags.split(),
                       stdout=subprocess.DEVNULL, stderr=open(os.path.join(a.work, 'serve-%s.log' % a.label), 'w'), env=env)
for _ in range(300):
    try:
        socket.create_connection(('127.0.0.1', a.port), 0.2).close(); break
    except OSError:
        time.sleep(0.05)
res = {'srvflags': a.srvflags, 'keepver': a.keepver, 'label': a.label, 'arm': a.arm, 'batch': a.batch, 'roll': a.roll, 'spec': os.path.basename(a.spec), 'bin': os.path.basename(a.bin)}
w0 = wrote(srv.pid)
c0 = cpu(srv.pid)
ing = client('ingest')
c1 = cpu(srv.pid)
res.update({'ing_' + k: v for k, v in ing.items() if k not in ('label', 'arm', 'batch', 'roll', 'mode')})
res['srv_ingest_cpu_ms'] = c1 - c0
res['ingest_write_bytes'] = wrote(srv.pid) - w0
t, f, l, parts = alloc(store)
res.update(alloc_ingest=t, files_ingest=f, parts_ingest=parts)
locallog = alloc(logdir)[0] if a.arm == 'locallog' else 0
res['locallog_alloc'] = locallog
m = client('maint')
c2 = cpu(srv.pid)
res['srv_maint_cpu_ms'] = c2 - c1
res['maint_wall_ms'] = m.get('maint_wall_ms')
t, f, l, parts = alloc(store)
res.update(alloc_online=t, files_online=f, parts_online=parts)
rs = client('restore')
c3 = cpu(srv.pid)
res.update({'rst_' + k: v for k, v in rs.items() if k not in ('label', 'arm', 'batch', 'roll', 'mode')})
res['srv_restore_cpu_ms'] = c3 - c2
if a.ranges:
    rg = client('ranges')
    c4 = cpu(srv.pid)
    res.update({'rg_' + k: v for k, v in rg.items() if k not in ('label', 'arm', 'batch', 'roll', 'mode')})
    res['srv_ranges_cpu_ms'] = c4 - c3
res['srv_rss_hwm'] = hwm(srv.pid)
srv.send_signal(signal.SIGTERM)
srv.wait(timeout=120)
if a.settle:
    w = time.time()
    for cmd in (['gc', '-store', store, '-apply'], ['compact', '-store', store], ['repack', '-store', store, '-apply', '-recompress']):
        r = subprocess.run([a.bin] + cmd, capture_output=True, text=True)
        if r.returncode != 0:
            sys.stderr.write(r.stderr[-1500:])
    res['settle_wall_ms'] = int((time.time() - w) * 1000)
    t, f, l, parts = alloc(store)
    res.update(alloc_settled=t, files_settled=f, parts_settled=parts)
    r = subprocess.run([a.bin, 'verify', '-store', store, '-deep'], capture_output=True, text=True)
    res['settled_verify_deep_rc'] = r.returncode
    if a.queries:
        srv2 = start_server('select')
        for temp in ('cold', 'warm'):
            c0 = cpu(srv2.pid)
            q = client('select', ['-queries', a.queries])
            res.update({'sel_%s_%s' % (temp, k): v for k, v in q.items() if k not in ('label', 'arm', 'batch', 'roll', 'mode')})
            res['srv_select_%s_cpu_ms' % temp] = cpu(srv2.pid) - c0
        srv2.send_signal(signal.SIGTERM)
        srv2.wait(timeout=120)
print(json.dumps(res))
if not a.keep:
    shutil.rmtree(store, ignore_errors=True)
shutil.rmtree(logdir, ignore_errors=True)
