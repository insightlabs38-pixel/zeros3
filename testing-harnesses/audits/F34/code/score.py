# score.py [FAMPOL...]: frozen scoring of raw/reads/FAM.POL.ARM.rN.txt
# ratio = median over reps r of B_r/A_r (B r3 pairs with A r2 when A has 2 reps); S = max over A rep pairs |log(A_r/A_r')|;
# '*' marks |log ratio| > max(S, log 1.10); 'X' marks a run with a mismatch/failure.
import sys, os, re, glob, math, statistics as st
D='/home/user/f34/stage/raw/reads'
runs={}
for f in glob.glob(D+'/*.r[0-9].txt'):
    m=re.match(r'(.+)\.(default|strong)\.([A-Za-z0-9]+)\.r(\d)\.txt$',os.path.basename(f))
    if not m: continue
    fp=m[1]+'.'+m[2]; arm=m[3]; r=int(m[4]); t=open(f).read()
    ok='\nPASS' in t and 'FAIL' not in t and 'mismatch' not in t
    d={}
    for line in t.splitlines():
        if line.startswith('F34READ'):
            p=line.split('\t'); kv=dict(x.split('=',1) for x in p[3:] if '=' in x)
            d[(p[1],p[2])]={k:float(v) for k,v in kv.items()}
        if line.startswith('F34TIME'):
            d['time']=dict(x.split('=',1) for x in line.split('\t')[1:] if '=' in x)
    runs.setdefault(fp,{}).setdefault(arm,{})[r]=(d,ok)
want=sys.argv[1:] or sorted(runs)
L10=math.log(1.10)
for fp in want:
    if fp not in runs: continue
    BASE=os.environ.get('BASE','A'); arms=runs[fp]; A=arms.get(BASE,{})
    print(f'== {fp}  arms: '+' '.join(f'{a}x{len(v)}' + ('' if all(ok for _,ok in v.values()) else '(FAIL)') for a,v in sorted(arms.items())))
    if not A: continue
    keys=[k for k in next(iter(A.values()))[0] if isinstance(k,tuple)]
    others=[a for a in sorted(arms) if a!=BASE and a not in os.environ.get('SKIP','').split(',')]
    print(f"{'class':6}{'pass':6}{'A_p50ms':>9}{'S':>6}" + ''.join(f'{a:>9}' for a in others) + '   (p50 ratio; cpu ratio in [] when metric=cpu)')
    for metric in (sys.argv and os.environ.get('METRICS','p50_us').split(',')):
      for k in keys:
        av={r:d[k][metric] for r,(d,_) in A.items() if k in d}
        if not av: continue
        rs=sorted(av)
        S=max([abs(math.log(max(av[i],1e-9)/max(av[j],1e-9))) for i in rs for j in rs if i<j] or [0])
        row=f'{k[0]:6}{k[1]:6}{st.median(av.values())/1000:9.2f}{S:6.2f}'
        for a in others:
            rt=[]
            for r,(d,_) in arms[a].items():
                ar=av.get(r, av.get(max([x for x in rs if x<r] or rs)))
                if k in d and ar: rt.append(d[k][metric]/ar)
            if not rt: row+=f'{"-":>9}'; continue
            q=st.median(rt); sig='*' if abs(math.log(max(q,1e-9)))>max(S,L10) else ' '
            row+=f'{q:8.3f}{sig}'
        print(row + ('' if metric=='p50_us' else '  '+metric))
