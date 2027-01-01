import random,sys,os
seed=int(sys.argv[1]); n=int(sys.argv[2]); out=sys.argv[3]; os.makedirs(out,exist_ok=True)
R=random.Random(seed)
T={'a':dict(id='i',k='i',v='n',f='f',s='t',d='d',b='b',u='i'),'c':dict(id='i',k='i',v='n',s='t',w='i'),'e':dict(id='i',k='i')}
class G:
    def __init__(s): s.n=0
    def alias(s): s.n+=1; return f't{s.n}'
def lit(t):
    return {'i':lambda:str(R.randrange(-3,10)),'n':lambda:R.choice(['0','1.5','-2.25','3','0.01']),'f':lambda:R.choice(['0.1','2.25','-1.5','1e10']),'t':lambda:R.choice(["'x'","'y'","''","'zz'","'é'"]),
      'd':lambda:f"date '{R.randrange(2020,2024)}-0{R.randrange(1,10)}-15'",'b':lambda:R.choice(['true','false'])}[t]()
def col(sc,t):
    l=[f'{a}.{c}' for a,cs in sc for c,x in cs.items() if x==t]
    return R.choice(l) if l else None
def val(sc,t,d=2):
    r=R.random()
    c=col(sc,t)
    if d==0 or r<.5: return c if c and R.random()<.85 else lit(t)
    if t=='i':
        x=R.randrange(7)
        if x==0: return f'({val(sc,"i",d-1)} {R.choice("+-*")} {val(sc,"i",d-1)})'
        if x==1 : return f'length({val(sc,"t",d-1)})'
        if x==2: return f'extract({R.choice(["year","month","day"])} from {val(sc,"d",d-1)})'
        if x==3: return f'({val(sc,"i",d-1)} / nullif({val(sc,"i",d-1)}, 0))'
        if x==4: return f'abs({val(sc,"i",d-1)})'
    if t=='n':
        x=R.randrange(3)
        if x==0: return f'({val(sc,"n",d-1)} {R.choice("+-*")} {val(sc,R.choice("in"),d-1)})'
        if x==1: return f'(- {val(sc,"n",0)})' if col(sc,'n') else lit('n')
    if t=='t':
        x=R.randrange(3)
        if x==0: return f'({val(sc,"t",d-1)} || {val(sc,"t",d-1)})'
        if x==1: return f'substring({val(sc,"t",d-1)}, {R.randrange(0,3)}, {R.randrange(0,3)})'
    if t=='b': return '('+cond(sc,d-1)+')'
    x=R.randrange(3)
    if x==0: return f'coalesce({val(sc,t,d-1)}, {val(sc,t,d-1)})'
    if x==1: return f'case when {cond(sc,d-1)} then {val(sc,t,d-1)} '+(f'else {val(sc,t,d-1)} ' if R.random()<.6 else '')+'end'
    return c or lit(t)
def cond(sc,d=2):
    r=R.random()
    if d>0 and r<.3:
        return '('+f' {R.choice(["and","or"])} '.join(cond(sc,d-1) for _ in range(R.randrange(2,4)))+')'
    if d>0 and r<.38: return f'not {cond(sc,d-1)}'
    t=R.choice('iiinnftdb')
    x=R.randrange(7)
    if x==0: return f'{val(sc,t,1)} is {R.choice(["","not "])}null'
    if x==1 and t in 'int': return f'{val(sc,t,1)} {R.choice(["","not "])}in ({", ".join([lit(t) for _ in range(R.randrange(1,4))]+(["null"] if R.random()<.1 else []))})'
    if x==2 and t=='t': return f"{val(sc,'t',1)} {R.choice(['','not '])}like {R.choice(['%z%'.join(['',''])and chr(39)+'%z%'+chr(39), chr(39)+'_'+chr(39), chr(39)+'x%'+chr(39)])}"
    if x==3 and t!='b': return f'{val(sc,t,1)} between {val(sc,t,0)} and {val(sc,t,0)}'
    if t=='b': return f'{val(sc,"b",0)}'
    return f'{val(sc,t,1)} {R.choice(["=","=","<>","<","<=",">",">="])} {val(sc,t,1) if t!="i" or R.random()<.7 else val(sc,"n",1)}'
def eq(l,r):
    x=[(a,b) for a in ('i','t','n') for a_ in [0] if (b:=col(r,a)) ]
    t=R.choice([t for t in 'iiint' if col(l,t) and col(r,t)] or ['i'])
    a,b=col(l,t),col(r,t)
    return f'{a} = {b}' if a and b else 'true'
def sub(sc,g,t,d):
    kind=R.randrange(3)
    a=g.alias(); n=R.choice(['a','c','c','e']); s2=[(a,T[n])]
    w=[]
    if R.random()<.7: w.append(eq(sc,s2))
    if R.random()<.6: w.append(cond(s2 if R.random()<.6 else s2+sc,1))
    return a,n,s2,w
def where(sc,g,d):
    l=[]
    for _ in range(R.randrange(0,3)): l.append(cond(sc,2))
    if d>0 and R.random()<.45:
        a,n,s2,w=sub(sc,g,None,d)
        ws=(' where '+' and '.join(w)) if w else ''
        x=R.randrange(3)
        if x==0: l.append(f'{R.choice(["","not "])}exists (select * from {n} {a}{ws})')
        elif x==1:
            t=R.choice('iit'); c=col(s2,t)
            if c: l.append(f'{val(sc,t,1)} {R.choice(["","not "])}in (select {c} from {n} {a}{ws})')
        else:
            a,n,s2,_=sub(sc,g,None,d); w=[eq(sc,s2)] if R.random()<.7 else []
            if R.random()<.5: w.append(cond(s2,1))
            ws=(' where '+' and '.join(w)) if w else ''
            t=R.choice('in'); c=col(s2,t)
            if c: l.append(f'{val(sc,t,1)} {R.choice(["<",">","=","<="])} (select {R.choice(["min","max","count","sum"])}({c}) from {n} {a}{ws})')
    return (' where '+' and '.join(l)) if l else ''
def frm(g,d):
    def src():
        a=g.alias()
        if d>0 and R.random()<.25:
            q,cs=sel(g,d-1); return f'({q}) {a}',(a,cs)
        n=R.choice(['a','a','c','c','c','e'] if R.random()<.5 else ['a','c']); return f'{n} {a}',(a,T[n])
    s,x=src(); sc=[x]
    for _ in range(R.choice([0,0,1,1,1,2])):
        s2,y=src(); k=R.choice(['join','join','left join','left join','right join'])
        on=eq(sc,[y])
        if R.random()<.4: on+=' and '+cond(sc+[y],1)
        if on.startswith('true'): on='true' if k=='join' and False else f'{sc[0][0]}.{next(iter(sc[0][1]))} = {y[0]}.{next(iter(y[1]))}' if sc[0][1][next(iter(sc[0][1]))]==y[1][next(iter(y[1]))] else on
        s+=f' {k} {s2} on {on}'; sc.append(y)
    return s,sc
def sel(g,d,top=False):
    s,sc=frm(g,d)
    w=where(sc,g,d)
    if R.random()<.35:
        keys=[(val(sc,t,1),t) for t in R.sample('itb',R.randrange(0,3))]
        keys=[k for k in keys if '.' in k[0]]
        items=[(k,t) for k,t in keys]
        for _ in range(R.randrange(1,4)):
            f=R.choice(['count','count','sum','min','max','avg'])
            t=R.choice('in')
            if f in('min','max'): t=R.choice('intdf')
            di='distinct ' if f in('count','sum') and R.random()<.3 else ''
            items.append((f'{f}({di}{val(sc,t,1)})' if R.random()<.8 or f!='count' else 'count(*)', 'i' if f=='count' else 'f' if f=='avg' else 'n' if f=='sum' else t))
        q=f'select {", ".join(f"{e} c{i}" for i,(e,_) in enumerate(items))} from {s}{w}'
        if keys: q+=' group by '+', '.join(k for k,_ in keys)
        if R.random()<.3: q+=f' having count(*) {R.choice([">","<"])} {R.randrange(1,6)}'
    else:
        items=[(val(sc,t,2),t) for t in [R.choice('iinftdb') for _ in range(R.randrange(1,5))]]
        q=f'select {"distinct " if R.random()<.15 else ""}{", ".join(f"{e} c{i}" for i,(e,_) in enumerate(items))} from {s}{w}'
    cs={f'c{i}':t for i,(_,t) in enumerate(items)}
    if top and R.random()<.3:
        q+=' order by '+', '.join(str(i+1)+R.choice([' desc','','']) for i in R.sample(range(len(items)),len(items)))+(f' limit {R.randrange(1,12)}' if R.random()<.6 else '')
    return q,cs
for i in range(n):
    q,cs=sel(G(),2,True)
    open(f'{out}/{i:04d}.sql','w').write(q)
# joins of three to five sources with conditions between any, and aggregates that depend on the row
def many(g):
    sc=[];s=''
    for i in range(R.randrange(3,6)):
        a=g.alias();n=R.choice('aacc');y=(a,T[n])
        s+=('' if i==0 else ', ')+f'{n} {a}';sc.append(y)
    w=[eq([R.choice(sc[:i])],[sc[i]]) for i in range(1,len(sc))]+[f'{x[0]}.id < {R.randrange(8,25)}' for x in sc]
    for _ in range(R.randrange(0,3)): w.append(cond(R.sample(sc,2),1))
    for _ in range(R.randrange(0,3)):
        o=R.choice(sc);a=g.alias();n=R.choice('ac');s2=[(a,T[n])];t=R.choice('in');c=col(s2,t)
        x=eq([o],s2)
        k=R.randrange(3)
        if k==0: w.append(f'{val([o],t,1)} {R.choice(["<","=","<=",">="])} (select {R.choice(["min","max","sum"])}({c}) from {n} {a} where {x})')
        elif k==1: w.append(f'{R.choice(["","not "])}exists (select 1 from {n} {a} where {x} and {cond(s2+[o],1)})')
        else: w.append(f'{col([o],"i")} {R.choice(["","not "])}in (select {col(s2,"i")} from {n} {a} where {cond(s2,1)})')
    its=[val(sc,t,1) for t in 'int']
    return f'select count(*), sum({its[0]}), min({its[2]}), max({its[1]}) from {s} where '+' and '.join(w) if R.random()<.5 else f'select {", ".join(its)} from {s} where '+' and '.join(w)
if len(sys.argv)>4:
    for i in range(n): open(f'{out}/{i:04d}.sql','w').write(many(G()))
