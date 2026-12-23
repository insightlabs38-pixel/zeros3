"""F50 fault driver: benign process interruption, an unavailable partition, a partition move, or an unavailable
log follower, during a load against P loopback owners. Research harness only.

fault=kill       SIGKILL owner i at --at seconds, restart it --down seconds later (same directory and port).
fault=move       SIGTERM owner i at --at, `handoff move` its store to a new directory, serve the destination
                 on the same port (DF142's proven move; the router keeps the same map).
fault=follower   with the reference log, SIGKILL one follower at --at and leave it down (majority remains).
fault=none       control.
After the load every owner stops, restarts, and every acknowledged write is read back exactly. Outage =
time from the last acknowledged operation of the faulted partition before the fault to its first one after.
Prints one JSON line."""
import argparse, json, os, shutil, signal, socket, subprocess, sys, threading, time

ap = argparse.ArgumentParser()
ap.add_argument('--bin', required=True)
ap.add_argument('--lab', default='/home/user/f50tools/f50lab')
ap.add_argument('--spec', required=True)
ap.add_argument('--parts', type=int, default=4)
ap.add_argument('--conc', type=int, default=16)
ap.add_argument('--label', required=True)
ap.add_argument('--work', default='/home/user/scratch/work')
ap.add_argument('--fault', default='kill')
ap.add_argument('--victim', type=int, default=1)
ap.add_argument('--at', type=float, default=1.5)
ap.add_argument('--down', type=float, default=1.0)
ap.add_argument('--replog', default='')
a = ap.parse_args()

run = os.path.join(a.work, a.label)
shutil.rmtree(run, ignore_errors=True)
os.makedirs(run)
env = dict(os.environ, GOMAXPROCS=os.environ.get('GOMAXPROCS', '4'))
CRED = ['-access-key', 'AKIAZEROS3EXAMPLE01', '-secret-key', 'zeros3exampleSecretKeyForM1TestingOnly01', '-region', 'us-east-1']
LIVE = []

def up(port):
    try:
        socket.create_connection(('127.0.0.1', port), 0.2).close()
        return True
    except OSError:
        return False

def wait_port(port, t=60):
    t0 = time.time()
    while time.time() - t0 < t:
        if up(port):
            return time.time() - t0
        time.sleep(0.01)
    raise SystemExit('port %d never opened' % port)

dirs = [os.path.join(run, 'p%d' % i) for i in range(a.parts)]
def start(i, tag):
    if up(9101 + i):
        raise SystemExit('port %d busy' % (9101 + i))
    p = subprocess.Popen([a.bin, 'serve', '-store', dirs[i], '-addr', '127.0.0.1:%d' % (9101 + i)] + CRED,
                         stdout=subprocess.DEVNULL, stderr=open(os.path.join(run, 'serve-p%d-%s.log' % (i, tag)), 'w'), env=env)
    LIVE.append(p)
    return p, wait_port(9101 + i)

srv = [start(i, 'load')[0] for i in range(a.parts)]
reps = []
largs = [a.lab, '-mode', 'load', '-spec', a.spec, '-conc', str(a.conc), '-label', a.label, '-oracle', os.path.join(run, 'oracle.json'),
         '-timeline', os.path.join(run, 'timeline.csv'),
         '-endpoints', ','.join('http://127.0.0.1:%d' % (9101 + i) for i in range(a.parts))]
if a.replog:
    for j in range(2):
        reps.append(subprocess.Popen([a.lab, '-mode', 'replica', '-listen', '127.0.0.1:%d' % (9201 + j), '-file', os.path.join(run, 'r%d.log' % j)],
                                     stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL))
        LIVE.append(reps[-1])
        wait_port(9201 + j)
    largs += ['-replog', ','.join([os.path.join(run, 'leader.log'), '127.0.0.1:9201', '127.0.0.1:9202'])]
res = {'label': a.label, 'fault': a.fault, 'parts': a.parts, 'victim': a.victim, 'at_s': a.at, 'down_s': a.down, 'spec': os.path.basename(a.spec),
       'bin': os.path.basename(a.bin), 'replog': a.replog}
t_load = time.time()
cl = subprocess.Popen(largs, stdout=subprocess.PIPE, stderr=open(os.path.join(run, 'client.err'), 'w'), text=True, env=env)
ev = {}
def inject():
    time.sleep(a.at)
    ev['fault_ms'] = (time.time() - t_load) * 1000
    i = a.victim
    if a.fault == 'kill':
        srv[i].send_signal(signal.SIGKILL)
        srv[i].wait()
        time.sleep(a.down)
        t = time.time()
        srv[i], _ = start(i, 'restart')
        ev['restart_to_listen_ms'] = (time.time() - t) * 1000
    elif a.fault == 'move':
        srv[i].send_signal(signal.SIGTERM)
        srv[i].wait()
        t = time.time()
        dest = os.path.join(run, 'p%d-moved' % i)
        r = subprocess.run([a.bin, 'handoff', 'move', '-store', dirs[i], '-dest', dest], capture_output=True, text=True)
        ev['move_ms'] = (time.time() - t) * 1000
        ev['move_rc'] = r.returncode
        if r.returncode != 0:
            sys.stderr.write(r.stderr[-2000:])
        dirs[i] = dest
        srv[i], _ = start(i, 'moved')
        ev['stop_to_listen_ms'] = (time.time() - t) * 1000
    elif a.fault == 'follower':
        reps[0].send_signal(signal.SIGKILL)
    ev['recovered_ms'] = (time.time() - t_load) * 1000
th = threading.Thread(target=inject)
if a.fault != 'none':
    th.start()
out, _ = cl.communicate()
if a.fault != 'none':
    th.join()
res.update(ev)
ld = json.loads(out.strip().splitlines()[-1])
res.update({'load_' + k: v for k, v in ld.items() if k not in ('label', 'partitions', 'route', 'conc')})
# outage of the faulted partition, and the others' rate before and during it
tl = [tuple(map(int, l.split(','))) for l in open(os.path.join(run, 'timeline.csv'))]
f = ev.get('fault_ms')
if f is not None:
    vic = sorted(t for t, p, ok in tl if p == a.victim and ok)
    before = [t for t in vic if t <= f]
    after = [t for t in vic if t > f]
    if before and after:
        res['outage_ms'] = after[0] - before[-1]
        w0, w1 = before[-1], after[0]
        oth = [t for t, p, ok in tl if p != a.victim and ok]
        pre = [t for t in oth if w0 - 1000 <= t < w0]
        dur = [t for t in oth if w0 <= t < w1]
        res['others_ops_per_s_before'] = round(len(pre) / 1.0, 1)
        res['others_ops_per_s_during'] = round(len(dur) / max(0.001, (w1 - w0) / 1000), 1)
    res['victim_failed_ops'] = sum(1 for t, p, ok in tl if p == a.victim and not ok)
for p in srv:
    p.send_signal(signal.SIGTERM)
for p in srv:
    p.wait(timeout=300)
for p in reps:
    p.kill()
srv = [start(i, 'verify')[0] for i in range(a.parts)]
r = subprocess.run([a.lab, '-mode', 'verify', '-oracle', os.path.join(run, 'oracle.json'), '-conc', '16',
                    '-endpoints', ','.join('http://127.0.0.1:%d' % (9101 + i) for i in range(a.parts))], capture_output=True, text=True)
res['verify'] = json.loads(r.stdout.strip().splitlines()[-1]) if r.stdout.strip() else {'failed': True, 'err': r.stderr[-500:]}
for p in srv:
    p.send_signal(signal.SIGTERM)
for p in srv:
    p.wait(timeout=300)
if a.fault == 'move':
    r = subprocess.run([a.bin, 'handoff', 'status', '-store', os.path.join(run, 'p%d' % a.victim)], capture_output=True, text=True)
    res['source_status'] = r.stdout.strip()[-300:]
print(json.dumps(res))
shutil.rmtree(run, ignore_errors=True)
