#!/usr/bin/env python3
"""X1 trace: the file lifecycle of a real store under churn, for the device-placement model (x1_model.py).
24 epochs; epoch e syncs Go release tree e%8 over s3://dev/cur (every file rewritten when it changed) and, every 4th
epoch, over s3://dev/lts; then one online maintenance pass (gc + repack). After each step every file under the store
(packs, segments, journal, ...) is listed with size and mtime. Pin engine; nothing is changed in it.
usage: x1_trace.py BIN STORE PORT OUT.jsonl"""
import json, os, sys, time, subprocess, urllib.request
binp, store, port, out = sys.argv[1], sys.argv[2], sys.argv[3], sys.argv[4]
ep = f'http://127.0.0.1:{port}'
trees = [f'/home/user/corpus/trees/go{v}/golang.org/toolchain@v0.0.1-go{v}.linux-amd64' for v in
         ['1.20.14', '1.21.13', '1.22.12', '1.23.12', '1.24.13', '1.25.14', '1.26.12']] + ['/usr/local/go1.27.5']
env = {k: v for k, v in os.environ.items() if not k.startswith('AWS_')}
cred = ['--aws-sigv4', 'aws:amz:us-east-1:s3', '--user', 'AKIAZEROS3EXAMPLE01:zeros3exampleSecretKeyForM1TestingOnly01']
srv = subprocess.Popen(['/home/user/scripts/srv.sh', binp, store, '127.0.0.1:' + port, '-maintenance', 'all', '-maintenance-interval', '0'],
                       stdout=open(store + '.serve.log', 'w'), stderr=subprocess.STDOUT)
time.sleep(2)
subprocess.run(['curl', '-s', *cred, '-X', 'PUT', ep + '/dev', '-o', '/dev/null'])
def listing():
    fs = []
    for dp, _, names in os.walk(store):
        for n in names:
            p = os.path.join(dp, n)
            try:
                st = os.stat(p)
            except FileNotFoundError:
                continue
            fs.append([os.path.relpath(p, store), st.st_size, st.st_blocks * 512, st.st_mtime_ns, st.st_ino])
    return fs
def status():
    r = subprocess.run(['curl', '-s', *cred, ep + '/_zeros3/v1/maintenance'], capture_output=True)
    return json.loads(r.stdout or b'{}')
with open(out, 'w') as f:
    for e in range(24):
        for dest in ['cur'] + (['lts'] if e % 4 == 0 else []):
            subprocess.run(['/home/user/scripts/sync.sh', ep, trees[e % 8], f's3://dev/{dest}'], capture_output=True)
        f.write(json.dumps({'epoch': e, 'step': 'ingest', 't': time.time(), 'files': listing()}) + '\n'); f.flush()
        before = status()
        subprocess.run(['curl', '-s', *cred, '-X', 'POST', ep + '/_zeros3/v1/maintenance', '-o', '/dev/null'])
        for _ in range(600):
            time.sleep(1)
            s = status()
            if s != before and not s.get('running') and not s.get('pending'):
                break
        f.write(json.dumps({'epoch': e, 'step': 'maintenance', 't': time.time(), 'status': s, 'files': listing()}) + '\n'); f.flush()
        print(e, len(listing()), flush=True)
srv.terminate()
