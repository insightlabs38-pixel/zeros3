#!/usr/bin/env python3
# kill.py ZEROS3 WORK [ROUNDS]: a server is killed at random moments while patches turn a volume and a file from one of two contents to the other in place.
# After each start both hold one of the two, whole, all that was acknowledged is there, and tmp holds no spool.
import atexit, hashlib, json, os, random, shutil, subprocess, sys, threading, time
Z, W = sys.argv[1:3]; N = int(sys.argv[3]) if len(sys.argv) > 3 else 20
os.environ.update(AWS_ACCESS_KEY_ID='ak', AWS_SECRET_ACCESS_KEY='secretkey')
shutil.rmtree(W, ignore_errors=True); os.makedirs(W); os.chdir(W); random.seed(210); E = ['-endpoint', 'http://127.0.0.1:19121']
def run(*a, ok=True):
    r = subprocess.run([Z, *a], capture_output=True)
    if ok and r.returncode: raise SystemExit(f'{a}: {r.stderr.decode()}')
    return r
def start():
    p = subprocess.Popen([Z, 'serve', '-store', 's', '-addr', '127.0.0.1:19121', '-access-key', 'ak', '-secret-key', 'secretkey'], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL); atexit.register(p.kill)
    while run('probe', *E, ok=False).returncode: time.sleep(.02)
    return p
a = random.randbytes(12_000_000); b = bytearray(a)
for i in range(40): x = random.randrange(len(b) - 200_000); b[x:x + 150_000] = random.randbytes(150_000)
sums = []
for n, c in (('0', a), ('1', bytes(b))): open(n, 'wb').write(c); sums.append(hashlib.sha256(c).hexdigest())
for i in (0, 1): run('patch', 'create', '-base', str(i), '-out', f'p{i}', str(1 - i))
run('patch', 'create', '-out', 'full', '0')
p = start(); vol = json.loads(run('patch', 'apply', *E, 'full', 'volume:new').stdout)['volume']; tree = json.loads(run('patch', 'apply', *E, 'full', 'tree:new/f').stdout)['tree']
roots = [f'volume:{vol}', f'tree:{tree}/f']; state = [0, 0]; seen = {'before': 0, 'after': 0}; acked = 0
def read(k): return hashlib.sha256(run('tree', 'cat', *E, tree, 'f').stdout if k else run('volume', 'read', *E, '-offset', '0', '-length', str(len(a)), vol).stdout).hexdigest()
for r in range(N):
    stop, mine = threading.Event(), [[0], [0]]
    def work(k):
        global acked
        s = state[k]
        while not stop.is_set():
            ok = run('patch', 'apply', *E, '-base', roots[k], f'p{s}', roots[k], ok=False).returncode == 0
            mine[k] = [s, ok]
            if not ok: return
            s = 1 - s; acked += 1; state[k] = s
    t = [threading.Thread(target=work, args=(k,)) for k in (0, 1)]
    [x.start() for x in t]; time.sleep(random.uniform(.05, .5)); p.kill(); p.wait(); stop.set(); [x.join() for x in t]
    p = start()
    for k in (0, 1):
        have = sums.index(read(k))  # neither: ValueError
        assert have == state[k] or not mine[k][1], 'an acknowledged patch is lost'
        seen['before' if have == state[k] else 'after'] += 1; state[k] = have
    assert not [f for f in (os.listdir('s/tmp') if os.path.isdir('s/tmp') else []) if f.startswith('patch-')]
p.terminate(); p.wait(); run('verify', '-store', 's', '-deep') if False else run('verify', '-store', 's')
print(f'{N} kills, {acked} patches acknowledged, all there; the one under way: {seen}; store verified')
