import collections,gzip,hashlib,itertools,json,os,pathlib,random,sqlite3,tempfile,time
src=[]
for i,p in enumerate(['fixtures/sqlite5003/base.jsonl.gz','fixtures/pypi4979/events.jsonl.gz']):
 rows=[]
 for l in gzip.open(p,'rt'):
  x=json.loads(l)
  if i==0:x=json.loads(x['value'])
  rows.append(x)
 src.append(rows)
def group(rows):
 for key, group in itertools.groupby(rows,lambda r:r[0]):
  yield key,[r[1] for r in group]
def merge_groups(a,b):
 aa=next(a,None);bb=next(b,None)
 while aa is not None or bb is not None:
  if bb is None or aa is not None and aa[0]<bb[0]:
   yield aa[0],aa[1],[]
   aa=next(a,None)
  elif aa is None or bb[0]<aa[0]:
   yield bb[0],[],bb[1]
   bb=next(b,None)
  else:
   yield aa[0],aa[1],bb[1]
   aa=next(a,None);bb=next(b,None)
def extract(con,arm,lo=None,hi=None):
 where='';args=()
 if lo is not None:where=' where k>=? and k<?';args=(lo,hi)
 if arm=='separate':
  a=group(con.execute('select k,id from a'+where+' order by k,id',args))
  b=group(con.execute('select k,id from b'+where+' order by k,id',args))
  yield from merge_groups(a,b)
 else:
  for k,g in itertools.groupby(con.execute('select k,src,id from ab'+where+' order by k,src,id',args),lambda r:r[0]):
   a=[];b=[]
   for _,source,id in g:(a if source==0 else b).append(id)
   yield k,a,b
def digest(groups):
 h=hashlib.sha256();rows=0;matches=0;groups_n=0
 for k,a,b in groups:
  groups_n+=1;rows+=len(a)+len(b);matches+=len(a)*len(b)
  h.update(json.dumps([k,a,b],separators=(',',':')).encode()+b'\n')
 return h.hexdigest(),rows,matches,groups_n
def expected(pairs,lo=None,hi=None):
 d=collections.defaultdict(lambda:[[],[]])
 for i,r in enumerate(pairs):
  for k,id in r.items():
   if lo is None or lo<=id<hi:d[id][i].append(k)
 return digest((k,sorted(a),sorted(b)) for k,(a,b) in sorted(d.items()))
for profile in ['project','id','size']:
 key=lambda r:r['v'] if profile=='size' else r[profile]
 pairs=[{r['id']:key(r) for r in data} for data in src]
 with tempfile.TemporaryDirectory(prefix='zs5089-',dir='/tmp') as temp:
  dbs={}
  for arm in ['separate','merged']:
   path=pathlib.Path(temp)/(arm+'.db');con=sqlite3.connect(path)
   con.execute('pragma page_size=4096');con.execute('pragma journal_mode=wal');con.execute('pragma synchronous=full')
   if arm=='separate':
    for tn in ['a','b']:con.execute(f'create table {tn}(k not null,id text,primary key(k,id)) without rowid')
   else:con.execute('create table ab(k not null,src integer,id text,primary key(k,src,id)) without rowid')
   start=time.perf_counter()
   with con:
    for i,rows in enumerate(pairs):
     vals=sorted((k,id) for id,k in rows.items())
     if arm=='separate':con.executemany(f'insert into {["a","b"][i]} values(?,?)',vals)
     else:con.executemany('insert into ab values(?,?,?)',((k,i,id) for k,id in vals))
   con.execute('pragma wal_checkpoint(truncate)');con.execute('vacuum');con.execute('pragma wal_checkpoint(truncate)')
   dbs[arm]=(con,path)
   print(json.dumps(dict(profile=profile,arm=arm,stage='build',file_bytes=path.stat().st_size,wall_ms=1000*(time.perf_counter()-start)),sort_keys=True))
  allkeys=sorted(set().union(*(set(x.values()) for x in pairs)))
  rng=random.Random(5089);qs=[]
  for i in range(min(80,len(allkeys)-1)):
   a=rng.randrange(len(allkeys)-1);z=min(len(allkeys)-1,a+1+rng.randrange(max(1,min(32,len(allkeys)-a-1))))
   qs.append((allkeys[a],allkeys[z]))
  for phase,count in enumerate([0,20,2048]):
   changes=[]
   if count:
    for i in range(count):
     source=i%2;ids=list(pairs[source]);id=ids[(i*773+phase*17)%len(ids)]
     old=pairs[source][id];new=allkeys[(i*113+phase)%len(allkeys)];pairs[source][id]=new
     if old!=new:changes.append((source,id,old,new))
   want=expected(pairs);qwant=[expected(pairs,lo,hi) for lo,hi in qs]
   for arm in (['separate','merged'] if phase%2==0 else ['merged','separate']):
    con,path=dbs[arm];con.execute('pragma wal_checkpoint(truncate)')
    start=time.perf_counter()
    with con:
     for i,id,old,new in changes:
      if arm=='separate':
       table=['a','b'][i];con.execute(f'delete from {table} where k=? and id=?',(old,id));con.execute(f'insert into {table} values (?,?)',(new,id))
      else:con.execute('delete from ab where k=? and src=? and id=?',(old,i,id));con.execute('insert into ab values(?,?,?)',(new,i,id))
    wall=1000*(time.perf_counter()-start);wal=pathlib.Path(str(path)+'-wal').stat().st_size
    con.execute('pragma wal_checkpoint(truncate)');size=path.stat().st_size
    got=digest(extract(con,arm));assert got==want,(arm,phase,got,want)
    full=range_ms=0
    page_count=con.execute('pragma page_count').fetchone()[0];free=con.execute('pragma freelist_count').fetchone()[0]
    print(json.dumps(dict(profile=profile,arm=arm,phase=phase,changes=len(changes),file_bytes=size,wal_bytes=wal,used_pages=page_count-free,write_ms=wall,full_ms=full,range_queries=len(qs),ranges_ms=range_ms,digest=got[0],rows=got[1],matches=got[2],groups=got[3],exact=True),sort_keys=True))
   for repeat in range(4):
    for arm in (['separate','merged'] if (repeat+phase)%2==0 else ['merged','separate']):
     con,_=dbs[arm]
     start=time.perf_counter();got=digest(extract(con,arm));full=1000*(time.perf_counter()-start);assert got==want
     start=time.perf_counter()
     for (lo,hi),w in zip(qs,qwant):assert digest(extract(con,arm,lo,hi))==w
     ranges=1000*(time.perf_counter()-start)
     print(json.dumps(dict(profile=profile,arm=arm,phase=phase,repeat=repeat,full_ms=full,ranges_ms=ranges,exact=True),sort_keys=True))
  for con,_ in dbs.values():con.close()
