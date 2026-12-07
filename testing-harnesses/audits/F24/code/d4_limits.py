#!/usr/bin/env python3
"""Domain 4: per-process limits and abandoned uploads (no global limit is changed).

  aborts   : clients that drop the connection mid-PUT (f24c abort), with a small
             -max-concurrent-uploads; then normal concurrent PUTs must still be
             admitted (no leaked slots), fds/threads return to baseline, and staging
             files (tmp/) are cleaned by a maintenance pass or a restart.
  nofile-N : `zeros3 serve` under prlimit --nofile=N (this child only) with a
             16-worker ledgered workload plus a reader; afterwards the server must
             still answer, and the ledger oracle (unknown outcomes allowed) and
             verify -deep must be clean.
  as-M     : serve under prlimit --as=M MiB (address-space limit, this child only):
             the Go runtime cannot map more memory; an honest process failure is
             acceptable, wrong data or a store that will not reopen is not.
  gomemlimit-M: GOMEMLIMIT soft limit (the runtime collects harder; nothing may fail)."""
import os, sys, json, shutil, subprocess, time, threading
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
os.environ.setdefault('PORT', '19441')
import lanes as L

ZBIN = os.environ.get('ZBIN', '/home/user/bin/zeros3-df49')
W = os.environ.get('W', '/home/user/w/d4l')
MIX = 'small:20,medium:14,large:10,mpu:3,copy:6,delete:8,edit:12,text:8'


def proc_stats(pid):
    try:
        th = [l for l in open(f'/proc/{pid}/status') if l.startswith(('Threads', 'VmRSS', 'VmHWM'))]
        return {'fds': len(os.listdir(f'/proc/{pid}/fd')), **{l.split(':')[0]: l.split(':')[1].strip() for l in th}}
    except OSError:
        return None


def tmpfiles(st):
    p = os.path.join(st, 'tmp')
    return sorted(os.listdir(p)) if os.path.isdir(p) else []


def case_aborts():
    work = os.path.join(W, 'aborts')
    shutil.rmtree(work, ignore_errors=True)
    os.makedirs(work)
    st = os.path.join(work, 'store')
    extra = ['-max-concurrent-uploads', '2', '-maintenance', 'gc', '-maintenance-interval', '0']
    s = L.Serve(ZBIN, st, W, extra=extra, log=os.path.join(work, 'serve.log'))
    pid = s.engine_pid()
    L.c24(W, 'raw', '-m', 'PUT', '-p', '/f24')
    row = {'case': 'aborts', 'baseline': proc_stats(pid)}
    t0 = time.time()
    r = L.c24(W, 'abort', '-p', '/f24/ab', '-size', str(8 << 20), '-after', str(3 << 20), '-n', '20', timeout=600)
    row['aborts'] = r.stdout.strip()
    row['abort_s'] = round(time.time() - t0, 2)
    time.sleep(1)
    row['after_aborts'] = proc_stats(pid)
    row['tmp_after_aborts'] = len(tmpfiles(st))
    # aborted multipart part
    cr = L.c24(W, 'raw', '-m', 'POST', '-p', '/f24/mp', '-q', 'uploads', '-o', os.path.join(work, 'mpu.xml'))
    import re
    up = re.search(r'<UploadId>([^<]+)</UploadId>', open(os.path.join(work, 'mpu.xml')).read())
    if up:
        r = L.c24(W, 'abort', '-p', '/f24/mp', '-q', f'partNumber=1&uploadId={up.group(1)}', '-size', str(6 << 20), '-after', str(2 << 20), '-n', '5')
        row['aborted_parts'] = r.stdout.strip()
    # normal concurrent PUTs must be admitted: 8 workers of large bodies against 2 slots
    led = os.path.join(work, 'after.ledger')
    t0 = time.time()
    w = L.c24(W, 'work', '-b', 'f24', '-ledger', led, '-seed', '7', '-ops', '6', '-keys', '8', '-workers', '8', '-mix', 'large:10,small:5', timeout=900)
    row['work_after'] = (w.stdout.strip().splitlines() or [''])[-1][-200:]
    row['work_s'] = round(time.time() - t0, 2)
    row['after_work'] = proc_stats(pid)
    L.c24(W, 'raw', '-m', 'POST', '-p', '/_zeros3/v1/maintenance', timeout=120)
    time.sleep(3)
    sj = os.path.join(work, 'maint.json')
    L.c24(W, 'raw', '-m', 'GET', '-p', '/_zeros3/v1/maintenance', '-o', sj)
    try:
        last = json.load(open(sj)).get('last') or {}
        row['maint'] = {k: last.get(k) for k in ('tmp_files_deleted', 'bytes_reclaimed', 'error', 'deferred')}
    except Exception as e:
        row['maint'] = {'err': str(e)}
    row['tmp_after_maint'] = tmpfiles(st)[:5]
    row['term'] = s.term()
    row['tmp_after_stop'] = tmpfiles(st)[:5]
    c = L.check_store(ZBIN, st, W, [led])
    row['check'] = {k: c.get(k) for k in ('open', 'check', 'violations', 'verify_bad')}
    row['tmp_after_reopen'] = tmpfiles(st)[:5]
    row['unsafe'] = bool(c.get('violations')) or bool(c.get('verify_bad')) or c.get('open') != 'ok'
    return row


def loaded_case(name, prefix=(), env=None, workers=16, ops=30):
    work = os.path.join(W, name)
    shutil.rmtree(work, ignore_errors=True)
    os.makedirs(work)
    st = os.path.join(work, 'store')
    s = L.Serve(ZBIN, st, W, extra=['-max-concurrent-uploads', '-1'], prefix=prefix, env=env, log=os.path.join(work, 'serve.log'))
    row = {'case': name, 'up': s.up}
    if not s.up:
        row['msg'] = open(os.path.join(work, 'serve.log'), errors='replace').read()[-300:]
        return row
    pid = s.engine_pid()
    row['baseline'] = proc_stats(pid)
    L.c24(W, 'raw', '-m', 'PUT', '-p', '/f24')
    led = os.path.join(work, 'w.ledger')
    stop = os.path.join(work, 'stop')
    rd = subprocess.Popen([L.F24C, '-endpoint', L.EP, '-ak', s.ak, '-sk', s.sk, 'read', '-b', 'f24', '-ledger', led, '-keys', '32',
                           '-dur', '600s', '-stopfile', stop], stdout=subprocess.PIPE, stderr=subprocess.DEVNULL, text=True)
    peak = {'fds': 0}

    def sampler():
        while not os.path.exists(stop):
            ps = proc_stats(pid)
            if ps:
                peak['fds'] = max(peak['fds'], ps['fds'])
                peak['VmHWM'] = ps.get('VmHWM')
            time.sleep(0.2)
    th = threading.Thread(target=sampler)
    th.start()
    w = L.c24(W, 'work', '-b', 'f24', '-ledger', led, '-seed', '11', '-ops', str(ops), '-keys', '32', '-workers', str(workers), '-mix', MIX,
              timeout=1800)
    open(stop, 'w').close()
    th.join()
    out, _ = rd.communicate(timeout=120)
    row['work'] = (w.stdout.strip().splitlines() or [''])[-1][-240:]
    row['reader'] = (out or '').strip()[-300:]
    row['peak'] = peak
    row['alive_after'] = s.alive()
    if s.alive():
        r = L.c24(W, 'raw', '-m', 'GET', '-p', '/f24', '-q', 'list-type=2')
        row['list_after'] = r.stdout[:40]
        row['after'] = proc_stats(pid)
        row['term'] = s.term()
    else:
        row['exit'] = s.p.returncode
        row['log_tail'] = open(os.path.join(work, 'serve.log'), errors='replace').read()[-400:]
    c = L.check_store(ZBIN, st, W, [led])
    row['check'] = {k: c.get(k) for k in ('open', 'open_msg', 'check', 'violations', 'verify_bad')}
    row['unsafe'] = bool(c.get('violations')) or bool(c.get('verify_bad')) or c.get('open') != 'ok' or '"Bad":0' not in row['reader']
    return row


if __name__ == '__main__':
    os.makedirs(W, exist_ok=True)
    with open(os.path.join(W, 'limits.matrix.jsonl'), 'a') as outf:
        for c in sys.argv[1:]:
            if c == 'aborts':
                r = case_aborts()
            elif c.startswith('nofile-'):
                n = c.split('-')[1]
                r = loaded_case(c, prefix=('prlimit', f'--nofile={n}:{n}', '--'))
            elif c.startswith('as-'):
                m = int(c.split('-')[1])
                r = loaded_case(c, prefix=('prlimit', f'--as={m << 20}:{m << 20}', '--'), workers=8, ops=20)
            elif c.startswith('gomemlimit-'):
                m = c.split('-')[1]
                r = loaded_case(c, env={'GOMEMLIMIT': f'{m}MiB'}, workers=8, ops=20)
            outf.write(json.dumps(r) + '\n')
            outf.flush()
            print(json.dumps(r)[:1500], flush=True)
