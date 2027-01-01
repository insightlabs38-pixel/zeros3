import gzip,json,sqlite3,hashlib,heapq,struct,os,pathlib,sys,tempfile
from collections import Counter
P=pathlib.Path(__file__).resolve().parents[2]
source=P/'fixtures/pypi4979/events.jsonl.gz'; R=[json.loads(l) for l in gzip.open(source,'rt')]
cols=['project','key','filename','sha256','t','v','id']
conn=sqlite3.connect(':memory:');conn.execute('create table events(project text,kind text,filename text,sha256 text,t integer,v integer,id text)')
rows=[tuple(r[c] for c in cols) for r in R];conn.executemany('insert into events values(?,?,?,?,?,?,?)',rows)
def pick(r,keys):return tuple(r[i] for i in keys)
def enc(r):return json.dumps(r,separators=(',',':'),ensure_ascii=False).encode()
def digest(seq):
 h=hashlib.sha256()
 for r in seq:
  p=enc(r);h.update(struct.pack('>I',len(p)));h.update(p)
 return h.hexdigest()
def sort_runs(records,budget,fan):
 # Actual serialized reference-record bytes; only reference entries retained here,
 # not a native memory or disk-I/O benchmark.
 runs=[];a=[];n=0;writes=reads=0;levels=0
 for record,k,size in records:
  if a and n+size>budget:runs.append(sorted(a));writes+=n;a=[];n=0
  a.append((k,record,size));n+=size
 if a:runs.append(sorted(a));writes+=n
 initial=len(runs)
 while len(runs)>fan:
  nr=[]
  for i in range(0,len(runs),fan):
   rr=runs[i:i+fan];b=list(heapq.merge(*rr));sz=sum(x[2] for x in b);reads+=sz;writes+=sz;nr.append(b)
  runs=nr;levels+=1
 result=list(heapq.merge(*runs));reads+=sum(x[2] for x in result)
 return result,dict(run_write=writes,run_read=reads,initial=initial,levels=levels)
results=[]
with tempfile.TemporaryFile() as spool:
 offsets=[]
 for r in rows:
  payload=enc(r);off=spool.tell();spool.write(payload);offsets.append((off,len(payload)))
 payload_bytes=spool.tell()
 sqlnames=['project','kind','filename','sha256','t','v','id']
 for keys in [(6,),(4,),(5,),(0,),(0,1),(0,4),(4,5),(2,)]:
  rest=tuple(i for i in range(len(cols)) if i not in keys);allkeys=keys+rest
  oracle=conn.execute('select * from events order by '+','.join(sqlnames[i] for i in allkeys)).fetchall()
  odigest=digest(oracle)
  counts=Counter(pick(r,keys) for r in rows)
  for budget in (65536,262144,1048576):
   full,fs=sort_runs(((i,pick(r,allkeys),len(enc(pick(r,allkeys)))+16) for i,r in enumerate(rows)),budget,8)
   narrow,ns=sort_runs(((i,pick(r,keys),len(enc(pick(r,keys)))+16) for i,r in enumerate(rows)),budget,8)
   assert digest([rows[i] for _,i,_ in full])==odigest
   for limit,skip in [(len(rows),0),(100,0),(256,500),(1000,7000)]:
    out=[];payload_read=0;tie_read=0;max_tie=0;i=0;stop=min(len(rows),limit+skip)
    # Entire cutoff tie cohort is read; ignore other groups outside selected interval.
    while i<len(narrow) and i<stop:
     j=i+1
     while j<len(narrow) and narrow[j][0]==narrow[i][0]:j+=1
     if j>skip:
      group=[];max_tie=max(max_tie,j-i)
      if j-i>1:
       for _,ri,_ in narrow[i:j]:
        off,n=offsets[ri];spool.seek(off);r=tuple(json.loads(spool.read(n)));payload_read+=n;tie_read+=n
        group.append(r)
       group.sort(key=lambda r:pick(r,rest));out.extend(group[max(0,skip-i):min(j-i,stop-i)])
      else:
       ri=narrow[i][1];off,n=offsets[ri];spool.seek(off);out.append(tuple(json.loads(spool.read(n))));payload_read+=n
     i=j
    assert out==oracle[skip:skip+limit]
    results.append(dict(keys=[cols[i] for i in keys],budget=budget,limit=limit,skip=skip,output=len(out),sha256=digest(out),distinct=len(counts),largest_tie=max(counts.values()),selected_max_tie=max_tie,full=fs,narrow=ns,payload_write=payload_bytes,payload_read=payload_read,tie_read=tie_read,full_io=fs['run_write']+fs['run_read'],deferred_io=ns['run_write']+ns['run_read']+payload_bytes+payload_read))
out=dict(source_sha256=hashlib.sha256(source.read_bytes()).hexdigest(),rows=len(rows),sqlite=sqlite3.sqlite_version,results=results)
(P/'studies/5384/out/reference.json').write_text(json.dumps(out,indent=2)+'\n')
print('rows',len(rows),'exact arms',len(results),'source',out['source_sha256'])
for r in results:
 if r['budget']==65536 and r['skip']==0:
  print(r['keys'],r['limit'],'ties',r['largest_tie'],'full',r['full_io'],'deferred',r['deferred_io'],'max selected cohort',r['selected_max_tie'])
