import subprocess,sys,re,time,json,csv,io
z,w,qf=sys.argv[1:4]; ids={c:json.load(open(f'{w}/{c}.id'))['records'] for c in ('pypi','go','gh','pkg')}
json.dump([{"name":"name","type":"text"},{"name":"downloads","type":"int64"},{"name":"rank","type":"int64"}],open(w+'/pkg.fields','w'))
bad=0; only=sys.argv[4:] 
for part in re.split(r'^-- ',open(qf).read(),flags=re.M)[1:]:
    head,sql=part.split('\n',1); name=head.split(':')[0].strip(); sql=' '.join(sql.split())
    if only and name not in only: continue
    sql=re.sub(r'\bd\.id\b','d._id',sql).replace('d._id,','d._id AS id,',1) if False else re.sub(r'\bd\.id\b','d._id',sql); sql=sql.replace('d.doc','d._doc')
    a=[z,'sql','-store',w+'/st','-format','arrays','-v']
    for c in ids:
        if re.search(r'\b'+{'pkg':'packages'}.get(c,c)+r'\b',sql): a+=['-from',{'pkg':'packages'}.get(c,c)+'='+ids[c]]
    if 'packages' in sql: a+=['-fields','packages='+w+'/pkg.fields']
    t=time.time(); p=subprocess.run(a+[sql],capture_output=True,text=True); ms=1000*(time.time()-t)
    if p.returncode: print(name,'ERROR',p.stderr[-600:]); bad+=1; continue
    got=[json.loads(l) for l in p.stdout.splitlines()]
    want=[r for r in csv.reader(io.StringIO(open(f'{w}/pg/{name}.csv').read(),newline=''))][1:]
    s=lambda v: '\\N' if v is None else 't' if v is True else 'f' if v is False else str(v)
    g=[[s(v) for v in r] for r in got]
    ok=g==want; bad+=not ok
    end=json.loads(p.stderr.splitlines()[-1])['stats']
    print(f"{name:18} {'same' if ok else 'DIFFERENT':9} {len(g):6} rows {ms:6.0f} ms peak {end['peak']>>20} MiB")
    if not ok: 
        for x,y in zip(g,want):
            if x!=y: print('  got',x[:6],'\n want',y[:6]); break
        print(len(g),len(want))
print('bad',bad)
