"""ingest.py SPEC OUT ROUNDS BATCHES: pin append / new append / stream append, interleaved; fresh store each; then settled size."""
import sys, os, json, time, subprocess, shutil, signal
from lab import spec, rule, EP
from s3 import S3
T = os.sysconf('SC_CLK_TCK')
def cpu(p): f = open(f'/proc/{p}/stat').read().rsplit(')', 1)[1].split(); return (int(f[11]) + int(f[12])) / T
def io(p): return int([l for l in open(f'/proc/{p}/io') if l.startswith('write_bytes')][0].split()[1])
def du(d): return sum(os.lstat(os.path.join(r, f)).st_blocks * 512 for r, _, fs in os.walk(d) for f in fs)
out = open(sys.argv[2], 'a')
for rnd in range(int(sys.argv[3])):
    for s in spec(sys.argv[1]):
        data = open(s['path'], 'rb').read(); data = data[:data.rfind(b'\n') + 1]; cap = int(os.environ.get('CAP', '30000000'))
        if len(data) > cap: data = data[:data.rfind(b'\n', 0, cap) + 1]
        for batch in map(int, sys.argv[4].split(',')):
            arms = ['pin', 'new', 'stream']; arms = arms[rnd % 3:] + arms[:rnd % 3]
            d = data if batch >= 65536 else data[:data.rfind(b'\n', 0, 1000 * batch) + 1]
            for a in arms:
                shutil.rmtree('ist', ignore_errors=True); z = './pin' if a == 'pin' else './z3'
                p = subprocess.Popen([z, 'serve', '-addr', '127.0.0.1:9177', '-store', 'ist'], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
                for _ in range(200):
                    try: S3().req('PUT', '/s'); break
                    except OSError: time.sleep(.03)
                cmd = [z, 'append', '-endpoint', EP, '-batch-bytes', str(batch), '-', 's3://s/x'] if a != 'stream' else [z, 'stream', 'append', '-endpoint', EP, '-batch-bytes', str(batch), *rule(s), '-', 's3://s/x']
                c0, w0, t = cpu(p.pid), io(p.pid), time.time(); q = subprocess.Popen(cmd, stdin=subprocess.PIPE, stdout=subprocess.DEVNULL)
                q.stdin.write(d); q.stdin.close(); _, st, ru = os.wait4(q.pid, 0); assert st == 0
                r = dict(stream=s['name'], batch=batch, arm=a, round=rnd, bytes=len(d), wall=time.time() - t, client_cpu=ru.ru_utime + ru.ru_stime, rss_mb=ru.ru_maxrss / 1024, server_cpu=cpu(p.pid) - c0, written=io(p.pid) - w0)
                p.send_signal(signal.SIGINT); p.wait()
                if rnd == 0:
                    for c in (['gc'], ['compact'], ['repack', '-apply']): subprocess.run([z, c[0], '-store', 'ist', *(['-apply'] if c[0] != 'compact' else [])], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
                    r['settled'] = du('ist')
                out.write(json.dumps(r) + '\n'); out.flush()
import collections, statistics as S
g = collections.defaultdict(list)
for l in open(sys.argv[2]): r = json.loads(l); g[r['stream'], r['batch'], r['arm']].append(r)
print('stream | batch | arm | MB | wall ms (all rounds) | client CPU ms | server CPU ms | written MB | settled KB | client RSS MB')
for k, v in sorted(g.items()):
    m = lambda f: S.median(r[f] for r in v); st = [r['settled'] for r in v if 'settled' in r]
    print(' | '.join(map(str, [*k, f"{m('bytes')/1e6:.1f}", f"{1e3*m('wall'):.0f} ({' '.join(format(1e3*r['wall'],'.0f') for r in v)})", f"{1e3*m('client_cpu'):.0f}", f"{1e3*m('server_cpu'):.0f}", f"{m('written')/1e6:.1f}", f"{st[0]/1e3:.0f}" if st else '', f"{m('rss_mb'):.0f}"])))
