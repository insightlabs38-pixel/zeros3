#!/usr/bin/env python3
"""E1 objects arm: each image file as an object (`zeros3 sync` to a lab server), the conventional way to keep the
files exactly; store bytes after each and after settling (repack -recompress, gc). usage: e1_objects.py OUT WORK BIN IMG..."""
import json, os, shutil, subprocess, sys, time
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from meas import timed, du
OUT, WORK, BIN = sys.argv[1:4]
IMGS = sys.argv[4:]
ENV = {k: v for k, v in os.environ.items() if not k.startswith('AWS_')}
st = os.path.join(WORK, 'st-objects'); shutil.rmtree(st, ignore_errors=True); os.makedirs(st)
SRV = os.path.join(os.path.dirname(os.path.abspath(__file__)), 'srv.sh')
port = '127.0.0.1:9178'
p = subprocess.Popen([SRV, BIN, st, port], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
def cpu(pid):
    f = open(f'/proc/{pid}/stat').read().split(')')[-1].split()
    return (int(f[11]) + int(f[12])) / os.sysconf('SC_CLK_TCK')
for _ in range(100):
    r = subprocess.run(['curl', '-s', '-o', '/dev/null', '-w', '%{http_code}', '--aws-sigv4', 'aws:amz:us-east-1:s3', '--user',
                        'AKIAZEROS3EXAMPLE01:zeros3exampleSecretKeyForM1TestingOnly01', '-X', 'PUT', '-H',
                        'x-amz-content-sha256: e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855', f'http://{port}/img'],
                       capture_output=True, text=True)
    if r.stdout == '200': break
    time.sleep(0.1)
spid = int(subprocess.run(['pgrep', '-f', f'serve -store {st}'], capture_output=True, text=True).stdout.split()[0])
log = open(OUT, 'a'); before = du(st)
for i, img in enumerate(IMGS):
    c0 = cpu(spid)
    r = timed([BIN, 'sync', '-endpoint', 'http://' + port, img, 's3://img/' + os.path.basename(img)], env=ENV)
    after = du(st)
    log.write(json.dumps(dict(arm='objects', step=i, image=os.path.basename(img), wall=r['wall'], client_cpu=r['cpu'], server_cpu=round(cpu(spid) - c0, 2),
                              added=after - before, store_bytes=after, rc=r['rc'])) + '\n'); before = after
p.terminate(); p.wait()
s = timed([BIN, 'repack', '-store', st, '-apply', '-recompress'], env=ENV); g = timed([BIN, 'gc', '-store', st], env=ENV)
log.write(json.dumps(dict(arm='objects', what='settle', wall=s['wall'] + g['wall'], cpu=s['cpu'] + g['cpu'], store_bytes=du(st))) + '\n')
