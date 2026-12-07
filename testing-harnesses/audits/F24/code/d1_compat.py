#!/usr/bin/env python3
"""Domain 1: mixed-version opens and lazy feature fences.
DF39 (pre-seal, pre-compact) against stores written by DF49, and the reverse,
plus shared readers of both builds racing the first feature raise of a live
DF49 owner."""
import os, sys, shutil, json, subprocess, time, threading
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import lanes as L

NEW = '/home/user/bin/zeros3-df49'
OLD = '/home/user/bin/zeros3-df39'
W = os.environ.get('W', '/home/user/w/d1c')
OUT = os.path.join(W, 'compat.matrix.jsonl')

def row(**kw):
    L.matrix_row(OUT, kw)
    print(json.dumps(kw)[:700], flush=True)

def open_try(zbin, st):
    s = L.Serve(zbin, st, W)
    if s.up:
        s.term()
        return 'opened', ''
    s.wait(10)
    t = open(os.path.join(W, 'serve.log'), errors='replace').read().splitlines()[-1:]
    return 'refused', ' | '.join(x[-300:] for x in t)

def cli(zbin, *a):
    r = subprocess.run([zbin, *a], capture_output=True, text=True, timeout=300)
    return r.returncode, (r.stdout[-200:] + r.stderr[-300:]).strip().replace('\n', ' ')

def fmt(st):
    try:
        f = json.load(open(os.path.join(st, 'FORMAT.json')))
        return {k: f.get(k) for k in ('store_format_version', 'features', 'journal_seal', 'journal_compact', 'manifest_binary')}
    except Exception as e:
        return str(e)

def main():
    os.makedirs(W, exist_ok=True)
    # 1. DF49-written store (features raised) opened by DF39
    st49, led49 = L.prep_base(NEW, W, 'new', 2404, ops=20, nkeys=16, workers=4)
    c = os.path.join(W, 'c1.store'); shutil.rmtree(c, ignore_errors=True); shutil.copytree(st49, c)
    res, msg = open_try(OLD, c)
    rc_v, vmsg = cli(OLD, 'versions', '-store', c, '-bucket', 'f24', '-key', 'k0001', '-json')
    rc_ver, vermsg = cli(OLD, 'verify', '-store', c)
    row(lane='compat', case='df49-store-by-df39', format=fmt(c), open=res, msg=msg, versions_rc=rc_v, versions=vmsg, verify_rc=rc_ver, verify=vermsg,
        after=L.check_store(NEW, c, W, [led49], histkeys=16, deep=True).get('check'))
    # 2. DF49 sealed store opened by DF39
    c = os.path.join(W, 'c2.store'); shutil.rmtree(c, ignore_errors=True); shutil.copytree(st49, c)
    print(cli(NEW, 'journal', 'seal', '-upgrade', '-store', c))
    res, msg = open_try(OLD, c)
    row(lane='compat', case='df49-sealed-by-df39', format=fmt(c), open=res, msg=msg)
    # 3. DF39-created store, written by DF39, then DF49 writes, then DF39 again
    st39, led39 = L.prep_base(OLD, W, 'old', 2405, ops=20, nkeys=16, workers=4)
    c = os.path.join(W, 'c3.store'); shutil.rmtree(c, ignore_errors=True); shutil.copytree(st39, c)
    f0 = fmt(c)
    chk = L.check_store(NEW, c, W, [led39], histkeys=16)
    row(lane='compat', case='df39-store-by-df49', format_before=f0, format_after=fmt(c), open=chk.get('open'), check=chk.get('check'), violations=chk.get('violations'), verify_bad=chk.get('verify_bad'), msg=chk.get('open_msg'))
    s = L.Serve(NEW, c, W)
    led3b = os.path.join(W, 'c3b.ledger')
    if os.path.exists(led3b): os.remove(led3b)
    L.c24(W, 'work', '-b', 'f24', '-ledger', led3b, '-seed', '2406', '-ops', '10', '-keys', '16', '-workers', '4', '-idbase', '500000', '-prior', led39, timeout=600)
    s.term()
    f1 = fmt(c)
    res, msg = open_try(OLD, c)
    r = dict(lane='compat', case='df39-store-written-by-df49-then-df39', format=f1, open=res, msg=msg)
    if res == 'opened':
        chk = L.check_store(OLD, c, W, [led39, led3b], histkeys=16, deep=True)
        r.update(check=chk.get('check'), violations=chk.get('violations'), verify_bad=chk.get('verify_bad'))
    row(**r)
    # 4. shared readers racing the first feature raise of a live DF49 owner
    results = {'df49': {}, 'df39': {}}
    for trial in range(int(os.environ.get('TRIALS', '12'))):
        st = os.path.join(W, f'race{trial}.store'); shutil.rmtree(st, ignore_errors=True)
        s = L.Serve(NEW, st, W)
        L.c24(W, 'mkbucket', '-b', 'f24')
        stop = threading.Event()
        def reader(zbin, tag):
            while not stop.is_set():
                rc, m = cli(zbin, 'versions', '-store', st, '-bucket', 'f24', '-key', 'k0000', '-json')
                key = 'ok' if rc == 0 else m[-140:]
                results[tag][key] = results[tag].get(key, 0) + 1
        th = [threading.Thread(target=reader, args=(NEW, 'df49')), threading.Thread(target=reader, args=(OLD, 'df39'))]
        for t in th: t.start()
        led = os.path.join(W, f'race{trial}.ledger')
        if os.path.exists(led): os.remove(led)
        time.sleep(0.2)
        L.c24(W, 'work', '-b', 'f24', '-ledger', led, '-seed', str(2500 + trial), '-ops', '3', '-keys', '4', '-workers', '2', '-mix', 'small:10,mpu:2')
        time.sleep(0.3)
        stop.set()
        for t in th: t.join()
        s.term()
        chk = L.check_store(NEW, st, W, [led], histkeys=4, deep=False)
        results.setdefault('owner_checks', []).append(chk.get('check_rc'))
        shutil.rmtree(st, ignore_errors=True)
    row(lane='compat', case='shared-readers-race-feature-raise', results=results)

if __name__ == '__main__':
    main()
