#!/usr/bin/env python3
"""H3(b) re-check of the end-of-run restores. In the run, backups 4-18 refused to restore because the scratch disk of
the audit host had filled up (the engine refused up front: 'would leave ... free, under the floor 268435456: no space
left on device'), which tests the host, not the property. After freeing scratch space, every backup artifact from
that run is verified and restored again against the same endpoint state, with the same oracle: the base ledger plus
every h3x object o0000..o<idx> (bodies are deterministic: Random(i).randbytes(3000+i), all 19 PUTs were acknowledged)."""
import os, sys, json, shutil, random, hashlib
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
os.environ.setdefault('W', '/home/user/w/holdout/h3')
os.environ.setdefault('D3BASE', '19480')
os.environ.setdefault('PORT', '19483')
import lanes as L
import d3_remote as D
W = D.W
row = [json.loads(l) for l in open(os.path.join(W, 'h3.matrix.jsonl'))][-1]
released = {b['idx'] for b in row['per_backup'] if b['released']}
D.start_remote()
out = []
for b in row['per_backup']:
    i = b['idx']
    dest = os.path.join(W, f'bk{i:04d}')
    v = D.z('remote', 'backup', 'verify', '-artifact', dest)
    res = D.restore_check(dest, f'h3b-{i}')
    exact = None
    if res['rc'] == 0:
        rs = os.path.join(W, f'rs-h3b-{i}')
        sv = L.Serve(D.ZBIN, rs, W, env=D.ENV)
        exact = True
        for j in range(i + 1):
            p = os.path.join(W, 'get.bin')
            if os.path.exists(p):
                os.remove(p)
            L.c24(W, 'raw', '-m', 'GET', '-p', f'/h3x/o{j:04d}', '-o', p)
            want = hashlib.sha256(random.Random(j).randbytes(3000 + j)).hexdigest()
            if not os.path.exists(p) or hashlib.sha256(open(p, 'rb').read()).hexdigest() != want:
                exact = False
        sv.term()
        shutil.rmtree(rs, ignore_errors=True)
    bad = (res['rc'] == 0 and (D.bad_oracle(res.get('oracle', {})) or exact is False)) or (i not in released and (res['rc'] != 0 or v.returncode != 0))
    r = {'idx': i, 'released': i in released, 'verify_rc': v.returncode, 'restore_rc': res['rc'], 'restore_out': res['out'][-100:],
         'oracle_bad': D.bad_oracle(res.get('oracle', {})) if res['rc'] == 0 else None, 'h3x_exact': exact, 'unsafe': bad}
    out.append(r)
    print(json.dumps(r)[:300], flush=True)
D.stop_all()
L.matrix_row(os.path.join(W, 'h3.matrix.jsonl'), {'case': 'b-remote-recheck', 'reason': 'scratch disk full during the first end-of-run check',
                                                  'per_backup': out, 'unsafe': any(r['unsafe'] for r in out)})
