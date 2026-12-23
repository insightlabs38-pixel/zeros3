"""DF147 lab: one server process per cell, one JSON line per run. run.py OUT ROUNDS ARM=BIN[,...] CELL..., a cell being
name:fsync_us:client flags. Arms of a round run back to back on the same host, order rotated."""
import json, os, shutil, signal, socket, subprocess, sys, time
out, rounds, arms, cells = sys.argv[1], int(sys.argv[2]), [a.split('=') for a in sys.argv[3].split(',')], sys.argv[4:]
W = os.environ['LABWORK']; LOAD = os.environ['LABLOAD']; TCK = os.sysconf('SC_CLK_TCK')
def cpu(p):
    v = open('/proc/%d/stat' % p).read().rsplit(')', 1)[1].split(); return (int(v[11]) + int(v[12])) / TCK
def field(p, f, k):
    for l in open('/proc/%d/%s' % (p, f)):
        if l.startswith(k): return int(l.split()[1])
def alloc(d):
    return sum(os.lstat(os.path.join(r, f)).st_blocks * 512 for r, _, fs in os.walk(d) for f in fs)
for rnd in range(rounds):
    for cell in cells:
        name, us, flags = cell.split(':', 2)
        for i in range(len(arms)):
            arm, binp = arms[(i + rnd) % len(arms)]
            only = [f[5:].split(',') for f in flags.split() if f.startswith('arms=')]
            if only and arm not in only[0]: continue
            extra = []
            if '+' in arm: extra = ['-' + x.replace('~', '=') for x in arm.split('+')[1:]]
            store = W + '/store'; shutil.rmtree(store, ignore_errors=True)
            p = subprocess.Popen([binp, 'serve', '-store', store, '-addr', '127.0.0.1:9147', '-access-key', 'AKIAZEROS3EXAMPLE01',
                '-secret-key', 'zeros3exampleSecretKeyForM1TestingOnly01', '-region', 'us-east-1', '-maintenance', 'off'], stdout=subprocess.DEVNULL,
                stderr=open(W + '/serve.log', 'w'), env=dict(os.environ, ZEROS3_LAB_FSYNC_US=us))
            for _ in range(200):
                try: socket.create_connection(('127.0.0.1', 9147), .2).close(); break
                except OSError: time.sleep(.03)
            c0, w0, n0 = cpu(p.pid), field(p.pid, 'io', 'write_bytes'), field(p.pid, 'io', 'wchar')
            c = subprocess.Popen([LOAD] + [f for f in flags.split() if not f.startswith('arms=')] + extra, stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True)
            if c.stdout.readline().strip() != 'measured': print('client failed'); p.kill(); sys.exit(1)
            c1, w1, rss, al = cpu(p.pid), field(p.pid, 'io', 'write_bytes'), field(p.pid, 'status', 'VmHWM') / 1024, alloc(store)
            j = json.loads(c.communicate('\n')[0])
            j.update(cell=name, arm=arm, round=rnd, fsync_us=int(us), cpu_us_ack=(c1 - c0) * 1e6 / j['acks'],
                wB_ack=(w1 - w0) / j['acks'], rss_mb=rss, alloc_ack=al / j['acks'])
            p.send_signal(signal.SIGTERM); p.wait()
            print('%-14s %-10s %8.0f/s p50 %7.2f p95 %7.2f p99 %7.2f cpu %5.0f us/ack wr %7.0f B/ack rss %4.0f fail %d inexact %d %s' % (name, arm, j['acks_s'], j['p50'], j['p95'], j['p99'],
                j['cpu_us_ack'], j['wB_ack'], j['rss_mb'], j['fail'], j['inexact'], 'put %.0f/s p50 %.2f p99 %.2f' % (j['puts_s'], j['put_p50'], j['put_p99']) if 'puts_s' in j else ''), flush=True)
            open(out, 'a').write(json.dumps(j) + '\n')
shutil.rmtree(W + '/store', ignore_errors=True)
