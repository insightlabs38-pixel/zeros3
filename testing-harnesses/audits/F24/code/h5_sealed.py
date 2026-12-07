#!/usr/bin/env python3
"""Holdout H5, sealed-history case: the small H5 base store is below the size at which online maintenance seals
journal history, so the sealed case uses the 10k-object 7D store, which a DF49 online gc pass sealed
(journal_seal: 1,651,262 logical bytes into one history segment, the live log punched). Old readers are checked
against that store's own expected map (every key read and compared by SHA-256), then DF49 reopens the same copy."""
import os, sys, shutil, json
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
os.environ.setdefault('W', '/home/user/w/holdout/h5')
os.environ.setdefault('D3BASE', '19460')
os.environ.setdefault('PORT', '19463')
import lanes as L
import h5_old as H

SRC = '/home/user/w/d7/n10000.store'
MAP = '/home/user/w/d7/n10000.map'
W = H.W


def fill_read(xbin):
    log = os.path.join(W, 'sealed10k-serve.log')
    s = L.Serve(xbin, st, W, log=log)
    if not s.up:
        s.wait(10)
        return {'serve': 'refused', 'serve_msg': H.tail(log)}
    r = L.c24(W, 'fillcheck', '-map', MAP, '-every', '1', '-workers', '16', timeout=900)
    s.term()
    try:
        j = json.loads(r.stdout.strip().splitlines()[-1])
    except (ValueError, IndexError):
        j = {'raw': (r.stdout + r.stderr)[-200:]}
    return {'serve': 'ok', 'fillcheck': j}


for oname, xbin in H.OLD.items():
    st = os.path.join(W, f'sealed10k.{oname}.store')
    shutil.rmtree(st, ignore_errors=True)
    shutil.copytree(SRC, st, symlinks=True)
    row = {'case': 'sealed10k', 'old': oname, 'segments': sorted(os.listdir(os.path.join(st, 'segments')))[:4]}
    row.update(fill_read(xbin))
    cwd = os.path.join(W, 'cwd')
    v = L.run([xbin, 'verify', '-store', st], timeout=900, cwd=cwd)
    row['verify'] = {'rc': v.returncode, 'out': (v.stdout + v.stderr).strip()[-240:]}
    g = L.run([xbin, 'gc', '-store', st], timeout=900, cwd=cwd)
    row['gc_dry'] = {'rc': g.returncode, 'out': (g.stdout + g.stderr).strip()[-240:]}
    if g.returncode == 0:
        ga = L.run([xbin, 'gc', '-store', st, '-apply'], timeout=900, cwd=cwd)
        row['gc_apply'] = {'rc': ga.returncode, 'out': (ga.stdout + ga.stderr).strip()[-240:]}
    after = fill_read(H.NEW)
    vd = L.run([H.NEW, 'verify', '-store', st, '-deep', '-json'], timeout=900, cwd=cwd)
    try:
        vj = json.loads(vd.stdout)
        vbad = (not vj.get('journal_ok')) or vj.get('missing') or vj.get('corrupt') or vj.get('invalid')
    except ValueError:
        vbad = True
    row['df49_after'] = {**after, 'verify_deep_rc': vd.returncode, 'verify_bad': bool(vbad)}
    old_bad = row.get('serve') == 'ok' and (row.get('fillcheck', {}).get('bad') != 0)
    row['old_wrong_answer'] = old_bad
    row['unsafe'] = old_bad or after.get('serve') != 'ok' or after.get('fillcheck', {}).get('bad') != 0 or bool(vbad)
    L.matrix_row(H.OUT, row)
    print(json.dumps(row)[:900], flush=True)
