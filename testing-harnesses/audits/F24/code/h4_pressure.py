#!/usr/bin/env python3
"""Holdout H4: disk pressure plus remote failure (frozen in HOLDOUT.md). Run through h4.sh, which gives this process
tree a private tmpfs at $MNT; the host disk is never filled.

The offloaded Domain 3 store is copied sparse onto the tmpfs (W/store is a symlink to it; the copy takes over the
repository). The store is filled through S3 PUTs into bucket h4fill until 507, then a filler file outside the store
takes the filesystem to zero free bytes. `remote recall` then runs under each injected endpoint fault (503,
drop-after, truncate) and with no fault, each followed by the ledger oracle (every key read through the remote
bodies) and the fill map check. Then space is freed (filler removed, fill objects deleted, gc), recall runs again
and everything is read back. Finally the reverse: the store is filled again and `remote offload` runs with
drop-after on PUTs; space is freed, offload reruns, collect -grace 0s, and the oracle runs."""
import os, sys, json, shutil, subprocess, time
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
os.environ.setdefault('W', '/home/user/w/holdout/h4')
os.environ.setdefault('D3BASE', '19490')
os.environ.setdefault('PORT', '19493')
import lanes as L
import d3_remote as D

W = D.W
MNT = os.environ['MNT']
TAG = os.environ.get('H4TAG', 'm64')
OUT = os.path.join(W, 'h4.matrix.jsonl')
FILLMAP = os.path.join(W, f'{TAG}.fill.map')
FAULTS = {
    's503': [{'method': 'GET', 'every': 3, 'action': 'status:503'}],
    'drop-after': [{'method': 'GET', 'every': 4, 'action': 'drop-after'}],
    'truncate': [{'method': 'GET', 'every': 4, 'action': 'truncate:1000'}],
    'none': [],
}


def fs():
    s = os.statvfs(MNT)
    return {'free': s.f_bavail * s.f_frsize, 'size': s.f_blocks * s.f_frsize}


def local_state():
    p = os.path.join(MNT, 'store', 'tiers', 'cold', 'packs')
    names = os.listdir(p) if os.path.isdir(p) else []
    tmpn = 0
    for d in ('tmp', 'tiers/cold/tmp'):
        q = os.path.join(MNT, 'store', d)
        tmpn += len(os.listdir(q)) if os.path.isdir(q) else 0
    return {'sidecars': sum(n.endswith('.remote') for n in names), 'retired': sum(n.endswith('.remote-retired') for n in names),
            'packs': sum(n.endswith('.pack') for n in names), 'tmp_files': tmpn, 'fs': fs()}


def fill_to_full(filler):
    s = L.Serve(D.ZBIN, D.STORE, W, env=D.ENV, log=os.path.join(W, f'{TAG}.fill.log'))
    L.c24(W, 'mkbucket', '-b', 'h4fill')
    start = sum(1 for _ in open(FILLMAP)) if os.path.exists(FILLMAP) else 0
    r = L.c24(W, 'fill', '-b', 'h4fill', '-n', '4000', '-start', str(100000 + start * 7), '-size', '65536', '-workers', '4',
              '-prefix', 'h4/', '-out', FILLMAP, timeout=900)
    s.term()
    with open(filler, 'wb') as f:
        try:
            while True:
                f.write(b'\0' * (1 << 20))
                f.flush()
        except OSError:
            pass
    try:
        with open(filler, 'ab') as f:
            while True:
                f.write(b'\0' * 4096)
                f.flush()
    except OSError:
        pass
    return {'fill': r.stdout.strip()[-80:], 'fs': fs()}


def oracle_all():
    o = D.oracle(D.STORE, [D.LED])
    s = L.Serve(D.ZBIN, D.STORE, W, env=D.ENV, log=os.path.join(W, f'{TAG}.check.log'))
    fc = L.c24(W, 'fillcheck', '-b', 'h4fill', '-map', FILLMAP, '-every', '1', '-workers', '8', timeout=900) if os.path.exists(FILLMAP) else None
    s.term()
    o['fillcheck'] = fc.stdout.strip()[-120:] if fc else None
    return o


def bad(o):
    return D.bad_oracle(o) or (o.get('fillcheck') is not None and '"bad":0' not in o['fillcheck'])


def row(name, **kw):
    r = {'case': f'{TAG}-{name}', **kw}
    L.matrix_row(OUT, r)
    print(json.dumps(r)[:900], flush=True)


def delete_fill():
    s = L.Serve(D.ZBIN, D.STORE, W, env=D.ENV, log=os.path.join(W, f'{TAG}.del.log'))
    n = 0
    for line in open(FILLMAP):
        k = line.split()[0]
        r = L.c24(W, 'raw', '-m', 'DELETE', '-p', f'/h4fill/{k}')
        n += r.stdout.startswith('status=204')
    s.term()
    # a DELETE keeps the old version as history: prune the fill bucket's history so gc can free its packs
    pr = D.z('versions', 'prune', '-store', D.STORE, '-bucket', 'h4fill', '-keep-last', '0', '-apply')
    g = D.z('gc', '-store', D.STORE, '-apply')
    return {'deleted': n, 'prune_rc': pr.returncode, 'gc_rc': g.returncode, 'fs': fs()}


if __name__ == '__main__':
    D.setup()
    for d in (os.path.join(MNT, 'store'),):
        shutil.rmtree(d, ignore_errors=True)
    subprocess.run(['cp', '-a', '--sparse=always', os.path.join(W, 'store.off') + '/.', os.path.join(MNT, 'store')], check=True) \
        if os.path.isdir(os.path.join(MNT, 'store')) else subprocess.run(['cp', '-a', '--sparse=always', os.path.join(W, 'store.off'), os.path.join(MNT, 'store')], check=True)
    if os.path.lexists(D.STORE):
        if os.path.islink(D.STORE):
            os.remove(D.STORE)
        else:
            shutil.rmtree(D.STORE)
    os.symlink(os.path.join(MNT, 'store'), D.STORE)
    shutil.rmtree(os.path.join(W, 'backend'), ignore_errors=True)
    shutil.copytree(os.path.join(W, 'backend.off'), os.path.join(W, 'backend'), symlinks=True)
    if os.path.exists(FILLMAP):
        os.remove(FILLMAP)
    D.start_remote()
    t = D.z('remote', 'manage', '-store', D.STORE, '-takeover', '-previous-owner-stopped', '-apply')
    filler = os.path.join(MNT, 'filler.bin')
    f0 = fill_to_full(filler)
    row('full', takeover_rc=t.returncode, takeover_out=(t.stdout + t.stderr)[-300:], status=D.status(), start=f0, state=local_state())
    for nm, rules in FAULTS.items():
        D.setnet(f'h4-{nm}', rules)
        r = D.z('remote', 'recall', '-store', D.STORE, '-apply', '-json')
        D.setnet('idle')
        st = local_state()
        o = oracle_all()
        row(f'recall-full-{nm}', rc=r.returncode, out=(r.stdout + r.stderr)[-260:], state=st, oracle=o, unsafe=bad(o))
    os.remove(filler)
    dl = delete_fill()
    os.remove(FILLMAP)
    r = D.z('remote', 'recall', '-store', D.STORE, '-apply', '-json')
    st = local_state()
    g = D.z('gc', '-store', D.STORE, '-apply')
    o = oracle_all()
    row('recall-after-free', freed=dl, rc=r.returncode, out=(r.stdout + r.stderr)[-260:], state=st, gc_rc=g.returncode,
        state_after_gc=local_state(), oracle=o, unsafe=bad(o))
    # reverse: offload from a full store with drop-after on PUT
    f1 = fill_to_full(filler)
    D.setnet('h4-offload-drop', [{'method': 'PUT', 'every': int(os.environ.get('H4_PUT_EVERY', '2')), 'action': 'drop-after'}])
    r1 = D.z('remote', 'offload', '-store', D.STORE, '-apply', '-json')
    D.setnet('idle')
    s1 = local_state()
    os.remove(filler)
    r2 = D.z('remote', 'offload', '-store', D.STORE, '-apply', '-json')
    c = D.collect('0s')
    o = oracle_all()
    row('offload-full-drop-after', start=f1, rc=r1.returncode, out=(r1.stdout + r1.stderr)[-260:], state=s1, rerun_rc=r2.returncode,
        rerun_out=(r2.stdout + r2.stderr)[-200:], collect=c, status=D.status(), orphans=D.orphans(), state_after=local_state(), oracle=o, unsafe=bad(o))
    D.stop_all()
