#!/usr/bin/env python3
"""Holdout H2: failure after remote success, before the local commit (frozen in HOLDOUT.md).

For `remote offload` and `remote backup create`: an uncut traced run over
write,writev,fsync,fdatasync,renameat,renameat2 (no path filter) gives the global order; the fault points are the
first three local syscalls (not a socket, pipe or terminal) after the last socket write. Each is a SIGKILL; then
the Domain 3 lane's resume (rerun) and post checks (status, collect -grace 0s, oracle, restore or recall)."""
import os, sys, json
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
os.environ.setdefault('W', '/home/user/w/holdout/h2')
os.environ.setdefault('D3BASE', '19470')
os.environ.setdefault('PORT', '19473')
import lanes as L
import d3_remote as D

SET = 'write,writev,fsync,fdatasync,renameat,renameat2'


def points(name, base, cmd, pre, takeover):
    D.fresh(base, takeover)
    if pre:
        pre()
    lg = os.path.join(D.W, f'{name}.trace.cut')
    if os.path.exists(lg):
        os.remove(lg)
    r = D.z(*cmd(), cut=['-sys', SET, '-log', lg])
    rows = []
    for line in open(lg, errors='replace'):
        if line.startswith('#'):
            continue
        p = line.rstrip('\n').split('\t')
        if len(p) >= 4:
            rows.append((int(p[0]), p[2], p[3]))
    last_sock = max((i for i, (_, _, path) in enumerate(rows) if path.startswith('socket:')), default=-1)
    local = [k for k, sc, path in rows[last_sock + 1:] if not path.startswith(('socket:', 'pipe:', '/dev/'))][:3]
    info = {'trace_rc': r.returncode, 'matches': len(rows), 'socket_writes': sum(1 for x in rows if x[2].startswith('socket:')),
            'last_socket_k': rows[last_sock][0] if last_sock >= 0 else None, 'points': local,
            'point_syscalls': [f'{sc} {L.short(path, D.STORE)}' for k, sc, path in rows if k in local]}
    print(f'== {name}: {json.dumps(info)}', flush=True)
    return info


if __name__ == '__main__':
    os.makedirs(D.W, exist_ok=True)
    D.setup()
    out = os.path.join(D.W, 'h2.points.jsonl')
    for nm in ('offload', 'bkcreate'):
        base, cmd, resume, post, pre, tk = D.LANES[nm]
        info = points(nm, base, cmd, pre, tk)
        with open(out, 'a') as f:
            f.write(json.dumps({'lane': nm, **info}) + '\n')
        D.lane(f'h2-{nm}', base, cmd, SET, '', ks=info['points'], resume=resume, post=post, pre=pre, takeover=tk)
    D.stop_all()
