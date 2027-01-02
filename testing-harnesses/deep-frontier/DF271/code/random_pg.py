# Random documents, paths and JSON_TABLEs: the engine's answers beside PostgreSQL's. usage: random_pg.py OUT SEED ROUNDS; TestDF271Judge (tag df271lab) reads OUT
import random,json,subprocess,sys,os,re,shutil
out,seed,rounds=sys.argv[1],int(sys.argv[2]),int(sys.argv[3]); R=random.Random(seed)
K=['a','b','c','d']; S=['','x','xy','é','"q"','1','null']
def num(): return R.choice([0,1,2,-1,3,10,1.5,0.5,-0.25,100000000000000000000,12345678901234567890123])
def val(n):
    k=R.random()
    if n==0 or k<.3: return R.choice([num(),num(),R.choice(S),True,False,None])
    if k<.68: return {x:val(n-1) for x in sorted(R.sample(K,R.randint(0,4)))}
    return [val(n-1) for _ in range(R.randint(0,4))]
docs=[val(4) if R.random()<.15 else {x:val(3) for x in sorted(R.sample(K,R.randint(1,4)))} for _ in range(60)]
def text(v): return json.dumps(v,ensure_ascii=R.random()<.5)
def lit(): 
    v=R.choice([num(),num(),R.choice(S),True,False,None]); return json.dumps(v)
def steps(n,deep):
    o=''
    for _ in range(R.randint(0 if deep else 1,n)):
        k=R.random()
        if k<.52: o+=R.choice(['.%s','."%s"'])%R.choice(K)
        elif k<.58: o+='.*'
        elif k<.74: o+='[*]'
        elif k<.88: o+='['+R.choice(['0','1','last','last - 1','0 to 1','1 to last','0, last','2'])+']'
        elif deep>0: o+=' ? ('+pred(deep-1)+')'
    return o
def operand(deep): return R.choice(['@','@','@','$'])+steps(2,deep-1 if deep>0 else 0) if R.random()<.8 else lit()
def pred(deep):
    k=R.random()
    if deep>0 and k<.16: return pred(deep-1)+R.choice([' && ',' || '])+pred(deep-1)
    if deep>0 and k<.22: return '('+pred(deep-1)+' || '+pred(deep-1)+') && '+pred(deep-1)
    if k<.30: return '!('+pred(max(deep-1,0))+')'
    if k<.36: return '('+pred(max(deep-1,0))+') is unknown'
    if k<.50: return 'exists('+R.choice(['@','@','$'])+steps(2,deep-1 if deep>0 else 0)+')'
    if k<.56: return '@'+steps(1,0)+' starts with '+json.dumps(R.choice(['x','','é']))
    return operand(deep)+' '+R.choice(['==','!=','<>','<','<=','>','>='])+' '+(operand(deep) if R.random()<.25 else lit())
def path(n=4,deep=2): return R.choice(['','','','strict ','lax '])+'$'+steps(n,deep)
q=lambda s:"'"+s.replace("'","''")+"'"
T=['text','bigint','double precision','numeric(38,3)']
def col(i): 
    k=R.random(); p=' PATH '+q(path(2,1))
    if k<.12: return f'c{i} FOR ORDINALITY'
    if k<.25: return f'c{i} boolean EXISTS'+p+R.choice(['',' TRUE ON ERROR',' UNKNOWN ON ERROR'])
    if k<.4: return f'c{i} text'+p+R.choice(['',' DEFAULT '+q('z')+' ON EMPTY',' DEFAULT '+q('e')+' ON ERROR'])
    return f'c{i} {R.choice(T[:2]+T[3:])}'+p
def cols(n,c):
    l=[]
    for _ in range(R.randint(1,3)):
        c[0]+=1; x=col(c[0])
        while 'ORDINALITY' in x and any('ORDINALITY' in y for y in l): x=col(c[0])
        l.append(x)
    if n>0:
        for _ in range(R.choice([0,1,1,2])): l.append('NESTED PATH '+q(path(2,1))+' COLUMNS ('+cols(n-1,c)+')')
    return ', '.join(l)
def query():
    k=R.random()
    if k<.35: return f"SELECT d.id, JSON_EXISTS(d.doc, {q(path())}{R.choice(['','',' UNKNOWN ON ERROR',' TRUE ON ERROR'])}) AS v FROM d ORDER BY d.id",0
    if k<.55: return f"SELECT d.id, JSON_VALUE(d.doc, {q(path())} RETURNING {R.choice(['text','bigint','numeric(38,3)'])}{R.choice(['',' NULL ON EMPTY',''])}) AS v FROM d ORDER BY d.id",0
    if k<.68: return f"SELECT d.id, JSON_QUERY(d.doc, {q(path())}{R.choice(['',' WITH WRAPPER',' WITH CONDITIONAL WRAPPER'])}{R.choice(['',' EMPTY ARRAY ON EMPTY',' EMPTY OBJECT ON ERROR'])}) AS v FROM d ORDER BY d.id",1
    c=[0]; cs=cols(2,c); w=''
    if R.random()<.5: w=' WHERE '+' AND '.join(R.choice([f"t.c{R.randint(1,c[0])} IS NOT NULL",f"CAST(t.c{R.randint(1,c[0])} AS text) = '{R.choice(['1','x','3'])}'"]) for _ in range(R.randint(1,2)))
    j=R.choice([', JSON_TABLE(%s) t',' JOIN JSON_TABLE(%s) t ON true',' LEFT JOIN JSON_TABLE(%s) t ON true'])%f"d.doc, {q(path(3,1))} COLUMNS ({cs})"
    return f"SELECT d.id, t.* FROM d{j}{w}",2
Q=[query() for _ in range(rounds)]
sch=f'r{seed}'
sql=f"set client_min_messages=error; drop schema if exists {sch} cascade; create schema {sch}; set search_path={sch}; create table d(id text, doc jsonb);\n"
for i,v in enumerate(docs): sql+=f"insert into d values('{i:03}',{q(json.dumps(v))});\n"
for i,(s,_) in enumerate(Q): sql+=f"\\echo @@{i}\n{s};\n"
sql+=f"\\echo @@{len(Q)}\ndrop schema {sch} cascade;\n"
p=subprocess.run([os.environ['PGB']+'/psql','-h',os.environ['PGH'],'-U','lab','postgres','-X','-q','--csv','-t','-P','null=\\N'],input=sql,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True)
import csv,io
res=[]
for x in p.stdout.split('@@')[1:len(Q)+1]:
    i,b=x.split('\n',1); s,k=Q[int(i)]
    res.append({'sql':s,'kind':k,'error':b.split('\n')[0] if 'ERROR:' in b else '', 'rows':[] if 'ERROR:' in b else [[None if c=='\\N' else c for c in r] for r in csv.reader(io.StringIO(b,newline=''))]})
json.dump({'docs':[text(v) for v in docs],'queries':res},open(out,'w'),ensure_ascii=False,indent=None)
print(out,len(res),'queries',sum(bool(r['error']) for r in res),'refused',sum(len(r['rows']) for r in res),'rows')
