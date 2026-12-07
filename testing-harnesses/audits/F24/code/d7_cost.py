#!/usr/bin/env python3
"""7D: recovery cost by store size.

Builds stores of N small objects through real signed PUTs (f24c fill keeps the
independent expected map), then measures, per size, with the engine's own
commands and no instrumentation inside the engine:
  open-clean        serve start until it listens, after a clean stop
  open-clean-replay the same with -namespace-checkpoint=false (whole-journal replay)
  open-after-kill   after SIGKILL of a server that was writing (journal tail newer than the checkpoint)
  journal-inspect, verify, verify-deep, gc (dry run)
Each row: wall seconds, CPU seconds (rusage of the child), peak RSS (KiB), bytes the process read (rchar and
read_bytes from /proc/PID/io, sampled every 10 ms; for exited commands the last sample before exit), and a
sample read-back through the expected map after the reopen (exactness, not just speed)."""
import os, sys, json, shutil, subprocess, time, signal, resource
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
os.environ.setdefault('PORT', '19445')
import lanes as L

ZBIN = os.environ.get('ZBIN', '/home/user/bin/zeros3-df49')
W = os.environ.get('W', '/home/user/w/d7')


def io(pid):
    try:
        d = dict(l.split(':') for l in open(f'/proc/{pid}/io'))
        return {'rchar': int(d['rchar']), 'read_bytes': int(d['read_bytes']), 'wchar': int(d['wchar'])}
    except (OSError, KeyError, ValueError):
        return None


def measure(args, serve=False, env=None, timeout=3600):
    """Run args; for serve, stop at the first listen (the store is opened before the listener). Reaps with wait4
    so CPU and peak RSS are the child's own."""
    cwd = os.path.join(W, 'cwd')
    os.makedirs(cwd, exist_ok=True)
    e = dict(os.environ)
    if env:
        e.update(env)
    out = open(os.path.join(W, 'measure.log'), 'ab')
    out.write(('\n### ' + ' '.join(args) + '\n').encode())
    out.flush()
    t0 = time.time()
    p = subprocess.Popen(args, stdout=out, stderr=out, env=e, cwd=cwd)
    last, listen, res = None, None, None
    while True:
        s = io(p.pid)
        if s:
            last = s
        if serve and not L.portfree():
            listen = time.time() - t0
            last = io(p.pid) or last
            os.kill(p.pid, signal.SIGTERM)
            break
        pid, status, ru = os.wait4(p.pid, os.WNOHANG)
        if pid:
            res = (status, ru)
            break
        if time.time() - t0 > timeout:
            os.kill(p.pid, signal.SIGKILL)
            break
        time.sleep(0.01)
    wall = time.time() - t0
    if res is None:
        _, status, ru = os.wait4(p.pid, 0)
        res = (status, ru)
    p.returncode = 0
    status, ru = res
    for _ in range(400):
        if L.portfree():
            break
        time.sleep(0.05)
    return {'wall_s': round(listen if serve else wall, 3), 'listened': (listen is not None) if serve else None,
            'cpu_s': round(ru.ru_utime + ru.ru_stime, 3), 'maxrss_kib': ru.ru_maxrss,
            'rc': os.waitstatus_to_exitcode(status), 'io': last}


def du(p):
    return int(subprocess.run(['du', '-sb', p], capture_output=True, text=True).stdout.split()[0])


def build(n, size):
    st = os.path.join(W, f'n{n}.store')
    mp = os.path.join(W, f'n{n}.map')
    done = st + '.done'
    if os.path.exists(done):
        return st, mp
    shutil.rmtree(st, ignore_errors=True)
    if os.path.exists(mp):
        os.remove(mp)
    s = L.Serve(ZBIN, st, W, log=os.path.join(W, f'n{n}.build.log'))
    L.c24(W, 'mkbucket', '-b', 'f24', check=True)
    t0 = time.time()
    step = 50000
    for a in range(0, n, step):
        r = L.c24(W, 'fill', '-n', str(min(step, n - a)), '-start', str(a), '-size', str(size), '-workers', '32', '-out', mp, timeout=7200)
        print(f'  fill {a}+{min(step, n - a)}: {r.stdout.strip()} {round(time.time() - t0, 1)}s', flush=True)
    s.term()
    open(done, 'w').write(json.dumps({'n': n, 'size': size, 'fill_s': round(time.time() - t0, 1)}))
    return st, mp


def sample_check(st, mp, every):
    s = L.Serve(ZBIN, st, W, log=os.path.join(W, 'check.log'))
    r = L.c24(W, 'fillcheck', '-map', mp, '-every', str(every), '-workers', '16', timeout=7200)
    s.term()
    return r.stdout.strip()[:200]


def row(out, n, what, m, **kw):
    r = {'n': n, 'what': what, **m, **kw}
    out.write(json.dumps(r) + '\n')
    out.flush()
    print(json.dumps(r), flush=True)


def ckpt(st):
    p = os.path.join(st, 'journal', 'namespace-v4.zck')
    return os.path.getsize(p) if os.path.exists(p) else None


def lastlog(n=3):
    try:
        return open(os.path.join(W, 'measure.log'), 'rb').read().decode(errors='replace').strip().splitlines()[-n:]
    except OSError:
        return []


def run(n, size=1024):
    st, mp = build(n, size)
    out = open(os.path.join(W, 'cost.jsonl'), 'a')
    info = json.load(open(st + '.done'))
    row(out, n, 'store', {'bytes': du(st), 'journal_bytes': os.path.getsize(os.path.join(st, 'journal', 'visibility.log')), **info})
    ak, sk = L.keys(W)
    base = [ZBIN, 'serve', '-store', st, '-addr', f'127.0.0.1:{L.PORT}', '-access-key', ak, '-secret-key', sk, '-region', 'us-east-1']
    zck = os.path.join(st, 'journal', 'namespace-v4.zck')
    row(out, n, 'open', measure(base, serve=True), ckpt=ckpt(st))
    row(out, n, 'open-2', measure(base, serve=True), ckpt=ckpt(st))
    row(out, n, 'namespace-checkpoint', measure([ZBIN, 'namespace-checkpoint', '-store', st]), ckpt=ckpt(st))
    row(out, n, 'open-ckpt', measure(base, serve=True), ckpt=ckpt(st))
    row(out, n, 'open-ckpt-2', measure(base, serve=True), ckpt=ckpt(st))
    row(out, n, 'open-replay-forced', measure(base + ['-namespace-checkpoint=false'], serve=True), ckpt=ckpt(st))
    for cmd in (['journal', 'inspect'], ['verify'], ['verify', '-deep'], ['gc']):
        row(out, n, '-'.join(cmd), measure([ZBIN, *cmd, '-store', st]))
    # derived state damaged: flip one byte in the middle of the checkpoint; the open must fall back, not fail or lie
    if os.path.exists(zck):
        keep = zck + '.f24keep'
        shutil.copy2(zck, keep)
        with open(zck, 'r+b') as f:
            f.seek(os.path.getsize(zck) // 2)
            b = f.read(1)
            f.seek(-1, 1)
            f.write(bytes([b[0] ^ 0x40]))
        row(out, n, 'open-ckpt-damaged', measure(base, serve=True), ckpt=ckpt(st), log=lastlog())
        row(out, n, 'check-after-damaged-ckpt', {'check': sample_check(st, mp, max(1, n // 2000))})
        if os.path.exists(zck):
            os.remove(zck)
        row(out, n, 'open-ckpt-missing', measure(base, serve=True), ckpt=ckpt(st), log=lastlog())
        os.remove(keep)
    # unclean termination while writing: SIGKILL a writing server, then measure the reopen
    s = L.Serve(ZBIN, st, W, log=os.path.join(W, 'kill.log'))
    fill = subprocess.Popen([L.F24C, '-endpoint', L.EP, '-ak', s.ak, '-sk', s.sk, 'fill', '-n', '200000', '-start', str(n), '-size', str(size),
                             '-workers', '8', '-out', mp + '.tail'], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    time.sleep(0.6)
    s.kill9()
    fill.wait()
    row(out, n, 'open-after-kill', measure(base, serve=True), ckpt=ckpt(st), log=lastlog())
    row(out, n, 'open-after-kill-2', measure(base, serve=True), ckpt=ckpt(st))
    row(out, n, 'sample-check', {'check': sample_check(st, mp, max(1, n // 2000))})
    if os.path.exists(mp + '.tail'):
        row(out, n, 'tail-check', {'acked_tail': sum(1 for _ in open(mp + '.tail')), 'check': sample_check(st, mp + '.tail', 1)})
        os.remove(mp + '.tail')
    row(out, n, 'verify-final', measure([ZBIN, 'verify', '-store', st]), log=lastlog(8))


if __name__ == '__main__':
    os.makedirs(W, exist_ok=True)
    for a in sys.argv[1:]:
        run(int(a))
