#!/usr/bin/env python3
"""Domain 2: online maintenance (gc + repack + history prune) inside a live
serve, cut by f24cut at the k-th maintenance-shaped syscall (unlink, rename,
link, truncate, fallocate) or failed there with an injected errno, while the
f24c workload writes, a reader validates every GET body against the ledger,
and a kicker requests a maintenance pass every 0.4 s. Then recovery open,
oracle check (history may have been pruned) and verify -deep."""
import os, sys, shutil, json, random, subprocess, time, threading
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import lanes as L

ZBIN = os.environ.get('ZBIN', '/home/user/bin/zeros3-df49')
W = os.environ.get('W', '/home/user/w/d2')
CUTSET = 'unlinkat,renameat,renameat2,linkat,ftruncate,fallocate'
MAINT = ['-maintenance', 'all', '-maintenance-interval', '0', '-maintenance-keep-versions', '2']
MIX = 'small:20,medium:12,large:8,mpu:2,copy:6,delete:14,edit:18,text:6'

def session(name, base, bled, k, mode='kill', errno='EIO', seed=1, ops=25, count=False):
    work = os.path.join(W, name); os.makedirs(work, exist_ok=True)
    st = os.path.join(work, 'count.store' if count else f'k{k}.store'); shutil.rmtree(st, ignore_errors=True)
    shutil.copytree(base, st, symlinks=True)
    led = os.path.join(work, 'count.ledger' if count else f'k{k}.ledger')
    if os.path.exists(led): os.remove(led)
    lg = os.path.join(work, 'count.cut' if count else f'k{k}.cut')
    cut = ['-sys', CUTSET, '-log', lg] + ([] if count else ['-at', str(k), '-mode', mode, '-errno', errno])
    s = L.Serve(ZBIN, st, W, extra=MAINT, cut=cut)
    assert s.up, 'serve did not start'
    stop = os.path.join(work, 'stop'); open(stop, 'w').close(); os.remove(stop)
    rd = subprocess.Popen([L.F24C, '-endpoint', L.EP, '-ak', s.ak, '-sk', s.sk, 'read', '-b', 'f24', '-ledger', f'{bled},{led}', '-keys', '24',
                           '-dur', '120s', '-stopfile', stop, '-seed', str(seed)], stdout=subprocess.PIPE, stderr=subprocess.DEVNULL, text=True)
    kicks = {'n': 0, 'ok': 0}
    done = threading.Event()
    def kicker():
        while not done.is_set():
            r = L.c24(W, 'raw', '-m', 'POST', '-p', '/_zeros3/v1/maintenance', timeout=30)
            kicks['n'] += 1
            if r.stdout.startswith('status=2'): kicks['ok'] += 1
            time.sleep(0.4)
    th = threading.Thread(target=kicker); th.start()
    wk = L.c24(W, 'work', '-b', 'f24', '-ledger', led, '-seed', str(seed), '-ops', str(ops), '-keys', '24', '-workers', '4',
               '-idbase', str(3000000 + k * 10000), '-prior', bled, '-mix', MIX, timeout=900)
    # let a final pass run when the server survived
    time.sleep(1.0)
    st_json = os.path.join(work, 'status.json')
    if os.path.exists(st_json): os.remove(st_json)
    L.c24(W, 'raw', '-m', 'GET', '-p', '/_zeros3/v1/maintenance', '-o', st_json, timeout=30)
    done.set(); th.join()
    open(stop, 'w').close()
    out, _ = rd.communicate(timeout=180)
    if s.alive():
        s.term()
    n, acted, fin = L.cutlog_reached(lg)
    try:
        mst = json.load(open(st_json)); passes = mst.get('passes'); last = (mst.get('last') or {})
        last = {kk: last.get(kk) for kk in ('error', 'issues', 'deferred', 'gc', 'repack') if kk in last}
    except Exception:
        passes, last = None, None
    return st, led, {'matches': n, 'reached': L.short(acted, st), 'final': fin, 'kicks': kicks, 'passes': passes,
                     'reader': (out or '').strip()[-400:], 'work': (wk.stdout.strip().splitlines() or [''])[-1][-160:], 'last_pass': json.dumps(last)[:300] if last else None}

def lane(name, mode='kill', errno='EIO', N=30):
    base, bled = L.prep_base(ZBIN, W, 'base', 2410, ops=40, nkeys=24, workers=4, mix=MIX)
    st, led, info = session(name, base, bled, 0, count=True)
    total = info['matches']
    print(f'== {name}: {total} matching syscalls in an uncut session ({info["passes"]} passes, reader {info["reader"][:160]})', flush=True)
    shutil.rmtree(st, ignore_errors=True)
    rnd = random.Random(31)
    ks = sorted(set([1, 2, 3] + [rnd.randint(1, max(1, total)) for _ in range(N)]))
    out = os.path.join(W, name + '.matrix.jsonl')
    for k in ks:
        st, led, info = session(name, base, bled, k, mode=mode, errno=errno, seed=100 + k)
        row = {'lane': name, 'cut': k, 'of': total, 'mode': mode, 'errno': errno if mode == 'errno' else None, **info}
        row.update(L.check_store(ZBIN, st, W, [bled, led], pruned=True, histkeys=24))
        reader_bad = '"Bad":0' not in (info['reader'] or '')
        row['reader_bad'] = reader_bad
        row['bad'] = bool(row.get('violations') or row.get('open') != 'ok' or row.get('verify_bad') or reader_bad)
        L.matrix_row(out, row)
        print(f"  {name} k={k} reached={row['reached']} final={row['final']} passes={row['passes']} open={row.get('open')} viol={row.get('violations')} "
              f"verify_bad={row.get('verify_bad')} reader={'BAD' if reader_bad else 'ok'} {(row.get('open_msg') or '')[:200]}", flush=True)
        if not row['bad']:
            shutil.rmtree(st, ignore_errors=True)

if __name__ == '__main__':
    os.makedirs(W, exist_ok=True)
    which = sys.argv[1]
    N = int(os.environ.get('N', '30'))
    if which == 'online-kill':
        lane('online-kill', N=N)
    elif which.startswith('online-errno-'):
        lane(which, mode='errno', errno=which.split('-')[2], N=N)
