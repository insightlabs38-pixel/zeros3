#!/usr/bin/env python3
"""7D deeper investigation on the 1M-object store from d7_cost.py.

(1) Checkpoint lifecycle after damage and after loss: start a server on a store whose namespace checkpoint is
    damaged (or missing), keep it running, and time when a fresh checkpoint appears (file identity changes), with
    the server's peak RSS from /proc; then time the next open.
(2) Online recovery work at scale: an explicit online maintenance pass (POST /_zeros3/v1/maintenance, mode gc) on
    the same store while serving, with pass duration from the server's own pass report and the server's peak RSS
    (VmHWM) before and after.
No engine instrumentation; only the engine's own log lines and /proc."""
import os, sys, re, json, time, shutil
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
os.environ.setdefault('PORT', '19445')
import lanes as L
import d7_cost as C

ZBIN = C.ZBIN
W = C.W
N = int(sys.argv[1]) if len(sys.argv) > 1 else 1000000


def hwm(pid):
    try:
        for l in open(f'/proc/{pid}/status'):
            if l.startswith('VmHWM'):
                return int(l.split()[1])
    except OSError:
        return None


def ident(p):
    try:
        st = os.stat(p)
        return (st.st_ino, st.st_size, int(st.st_mtime))
    except OSError:
        return None


def lifecycle(st, how, out):
    zck = os.path.join(st, 'journal', 'namespace-v4.zck')
    if not os.path.exists(zck):
        C.measure([ZBIN, 'namespace-checkpoint', '-store', st])
    if how == 'damaged':
        with open(zck, 'r+b') as f:
            f.seek(os.path.getsize(zck) // 2)
            b = f.read(1)
            f.seek(-1, 1)
            f.write(bytes([b[0] ^ 0x40]))
    else:
        os.remove(zck)
    before = ident(zck)
    log = os.path.join(W, f'deep-{how}.log')
    if os.path.exists(log):
        os.remove(log)
    t0 = time.time()
    s = L.Serve(ZBIN, st, W, log=log)
    t_listen = time.time() - t0
    fresh_at, peak = None, 0
    while time.time() - t0 < 60:
        peak = max(peak, hwm(s.p.pid) or 0)
        cur = ident(zck)
        if cur and cur != before:
            fresh_at = time.time() - t0
            break
        time.sleep(0.05)
    time.sleep(0.5)
    peak = max(peak, hwm(s.p.pid) or 0)
    s.term()
    lines = [l.strip() for l in open(log, errors='replace') if 'checkpoint' in l or 'namespace' in l][:6]
    nxt = C.measure(C_base(st), serve=True)
    r = {'n': N, 'what': f'ckpt-{how}-lifecycle', 'listen_s': round(t_listen, 3), 'fresh_ckpt_after_s': fresh_at and round(fresh_at, 3),
         'server_hwm_kib': peak, 'ckpt_bytes': os.path.getsize(zck) if os.path.exists(zck) else None, 'log': lines, 'next_open': nxt}
    out.write(json.dumps(r) + '\n')
    out.flush()
    print(json.dumps(r)[:600], flush=True)


def C_base(st):
    ak, sk = L.keys(W)
    return [ZBIN, 'serve', '-store', st, '-addr', f'127.0.0.1:{L.PORT}', '-access-key', ak, '-secret-key', sk, '-region', 'us-east-1']


def online_pass(st, out, keep):
    log = os.path.join(W, f'deep-maint-{keep}.log')
    if os.path.exists(log):
        os.remove(log)
    extra = ['-maintenance', 'gc', '-maintenance-interval', '0', '-maintenance-keep-versions', str(keep)]
    s = L.Serve(ZBIN, st, W, extra=extra, log=log)
    h0 = hwm(s.p.pid)
    t0 = time.time()
    import threading
    peak = [h0 or 0]
    stop = [False]

    def poll():
        while not stop[0]:
            peak[0] = max(peak[0], hwm(s.p.pid) or 0)
            time.sleep(0.05)
    th = threading.Thread(target=poll)
    th.start()
    r = L.c24(W, 'raw', '-m', 'POST', '-p', '/_zeros3/v1/maintenance', timeout=1800)
    # the POST is accepted at once (202); the pass runs in the background: wait for its report line
    while time.time() - t0 < 1800:
        if 'maintenance pass' in open(log, errors='replace').read():
            break
        time.sleep(0.1)
    wall = time.time() - t0
    peak[0] = max(peak[0], hwm(s.p.pid) or 0)
    stop[0] = True
    th.join()
    s.term()
    rep = None
    for line in open(log, errors='replace'):
        m = re.search(r'maintenance pass(?: failed)?: (\{.*\})$', line)
        if m:
            try:
                rep = json.loads(m.group(1))
            except ValueError:
                rep = m.group(1)[:300]
    row = {'n': N, 'what': f'online-gc-pass-keep{keep}', 'post': r.stdout.strip()[:120], 'post_wall_s': round(wall, 3),
           'hwm_before_kib': h0, 'hwm_peak_kib': peak[0],
           'report': {k: rep.get(k) for k in list(rep)[:40]} if isinstance(rep, dict) else rep}
    out.write(json.dumps(row) + '\n')
    out.flush()
    print(json.dumps(row)[:900], flush=True)


if __name__ == '__main__':
    st = os.path.join(W, f'n{N}.store')
    out = open(os.path.join(W, 'deep.jsonl'), 'a')
    if '-passes-only' not in sys.argv:
        lifecycle(st, 'damaged', out)
        lifecycle(st, 'missing', out)
    online_pass(st, out, -1)
    online_pass(st, out, 0)
    mp = os.path.join(W, f'n{N}.map')
    row = {'n': N, 'what': 'deep-sample-check', 'check': C.sample_check(st, mp, max(1, N // 2000))}
    out.write(json.dumps(row) + '\n')
    print(row, flush=True)
