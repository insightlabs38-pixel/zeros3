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
def sort_runs(records,budget,fan,keep,ties):
 runs=[];a=[];n=0;writes=reads=0;levels=0
 def trim(a):
  if len(a)<=keep:return a
  j=keep
  if ties and j:
   while j<len(a) and a[j][0]==a[keep-1][0]:j+=1
  return a[:j]
 for record,k,size in records:
  if a and n+size>budget:
   a=trim(sorted(a));runs.append(a);a=[];n=0
  a.append((k,record,size));n+=size
 if a:runs.append(trim(sorted(a)))
 initial=len(runs)
 if initial<=1:
  return (runs[0] if runs else []),dict(run_write=0,run_read=0,initial=initial,levels=0)
 writes=sum(x[2] for r in runs for x in r)
 while len(runs)>fan:
  nr=[]
  for i in range(0,len(runs),fan):
   rr=runs[i:i+fan];merged=heapq.merge(*rr);b=[]
   for row in merged:
    reads+=row[2]
    if len(b)>=keep and (not ties or row[0]!=b[keep-1][0]):break
    b.append(row)
   writes+=sum(x[2] for x in b);nr.append(b)
  runs=nr;levels+=1
 result=[]
 for row in heapq.merge(*runs):
  reads+=row[2]
  if len(result)>=keep and (not ties or row[0]!=result[keep-1][0]):break
  result.append(row)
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
   for limit,skip in [(len(rows),0),(100,0),(256,500),(1000,7000)]:
    keep=min(len(rows),limit+skip)
    full,fs=sort_runs(((i,pick(r,allkeys),len(enc(pick(r,allkeys)))+16) for i,r in enumerate(rows)),budget,8,keep,False)
    narrow,ns=sort_runs(((i,pick(r,keys),len(enc(pick(r,keys)))+16) for i,r in enumerate(rows)),budget,8,keep,True)
    assert [rows[i] for _,i,_ in full]==oracle[:keep]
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
(P/'studies/5385/out/reference.json').write_text(json.dumps(out,indent=2)+'\n')
print('rows',len(rows),'exact arms',len(results),'source',out['source_sha256'])
for r in results:
 if r['budget']==65536 and r['skip']==0:
  print(r['keys'],r['limit'],'ties',r['largest_tie'],'full',r['full_io'],'deferred',r['deferred_io'],'max selected cohort',r['selected_max_tie'])
