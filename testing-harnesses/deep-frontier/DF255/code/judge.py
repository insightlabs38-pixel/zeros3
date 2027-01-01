#!/usr/bin/env python3
"""DF255 judge: the released command alone, a second zeros3 server as the remote, numpy float64 brute force as the truth.
judge.py BIN LABDIR QUERIES(.query of conv.py) METRIC WORK   LABDIR: a store that the lab made (store/, remote/, lab.json)."""
import json, os, shutil, struct, subprocess, sys, time
import numpy as np
BIN, LAB, QF, METRIC, WORK = sys.argv[1:6]
env = dict(os.environ, ZEROS3_REMOTE_ACCESS_KEY_ID='AKIADF22REMOTEACCESS1', ZEROS3_REMOTE_SECRET_ACCESS_KEY='DF22RemoteSecretKeyForZeroS3Tests012345', ZEROS3_REMOTE_DISK_CACHE_MIB='0')
shutil.rmtree(WORK, ignore_errors=True); os.makedirs(WORK)
srv = subprocess.Popen([BIN, 'serve', '-store', LAB+'/remote', '-addr', '127.0.0.1:39255'], stdout=open(WORK+'/serve.txt', 'w'), stderr=subprocess.STDOUT,
    env=dict(os.environ, AWS_ACCESS_KEY_ID=env['ZEROS3_REMOTE_ACCESS_KEY_ID'], AWS_SECRET_ACCESS_KEY=env['ZEROS3_REMOTE_SECRET_ACCESS_KEY']))
time.sleep(2)
def run(*a):
    t = time.time(); p = subprocess.run([BIN, *map(str, a)], capture_output=True, text=True, env=env)
    if p.returncode: raise SystemExit(f'{a}: {p.stderr}')
    return p, time.time()-t
def say(what, **k): print(json.dumps(dict(step=what, **k)), flush=True)
try:
    lab = json.load(open(LAB+'/lab.json')); ID, ST = lab['Source'], LAB+'/store'
    b = open(QF, 'rb').read(); n, d = struct.unpack('<II', b[:8]); Q = np.frombuffer(b[8:], '<f4').reshape(n, d)[300:340]
    np.save(WORK+'/q.npy', Q)
    gen = lab['Gens'][(len(lab['Gens'])-1)//2]
    snap = json.loads(run('vectors', 'keep', ID, '-store', ST, '-name', 'judge', '-gen', gen)[0].stdout)
    run('typed', 'export-vectors', ID, 'v', WORK+'/v.npy', '-rows', WORK+'/rows.jsonl', '-gen', gen, '-store', ST)
    V = np.load(WORK+'/v.npy').astype('f8'); keys = np.array([json.loads(l)['id'] for l in open(WORK+'/rows.jsonl')])
    def truth(q, k=10):
        q = q.astype('f8')
        D = ((V-q)**2).sum(1) if METRIC == 'l2sq' else 1-(V@q)/np.sqrt((V*V).sum(1))/np.sqrt(q@q)
        o = np.lexsort((keys, D))[:k]; return keys[o], D[o]
    want = [truth(q) for q in Q]
    for where, sel in (('snapshot', ['-snapshot', snap['snapshot']]), ('head', [ID])):
        if where == 'head':
            g = lab['Gens'][-1]
            run('typed', 'export-vectors', ID, 'v', WORK+'/v.npy', '-rows', WORK+'/rows.jsonl', '-gen', g, '-store', ST)
            V = np.load(WORK+'/v.npy').astype('f8'); keys = np.array([json.loads(l)['id'] for l in open(WORK+'/rows.jsonl')]); want = [truth(q) for q in Q]; sel += ['-gen', g]
        for kind, ix in [('rows', None)]+list(lab['Kinds'].items()):
            for mode in (['exact'] if ix is None else ['complete', 'approx']):
                p, s = run('vectors', 'query', *sel, '-store', ST, '-field', 'v', '-vectors', WORK+'/q.npy', '-metric', METRIC, '-k', 10, '-select', 'tag', '-mode', mode, *(['-use-index', ix] if ix else []))
                got = [[] for _ in Q]
                for l in p.stdout.splitlines():
                    h = json.loads(l); got[h['query']].append((h['key'][0], h['distance']))
                a = json.loads(p.stderr.splitlines()[-1]); st = a['stats']
                same = sum([x for x, _ in g] == list(w[0]) and np.allclose([x for _, x in g], w[1], rtol=1e-9, atol=1e-11) for g, w in zip(got, want))
                found = sum(x <= w[1][-1]*(1+1e-9)+1e-11 for g, w in zip(got, want) for _, x in g)/(10*len(Q))
                assert not st['complete'] or same == len(Q), (kind, mode, same)
                assert ix is None or st['way'] == 'rows' or st['index_at']['id'] == ix
                say('ask', of=where, index=kind, mode=mode, way=st['way'], complete=st['complete'], equal=f'{same} of {len(Q)}', recall=round(found, 4), s=round(s, 2), remote=st.get('reads'))
    f = WORK+'/a.tar'
    _, s = run('capture', 'archive', '-store', ST, '-out', f, snap['snapshot']); say('archive of the snapshot', s=round(s, 2), mb=round(os.path.getsize(f)/1e6, 1))
    _, s = run('archive', 'import', '-store', WORK+'/to', f); say('brought into an empty store', s=round(s, 2), mb=round(sum(os.stat(os.path.join(x, y)).st_blocks*512 for x, _, l in os.walk(WORK+'/to') for y in l)/1e6, 1))
    V = None
    p, s = run('vectors', 'query', '-snapshot', snap['snapshot'], '-store', WORK+'/to', '-field', 'v', '-vectors', WORK+'/q.npy', '-metric', METRIC, '-k', 10, '-select', 'tag', '-mode', 'complete')
    st = json.loads(p.stderr.splitlines()[-1]); say('asked there', s=round(s, 2), way=st['stats']['way'], index=st['stats'].get('index_at', {}).get('generation'), source=st['from']['commitment'] == snap['source']['commitment'])
finally:
    srv.terminate(); srv.wait()
