from pathlib import Path
import os, subprocess, sys
exe=Path(sys.argv[1]).resolve()
budgets=(28,32,36,40,44)
fields='family budget mode sha builds hits kept plan_hits pooled peakRSS alloc cpu wall'.split()
rows={}
def call(f,b,m,i):
    env=dict(os.environ,MA2394_WORKER=str(m),MA2394_FAMILY=f,MA2394_BUDGET=str(b),GOMEMLIMIT='768MiB')
    run=subprocess.run([exe,'-test.run=^TestMA2394WindowedWorker$','-test.v','-test.timeout=75s'],env=env,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True,timeout=85)
    proof=[v.split('MA2394 receipt ',1)[1] for v in run.stdout.splitlines() if 'MA2394 receipt ' in v]
    if run.returncode or len(proof)!=1:
        print(run.stdout,file=sys.stderr)
        raise SystemExit('windowed worker failed')
    row=dict(x.split('=',1) for x in proof[0].split())
    assert row['family']==f and int(row['budget'])==b and int(row['mode'])==m and row['applied']=='3'
    if (f,b,0,0) in rows:
        assert row['sha']==rows[f,b,0,0]['sha']
    rows[f,b,m,i]=row
    print('MA2398', 'rep='+str(i),*(k+'='+row[k] for k in fields),flush=True)
    return row
def decision(r):return tuple(r[k] for k in ('builds','hits','kept','plan_hits'))
for f in ('generated','zstd-source'):
    baseline_sha=None
    changed=[]
    for b in budgets:
        # Alternate orientation to avoid systematically timing one arm first.
        orientation=budgets.index(b)%2
        got={m:call(f,b,m,0) for m in (orientation,1-orientation)}
        assert got[0]['sha']==got[1]['sha']
        if baseline_sha is None:baseline_sha=got[0]['sha']
        assert baseline_sha==got[0]['sha']
        if decision(got[0])!=decision(got[1]):changed.append(b)
    for b in changed:
        for r in (1,2):
            got={m:call(f,b,m,r) for m in (r%2,1-r%2)}
            for m in (0,1):
                assert baseline_sha==got[m]['sha'] and decision(got[m])==decision(rows[f,b,m,0]),(f,b,m,'unstable decisions')
    print(f'MA2398 transition family={f} changed_budgets={",".join(map(str,changed)) or "none"}',flush=True)
assert {f for f,_,_,_ in rows}=={'generated','zstd-source'}
