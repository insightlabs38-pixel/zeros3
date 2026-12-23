"""DF146 driver: one arm against a fresh loopback server; with --again the server is restarted and every
request sent again under its ID. Prints one JSON line."""
import argparse, atexit, json, os, shutil, signal, socket, subprocess, sys, time
ap = argparse.ArgumentParser()
for f in ('bin', 'client', 'spec', 'work', 'name', 'arm'): ap.add_argument('--' + f, required=True)
ap.add_argument('--id', default='none'); ap.add_argument('--batch', default='16'); ap.add_argument('--most', default='0')
ap.add_argument('--again', action='store_true'); ap.add_argument('--round', type=int, default=0); ap.add_argument('--port', default='9146')
a = ap.parse_args()
store = os.path.join(a.work, 'store-' + a.name)
shutil.rmtree(store, ignore_errors=True)
TCK = os.sysconf('SC_CLK_TCK')
def cpu(p):
    v = open('/proc/%d/stat' % p).read().rsplit(')', 1)[1].split()
    return (int(v[11]) + int(v[12])) * 1000 / TCK
def wrote(p): return next(int(l.split()[1]) for l in open('/proc/%d/io' % p) if l.startswith('write_bytes'))
def hwm(p): return next(int(l.split()[1]) * 1024 for l in open('/proc/%d/status' % p) if l.startswith('VmHWM'))
def serve():
    with socket.socket() as k:
        if not k.connect_ex(('127.0.0.1', int(a.port))): raise SystemExit('port in use')
    p = subprocess.Popen([a.bin, 'serve', '-store', store, '-addr', '127.0.0.1:' + a.port, '-access-key', 'AKIAZEROS3EXAMPLE01',
        '-secret-key', 'zeros3exampleSecretKeyForM1TestingOnly01', '-region', 'us-east-1'], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    atexit.register(p.kill)
    for _ in range(400):
        try: socket.create_connection(('127.0.0.1', int(a.port)), 0.2).close(); return p
        except OSError: time.sleep(0.02)
        if p.poll() is not None: break
    raise SystemExit('server did not start')
def stop(p): p.send_signal(signal.SIGTERM); p.wait(60)
seed = str(int(time.time() * 1000))
def client(*x):
    r = subprocess.run([a.client, '-endpoint', 'http://127.0.0.1:' + a.port, '-spec', a.spec, '-arm', a.arm, '-id', a.id, '-batch', a.batch, '-most', a.most, '-seed', seed, *x],
        capture_output=True, text=True)
    if r.returncode: raise SystemExit(a.name + ': ' + r.stderr)
    return json.loads(r.stdout)
def du():
    n = 0
    for d, _, fs in os.walk(store):
        for f in fs: n += os.lstat(os.path.join(d, f)).st_blocks * 512
    return n
def journal(): return sum(os.path.getsize(os.path.join(d, f)) for d, _, fs in os.walk(os.path.join(store, 'journal')) for f in fs if f.endswith('.log'))
p = serve(); c0, w0 = cpu(p.pid), wrote(p.pid)
res = client('-check=false'); res.update(name=a.name, round=a.round, cpu_ms=cpu(p.pid) - c0, write_bytes=wrote(p.pid) - w0, rss=hwm(p.pid))
stop(p)
res.update(alloc=du(), journal=journal())
if a.again:
    p = serve(); c0, w0 = cpu(p.pid), wrote(p.pid)
    r = client('-again')
    res.update(again_p50_ms=r['p50_ms'], again_p99_ms=r['p99_ms'], again_replayed=r['replayed'], again_exact=r['exact'], again_cpu_ms=cpu(p.pid) - c0, again_write_bytes=wrote(p.pid) - w0)
    stop(p)
    res['verify_rc'] = subprocess.run([a.bin, 'verify', '-store', store, '-deep'], capture_output=True).returncode
print(json.dumps(res)); sys.stdout.flush()
shutil.rmtree(store, ignore_errors=True)
