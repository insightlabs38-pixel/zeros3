#!/usr/bin/env python3
"""Domain 1 serve lanes: a real `zeros3 serve` runs the f24c workload while
f24cut SIGKILLs it before the k-th durability syscall in global order (or
injects an errno there and lets it continue). The store is then reopened
(optionally with its recovery open cut a second time) and checked against the
client's ledger: every acked op must be visible, unknown ops may or may not
be, refused ops never; LIST/GET/range/history agree; verify -deep clean."""
import os, sys, shutil, json, random, time
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import lanes as L

ZBIN = os.environ.get('ZBIN', '/home/user/bin/zeros3-df49')
W = os.environ.get('W', '/home/user/w/d1s')
SETS = {
    'barrier': 'fsync,fdatasync,renameat,renameat2,unlinkat,linkat,fallocate,ftruncate,mkdirat',
    'all': 'fsync,fdatasync,renameat,renameat2,unlinkat,linkat,fallocate,ftruncate,mkdirat,pwrite64,write,openat',
    'fsync': 'fsync,fdatasync',
}

def one(name, base, led0, k, sysset, mode='kill', errno='EIO', seed=1, ops=12, workers=4, nkeys=24, second=None,
        env=None, mix=None, pathf=None, extra=()):
    work = os.path.join(W, name)
    os.makedirs(work, exist_ok=True)
    st = os.path.join(work, f'k{k}.store')
    shutil.rmtree(st, ignore_errors=True)
    if base:
        shutil.copytree(base, st, symlinks=True)
    led = os.path.join(work, f'k{k}.ledger')
    if os.path.exists(led):
        os.remove(led)
    lg = os.path.join(work, f'k{k}.cut')
    cut = ['-sys', SETS[sysset], '-at', str(k), '-mode', mode, '-errno', errno, '-log', lg]
    if pathf:
        cut += ['-path', pathf]
    s = L.Serve(ZBIN, st, W, extra=extra, cut=cut, env=env)
    row = {'lane': name, 'engine': os.path.basename(ZBIN), 'cut': k, 'set': sysset, 'mode': mode,
           'errno': errno if mode == 'errno' else None, 'seed': seed, 'env': env or {}}
    if not s.up:
        rc = s.wait(10)
        n, acted, fin = L.cutlog_reached(lg)
        row.update({'phase': 'startup', 'reached': L.short(acted, st), 'final': fin, 'rc1': rc})
    else:
        if not base:
            L.c24(W, 'mkbucket', '-b', 'f24')
        args = ['work', '-b', 'f24', '-ledger', led, '-seed', str(seed), '-ops', str(ops), '-keys', str(nkeys),
                '-workers', str(workers), '-idbase', str(1000000 + k * 10000)]
        if led0:
            args += ['-prior', led0]
        if mix:
            args += ['-mix', mix]
        r = L.c24(W, *args, timeout=900)
        row['work_rc'] = r.returncode
        row['work'] = (r.stdout.strip().splitlines() or [''])[-1][-200:]
        if s.alive():
            row['term'] = s.term()
        rc = s.p.returncode
        n, acted, fin = L.cutlog_reached(lg)
        row.update({'phase': 'workload', 'reached': L.short(acted, st), 'final': fin, 'rc1': rc, 'matches': n})
    if second is not None and row.get('final', '') and 'killed' in str(row.get('final')):
        lg2 = os.path.join(work, f'k{k}.cut2')
        s2 = L.Serve(ZBIN, st, W, cut=['-sys', SETS['all'], '-at', str(second), '-mode', 'kill', '-log', lg2], env=env)
        if s2.alive():
            if s2.up:
                s2.term()
            else:
                s2.wait(20)
        _, acted2, fin2 = L.cutlog_reached(lg2)
        row.update({'cut2': second, 'reached2': L.short(acted2, st), 'final2': fin2})
    ledgers = ([led0] if led0 else []) + ([led] if os.path.exists(led) else [])
    row.update(L.check_store(ZBIN, st, W, ledgers, histkeys=nkeys))
    if os.path.exists(os.path.join(W, 'check.json')):
        cj = json.load(open(os.path.join(W, 'check.json')))
        row['acked'], row['unknown'], row['refused'] = cj.get('acked'), cj.get('unknown'), cj.get('refused')
    bad = row.get('violations') or row.get('open') != 'ok' or row.get('verify_rc', 0) != 0 or row.get('verify_bad')
    row['bad'] = bool(bad)
    if not bad:
        shutil.rmtree(st, ignore_errors=True)
    L.matrix_row(os.path.join(W, name + '.matrix.jsonl'), row)
    print(f"  {name} k={k} reached={row.get('reached')} final={row.get('final')} acked={row.get('acked')} unk={row.get('unknown')} "
          f"open={row.get('open')} viol={row.get('violations')} verify_bad={row.get('verify_bad')} {row.get('open_msg','')[:200]}", flush=True)
    return row

def count(name, base, sysset, seed=1, ops=12, workers=4, nkeys=24, mix=None, env=None, extra=()):
    """Count matching syscalls over startup + workload + clean close (no cut)."""
    work = os.path.join(W, name)
    os.makedirs(work, exist_ok=True)
    st = os.path.join(work, 'count.store')
    shutil.rmtree(st, ignore_errors=True)
    if base:
        shutil.copytree(base, st, symlinks=True)
    lg = os.path.join(work, 'count.cut')
    s = L.Serve(ZBIN, st, W, extra=extra, cut=['-sys', SETS[sysset], '-log', lg], env=env)
    assert s.up
    if not base:
        L.c24(W, 'mkbucket', '-b', 'f24')
    led = os.path.join(work, 'count.ledger')
    if os.path.exists(led):
        os.remove(led)
    args = ['work', '-b', 'f24', '-ledger', led, '-seed', str(seed), '-ops', str(ops), '-keys', str(nkeys), '-workers', str(workers)]
    if base:
        args += ['-prior', os.path.join(W, 'base.ledger')]
    if mix:
        args += ['-mix', mix]
    L.c24(W, *args, timeout=900)
    s.term()
    n, _, _ = L.cutlog_reached(lg)
    shutil.copy(lg, os.path.join(W, name + '.sequence.txt'))
    shutil.rmtree(st, ignore_errors=True)
    return n

if __name__ == '__main__':
    os.makedirs(W, exist_ok=True)
    which = sys.argv[1]
    N = int(os.environ.get('N', '60'))
    base, led0 = L.prep_base(ZBIN, W, 'base', 2402, ops=30, nkeys=24, workers=4)
    rnd = random.Random(int(os.environ.get('RSEED', '24')))
    if which in ('kill-all', 'kill-barrier', 'kill-fresh'):
        sysset = 'barrier' if which == 'kill-barrier' else 'all'
        b = None if which == 'kill-fresh' else base
        l0 = None if which == 'kill-fresh' else led0
        total = count(which, b, sysset)
        print(f'== {which}: ~{total} matches in an uncut run; sampling {N}', flush=True)
        ks = sorted(set([1, 2, 3, 5, 8] + [rnd.randint(1, total) for _ in range(N)]))
        for k in ks:
            one(which, b, l0, k, sysset, seed=1000 + k)
    elif which in ('kill-second',):
        total = count(which, base, 'all')
        ks = sorted(set(rnd.randint(1, total) for _ in range(N)))
        for k in ks:
            one(which, base, led0, k, 'all', seed=2000 + k, second=rnd.randint(1, 40))
    elif which.startswith('errno-'):
        _, en, sysset = which.split('-')  # errno-EIO-fsync
        total = count(which, base, sysset)
        ks = sorted(set([1, 2, 3] + [rnd.randint(1, total) for _ in range(N)]))
        for k in ks:
            one(which, base, led0, k, sysset, mode='errno', errno=en, seed=3000 + k)
    elif which == 'kill-sync-wm':
        env = {'ZEROS3_JOURNAL_WATERMARK': 'sync'}
        total = count(which, base, 'all', env=env)
        ks = sorted(set(rnd.randint(1, total) for _ in range(N)))
        for k in ks:
            one(which, base, led0, k, 'all', seed=4000 + k, env=env)
    elif which == 'kill-off-wm':
        env = {'ZEROS3_JOURNAL_WATERMARK': 'off'}
        total = count(which, base, 'all', env=env)
        ks = sorted(set(rnd.randint(1, total) for _ in range(N)))
        for k in ks:
            one(which, base, led0, k, 'all', seed=5000 + k, env=env)
