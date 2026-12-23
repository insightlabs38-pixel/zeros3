#!/usr/bin/env python3
"""scale.py BIN MKSTORE.PY DIR N: many small objects (0.5-3 KB of generated text) in two snapshots with 1% changed keys between them. The second sync writes
every key again, so both snapshots have manifests of their own: the metadata-heavy extreme. Prints wall, CPU, peak RSS and bytes read."""
import os, random, re, shutil, subprocess, sys, time, json
B, MK, D, N = os.path.abspath(sys.argv[1]), os.path.abspath(sys.argv[2]), sys.argv[3], int(sys.argv[4])
shutil.rmtree(D, ignore_errors=True); os.makedirs(D); os.chdir(D)
r = random.Random(7); words = [bytes(r.choices(b'abcdefghijklmnopqrstuvwxyz', k=r.randint(2, 9))) for _ in range(5000)]
body = lambda: b' '.join(r.choices(words, k=r.randint(80, 480)))
for v in ('1', '2'):
    for i in range(N):
        p = f'src/{v}/{i % 100:02d}/{i // 100 % 100:02d}'
        if i < 10000: os.makedirs(p, exist_ok=True)
        f = f'{p}/{i:07d}.txt'
        if v == '2' and r.random() > 0.01: os.link(f.replace('src/2', 'src/1', 1), f)
        else: open(f, 'wb').write(body())
t = time.time(); subprocess.run([sys.executable, MK, B, 'st', 'data=src'], check=True, stdout=subprocess.DEVNULL); print('store built in %.0f s' % (time.time() - t), flush=True)
def run(what, *c):
    t = time.time(); p = subprocess.Popen([B, *c], stdout=subprocess.PIPE); o = p.stdout.read()
    os.waitid(os.P_PID, p.pid, os.WEXITED | os.WNOWAIT); rd = int(re.search(r'rchar: (\d+)', open(f'/proc/{p.pid}/io').read()).group(1)); _, st, u = os.wait4(p.pid, 0); p.returncode = st
    if st: sys.exit(f'{c} failed')
    print(f'| {what} | {time.time()-t:.2f} | {u.ru_utime+u.ru_stime:.2f} | {u.ru_maxrss>>10} | {rd/1e6:.1f} |', flush=True); return o
print('| step | wall s | CPU s | RSS MB | read MB |\n|---|---|---|---|---|')
s = json.loads(run('archive create', 'archive', 'create', '-store', 'st', '-all', '-out', 'a.tar'))
print({k: s[k] for k in s if k not in ('roots', 'bases', 'archive', 'file')})
run('archive verify', 'archive', 'verify', 'a.tar'); run('archive list', 'archive', 'list', 'a.tar')
run('one small file', 'archive', 'cat', '-key', '07/03/0000307.txt', 'a.tar')
run('import', 'archive', 'import', '-store', 'new', 'a.tar')
i = s['roots'][-1]['id']
run('bundle export, last snapshot', 'bundle', 'export', '-store', 'st', '-snapshot', i, '-out', 'b.zs3b'); print('bundle of one snapshot', os.path.getsize('b.zs3b'))
run('bundle cat', 'bundle', 'cat', '-key', '07/03/0000307.txt', 'b.zs3b')
