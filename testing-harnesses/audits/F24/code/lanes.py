#!/usr/bin/env python3
"""F24 fault-lane driver.

Builds disposable stores through real `zeros3 serve` + the f24c signed client
(whose fsynced ledger is the independent oracle), then cuts engine processes at
exact syscall ordinals with f24cut (SIGKILL before syscall k, or an injected
errno), recovers, optionally interrupts recovery a second time, and checks:
  - f24c check against the ledger (current bytes, ranges, LIST, history rows),
  - `zeros3 verify -deep` exit status and verdict,
  - leftovers (tmp/ staging, quarantine) and refusal messages.
Every cut appends one JSON row to the lane's matrix.jsonl. Only PIDs this
driver spawned are ever signalled.
"""
import json, os, random, shutil, signal, subprocess, sys, time, hashlib, glob

BIN = os.environ.get('BIN', '/home/user/bin')
F24C, F24CUT = BIN + '/f24c', BIN + '/f24cut'
PORT = int(os.environ.get('PORT', '19400'))
EP = f'http://127.0.0.1:{PORT}'


def keys(W):
    p = os.path.join(W, '.keys')
    if not os.path.exists(p):
        os.makedirs(W, exist_ok=True)
        with open(p, 'w') as f:
            f.write(f'AK=AKF24{os.urandom(6).hex()}\nSK={os.urandom(20).hex()}\n')
        os.chmod(p, 0o600)
    d = dict(l.strip().split('=', 1) for l in open(p) if '=' in l)
    return d['AK'], d['SK']


def sha_file(p):
    h = hashlib.sha256()
    with open(p, 'rb') as f:
        for b in iter(lambda: f.read(1 << 20), b''):
            h.update(b)
    return h.hexdigest()


def portfree():
    import socket
    s = socket.socket()
    try:
        s.settimeout(0.2)
        return s.connect_ex(('127.0.0.1', PORT)) != 0
    finally:
        s.close()


def waitport(t=30.0):
    end = time.time() + t
    while time.time() < end:
        if not portfree():
            return True
        time.sleep(0.05)
    return False


class Serve:
    """A real `zeros3 serve` on a scratch store, optionally under f24cut."""

    def __init__(self, zbin, store, W, extra=(), cut=None, env=None, log=None, prefix=()):
        self.ak, self.sk = keys(W)
        self.cut = cut is not None
        for _ in range(200):
            if portfree():
                break
            time.sleep(0.05)
        else:
            raise RuntimeError(f'port {PORT} busy (stray process)')
        args = [zbin, 'serve', '-store', store, '-addr', f'127.0.0.1:{PORT}', '-access-key', self.ak,
                '-secret-key', self.sk, '-region', 'us-east-1', *extra]
        if cut is not None:
            args = [F24CUT, *cut, '--', *args]
        args = [*prefix, *args]
        self.log = open(log or os.path.join(W, 'serve.log'), 'ab')
        e = dict(os.environ)
        if env:
            e.update(env)
        self.p = subprocess.Popen(args, stdout=self.log, stderr=self.log, env=e)
        self.up = False
        end = time.time() + 120
        while time.time() < end:
            if not portfree():
                self.up = True
                break
            if self.p.poll() is not None:
                break
            time.sleep(0.03)

    def alive(self):
        return self.p.poll() is None

    def engine_pid(self):
        """The engine's PID: our Popen child, or f24cut's traced child."""
        if not self.cut:
            return self.p.pid
        try:
            for t in os.listdir(f'/proc/{self.p.pid}/task'):
                c = open(f'/proc/{self.p.pid}/task/{t}/children').read().split()
                if c and c[0].isdigit():
                    return int(c[0])
        except OSError:
            pass
        return None

    def _waitfree(self):
        for _ in range(400):
            if portfree():
                return True
            time.sleep(0.05)
        return False

    def term(self, t=30):
        if self.alive():
            ep = self.engine_pid()
            if ep and ep != self.p.pid:
                os.kill(ep, signal.SIGTERM)   # the engine itself; f24cut exits with it
            else:
                self.p.send_signal(signal.SIGTERM)
            try:
                self.p.wait(t)
            except subprocess.TimeoutExpired:
                self.p.kill()
                self.p.wait()
                self._waitfree()
                return 'needed SIGKILL'
        self._waitfree()
        return self.p.returncode

    def kill9(self):
        if self.alive():
            ep = self.engine_pid()
            if ep and ep != self.p.pid:
                os.kill(ep, signal.SIGKILL)
            self.p.kill()
        self.p.wait()
        self._waitfree()
        return self.p.returncode

    def wait(self, t):
        try:
            return self.p.wait(t)
        except subprocess.TimeoutExpired:
            return None


def c24(W, *args, timeout=600, check=False):
    ak, sk = keys(W)
    r = subprocess.run([F24C, '-endpoint', EP, '-ak', ak, '-sk', sk, *args], capture_output=True, text=True, timeout=timeout)
    if check and r.returncode != 0:
        raise RuntimeError(f'f24c {args[0]} rc={r.returncode}: {r.stderr[-400:]} {r.stdout[-400:]}')
    return r


def run(args, timeout=600, **kw):
    return subprocess.run(args, capture_output=True, text=True, timeout=timeout, **kw)


def cutlog_reached(path):
    """Return (count, acted_line, final) from an f24cut log."""
    acted, final, n = None, None, 0
    if not os.path.exists(path):
        return 0, None, None
    for line in open(path, errors='replace'):
        if line.startswith('# exit') or line.startswith('# killed'):
            final = line.strip()[2:]
        elif not line.startswith('#'):
            n += 1
            if '<==' in line:
                acted = line.strip()
    return n, acted, final


def short(p, store):
    return p.replace(store + '/', '').replace(store, '<store>') if p else p


def leftovers(store):
    out = {}
    for d in ('tmp', 'journal/quarantine'):
        p = os.path.join(store, d)
        if os.path.isdir(p):
            n = sum(len(fs) for _, _, fs in os.walk(p))
            if n:
                out[d] = n
    return out


def check_store(zbin, store, W, ledgers, pruned=False, histkeys=1000000, deep=True, serve_extra=()):
    """Open the store with a normal serve, run the ledger oracle, stop, verify -deep."""
    res = {}
    s = Serve(zbin, store, W, extra=serve_extra)
    if not s.up:
        rc = s.wait(5)
        res['open'] = 'refused' if rc is not None else 'no-listen'
        tail = open(os.path.join(W, 'serve.log'), errors='replace').read().splitlines()[-3:]
        res['open_msg'] = ' | '.join(t[-200:] for t in tail)
        if s.alive():
            s.kill9()
        return res
    res['open'] = 'ok'
    args = ['check', '-ledger', ','.join(ledgers), '-ranges', '1', '-zbin', zbin, '-store', store, '-histkeys', str(histkeys), '-out', os.path.join(W, 'check.json')]
    if pruned:
        args.append('-pruned')
    r = c24(W, *args)
    res['check_rc'] = r.returncode
    res['check'] = r.stdout.strip().splitlines()[-1] if r.stdout.strip() else r.stderr[-300:]
    try:
        cj = json.load(open(os.path.join(W, 'check.json')))
        kinds = {}
        for v in cj['violations']:
            kinds[v['kind']] = kinds.get(v['kind'], 0) + 1
        res['violations'] = kinds
        res['viol_sample'] = cj['violations'][:3]
    except Exception as e:
        res['violations'] = {'check_json': str(e)}
    res['term'] = s.term()
    if deep:
        v = run([zbin, 'verify', '-store', store, '-deep', '-json'], timeout=900)
        res['verify_rc'] = v.returncode
        try:
            vj = json.loads(v.stdout)
            res['verify'] = {k: vj.get(k) for k in ('journal_ok', 'missing', 'corrupt', 'invalid', 'unreachable_manifests', 'unreachable_chunks')}
            if vj.get('issues'):
                res['verify']['issues'] = [str(i)[:160] for i in vj['issues'][:4]]
            bad = (not vj.get('journal_ok')) or vj.get('missing') or vj.get('corrupt') or vj.get('invalid')
            res['verify_bad'] = bool(bad)
        except Exception:
            res['verify'] = (v.stdout + v.stderr)[-300:]
    res['leftovers'] = leftovers(store)
    return res


def prep_base(zbin, W, name, seed, ops=40, nkeys=24, workers=4, mix=None, extra=(), after=None):
    """Create a churned base store with its ledger; stop cleanly; return (store, ledger)."""
    base = os.path.join(W, name)
    store, led = base + '.store', base + '.ledger'
    if os.path.exists(store) and os.path.exists(led + '.done'):
        return store, led
    shutil.rmtree(store, ignore_errors=True)
    if os.path.exists(led):
        os.remove(led)
    s = Serve(zbin, store, W, extra=extra)
    assert s.up, 'base serve did not start'
    c24(W, 'mkbucket', '-b', 'f24', check=True)
    args = ['work', '-b', 'f24', '-ledger', led, '-seed', str(seed), '-ops', str(ops), '-keys', str(nkeys), '-workers', str(workers)]
    if mix:
        args += ['-mix', mix]
    c24(W, *args, check=True)
    if after:
        after(W, store)
    s.term()
    open(led + '.done', 'w').write('ok\n')
    return store, led


def matrix_row(out, row):
    with open(out, 'a') as f:
        f.write(json.dumps(row, sort_keys=True) + '\n')


def cli_sweep(zbin, W, lane, base_store, ledger, cmd, sys_set, path_filter=None, ks=None, second=None,
              pruned=False, out=None, mode='kill', errno='EIO', rerun=True, histkeys=24, tag=''):
    """Cut `zeros3 <cmd>` at each matching syscall k; recover; check.

    second: if set, after the first cut rerun the command cut again at this
    ordinal (int, or 'mid' for half the remaining matches) before recovery.
    rerun: after the cut(s), run the command once more to completion (the
    operator's retry) before the final check.
    """
    out = out or os.path.join(W, lane + '.matrix.jsonl')
    work = os.path.join(W, lane)
    os.makedirs(work, exist_ok=True)
    # count run
    cs = os.path.join(work, 'count.store')
    shutil.rmtree(cs, ignore_errors=True)
    shutil.copytree(base_store, cs, symlinks=True)
    cl = os.path.join(work, 'count.log')
    pf = ['-path', path_filter] if path_filter else []
    r = run([F24CUT, '-sys', sys_set, *pf, '-log', cl, '--', zbin, *[a.replace('{S}', cs) for a in cmd]])
    total, _, final = cutlog_reached(cl)
    count_lines = [l.rstrip('\n') for l in open(cl) if not l.startswith('#')]
    if ks is None:
        ks = list(range(1, total + 1))
    rows = []
    for k in ks:
        st = os.path.join(work, f'k{k}.store')
        shutil.rmtree(st, ignore_errors=True)
        shutil.copytree(base_store, st, symlinks=True)
        lg = os.path.join(work, f'k{k}.cut')
        r1 = run([F24CUT, '-sys', sys_set, *pf, '-at', str(k), '-mode', mode, '-errno', errno, '-log', lg, '--', zbin, *[a.replace('{S}', st) for a in cmd]])
        n, acted, fin = cutlog_reached(lg)
        row = {'lane': lane, 'engine': os.path.basename(zbin), 'op': ' '.join(cmd).replace('{S}', '<store>'), 'cut': k, 'of': total,
               'mode': mode, 'errno': errno if mode == 'errno' else None, 'reached': short(acted, st), 'final': fin,
               'rc1': r1.returncode, 'msg1': (r1.stderr.strip().splitlines() or [''])[-1][-200:], 'tag': tag}
        if second is not None and acted:
            k2 = second if isinstance(second, int) else max(1, total // 2)
            lg2 = os.path.join(work, f'k{k}.cut2')
            r2 = run([F24CUT, '-sys', sys_set, *pf, '-at', str(k2), '-mode', 'kill', '-log', lg2, '--', zbin, *[a.replace('{S}', st) for a in cmd]])
            _, acted2, fin2 = cutlog_reached(lg2)
            row.update({'cut2': k2, 'reached2': short(acted2, st), 'final2': fin2, 'rc2': r2.returncode,
                        'msg2': (r2.stderr.strip().splitlines() or [''])[-1][-200:]})
        row.update(check_store(zbin, st, W, [ledger], pruned=pruned, histkeys=histkeys))
        if rerun and row.get('open') == 'ok':
            r3 = run([zbin, *[a.replace('{S}', st) for a in cmd]])
            row['rerun_rc'] = r3.returncode
            row['rerun_msg'] = (r3.stderr.strip().splitlines() or [''])[-1][-200:]
            after = check_store(zbin, st, W, [ledger], pruned=pruned, histkeys=histkeys)
            row['after_rerun'] = {k: after.get(k) for k in ('open', 'open_msg', 'check_rc', 'violations', 'verify_rc', 'verify_bad', 'leftovers')}
        ar = row.get('after_rerun') or {}
        bad = row.get('violations') or row.get('open') != 'ok' or row.get('verify_rc', 0) != 0 or row.get('verify_bad') or ar.get('violations') or ar.get('verify_bad') or (ar and ar.get('open') != 'ok')
        row['bad'] = bool(bad)
        if bad:
            print('  CUT', k, short(acted, st), 'open', row.get('open'), row.get('violations'), 'verify', row.get('verify_rc'), row.get('open_msg', '')[:160], 'after', ar, flush=True)
        else:
            shutil.rmtree(st, ignore_errors=True)
        matrix_row(out, row)
        rows.append(row)
    return total, count_lines, rows


if __name__ == '__main__':
    print('library; see lane scripts')
