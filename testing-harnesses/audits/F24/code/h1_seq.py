#!/usr/bin/env python3
"""Holdout H1: multiple sequential recovery interruptions (frozen in HOLDOUT.md).

A served workload is SIGKILLed before the k1-th barrier syscall; the recovery open is then SIGKILLed before its
k2-th syscall of the all set, the next recovery open before its k3-th, and finally a clean open runs the ledger
oracle and verify -deep. If an open refuses, the documented salvage path is applied and the oracle runs on the
salvaged store (refusal is allowed; losing an acknowledged write is not)."""
import os, sys, shutil, json
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
os.environ.setdefault('PORT', '19450')
import lanes as L

ZBIN = os.environ.get('ZBIN', '/home/user/bin/zeros3-df49')
W = os.environ.get('W', '/home/user/w/holdout/h1')
SETS = {
    'barrier': 'fsync,fdatasync,renameat,renameat2,unlinkat,linkat,fallocate,ftruncate,mkdirat',
    'all': 'fsync,fdatasync,renameat,renameat2,unlinkat,linkat,fallocate,ftruncate,mkdirat,pwrite64,write,openat',
}


def open_cut(st, k, env, tag):
    lg = os.path.join(W, f'{tag}.cut')
    if os.path.exists(lg):
        os.remove(lg)
    s = L.Serve(ZBIN, st, W, cut=['-sys', SETS['all'], '-at', str(k), '-mode', 'kill', '-log', lg], env=env)
    if s.up:
        s.term()
        up = True
    else:
        s.wait(30)
        up = False
    n, acted, fin = L.cutlog_reached(lg)
    return {'k': k, 'up': up, 'reached': L.short(acted, st), 'final': fin, 'matches': n}


def one(base, led0, k1, k2, k3, env, tag):
    st = os.path.join(W, f'{tag}.store')
    shutil.rmtree(st, ignore_errors=True)
    shutil.copytree(base, st, symlinks=True)
    led = os.path.join(W, f'{tag}.ledger')
    if os.path.exists(led):
        os.remove(led)
    lg = os.path.join(W, f'{tag}.cut1')
    s = L.Serve(ZBIN, st, W, cut=['-sys', SETS['barrier'], '-at', str(k1), '-mode', 'kill', '-log', lg], env=env)
    row = {'case': tag, 'k1': k1, 'k2': k2, 'k3': k3, 'env': env or {}}
    r = L.c24(W, 'work', '-b', 'f24', '-ledger', led, '-seed', str(2401 + k1), '-ops', '12', '-keys', '24', '-workers', '4',
              '-idbase', str(2000000 + k1 * 10000), '-prior', led0, timeout=900)
    if s.alive():
        row['term1'] = s.term()
    _, acted, fin = L.cutlog_reached(lg)
    row['cut1'] = {'reached': L.short(acted, st), 'final': fin}
    row['cut2'] = open_cut(st, k2, env, tag + '.c2')
    row['cut3'] = open_cut(st, k3, env, tag + '.c3')
    ledgers = [led0] + ([led] if os.path.exists(led) else [])
    res = L.check_store(ZBIN, st, W, ledgers, histkeys=24)
    if res.get('open') != 'ok':
        row['refused'] = res
        sv = L.run([ZBIN, 'journal', 'salvage', '-store', st, '-i-understand-data-loss'], timeout=300)
        row['salvage'] = {'rc': sv.returncode, 'out': (sv.stdout + sv.stderr)[-300:]}
        res = L.check_store(ZBIN, st, W, ledgers, histkeys=24)
    row.update(res)
    try:
        cj = json.load(open(os.path.join(W, 'check.json')))
        row['acked'], row['unknown'] = cj.get('acked'), cj.get('unknown')
    except (OSError, ValueError):
        pass
    viol = res.get('violations') or {}
    row['unsafe'] = bool(viol) or res.get('open') != 'ok' or bool(res.get('verify_bad'))
    if not row['unsafe']:
        shutil.rmtree(st, ignore_errors=True)
    L.matrix_row(os.path.join(W, 'h1.matrix.jsonl'), row)
    print(f"{tag}: cut1={row['cut1']['reached']} c2={row['cut2']['reached']} up={row['cut2']['up']} c3={row['cut3']['reached']} "
          f"up={row['cut3']['up']} open={res.get('open')} viol={viol} verify_bad={res.get('verify_bad')} refused={'refused' in row} unsafe={row['unsafe']}", flush=True)


if __name__ == '__main__':
    os.makedirs(W, exist_ok=True)
    base, led0 = L.prep_base(ZBIN, W, 'base', seed=2401, ops=40, nkeys=24)
    for k1 in (5, 17, 31):
        for k2, k3 in ((1, 1), (2, 1), (3, 2), (5, 3)):
            one(base, led0, k1, k2, k3, None, f'lazy-k{k1}-{k2}-{k3}')
    for k1 in (5, 31):
        one(base, led0, k1, 2, 1, {'ZEROS3_JOURNAL_WATERMARK': 'sync'}, f'sync-k{k1}-2-1')
