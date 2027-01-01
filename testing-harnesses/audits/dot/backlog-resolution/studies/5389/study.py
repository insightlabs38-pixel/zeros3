import bisect,collections,gzip,hashlib,heapq,json,pathlib,random,sqlite3,time
P=pathlib.Path(__file__).resolve().parents[2];src=P/'fixtures/pypi4979/events.jsonl.gz'
columns=['project','key','filename','sha256','t','v','id']
data=[tuple(x[k] for k in columns) for x in map(json.loads,gzip.open(src,'rt'))]
con=sqlite3.connect(':memory:');con.execute('create table event(project,kind,filename,sha256,t,v,id)');con.executemany('insert into event values(?,?,?,?,?,?,?)',data)
names=['project','kind','filename','sha256','t','v','id']
def digest(rows):
 h=hashlib.sha256()
 for r in rows:h.update(json.dumps(r,separators=(',',':'),ensure_ascii=False).encode()+b'\n')
 return h.hexdigest()
def cut(runs,rank):
 # Stable ordinal is appended only after every actual output field, so duplicate
 # rows remain identical in public output and equal comparator semantics.
 if rank==0:return [0]*len(runs),0
 if rank==sum(map(len,runs)):return list(map(len,runs)),0
 lo=[0]*len(runs);hi=list(map(len,runs));pivots=0
 while True:
  j=max(range(len(runs)),key=lambda i:hi[i]-lo[i])
  assert hi[j]>lo[j]
  pivot=runs[j][(lo[j]+hi[j])//2];pivots+=1
  lb=[bisect.bisect_left(r,pivot,lo[i],hi[i]) for i,r in enumerate(runs)]
  n=sum(lb)
  if n==rank:return lb,pivots
  if n>rank:hi=lb
  else:
   lo=[bisect.bisect_right(r,pivot,lb[i],hi[i]) for i,r in enumerate(runs)]
def partition(order,layout,count,stripes,duplicates):
 allkeys=tuple(order)+tuple(i for i in range(7) if i not in order)
 original=list(data)
 if duplicates:original+=original[::13]+original[::31]
 keys=[tuple(r[i] for i in allkeys)+(i,) for i,r in enumerate(original)]
 inp=list(keys)
 if layout=='shuffle':random.Random(472).shuffle(inp)
 elif layout=='clustered':inp.sort(key=lambda x:(x[0],x[-1]%23))
 elif layout=='reverse':inp.sort(reverse=True)
 runs=[sorted(inp[i::count] if layout=='round-robin' else inp[i*len(inp)//count:(i+1)*len(inp)//count]) for i in range(count)]
 baseline=list(heapq.merge(*runs));n=len(baseline);oracle=con.execute('select * from event order by '+','.join(names[i] for i in allkeys)).fetchall()
 assert [original[k[-1]] for k in baseline]==(sorted(original,key=lambda r:tuple(r[i] for i in allkeys)) if duplicates else oracle)
 starts=[];pivots=0;t0=time.perf_counter_ns()
 for i in range(stripes+1):
  q,p=cut(runs,i*n//stripes);starts.append(q);pivots+=p
 assert all(a<=b for i in range(stripes) for a,b in zip(starts[i],starts[i+1]))
 split_ns=time.perf_counter_ns()-t0
 out=[];lens=[];blocks=0;active=[]
 for i in range(stripes):
  pieces=[r[starts[i][j]:starts[i+1][j]] for j,r in enumerate(runs)];l=list(heapq.merge(*pieces))
  assert len(l)==(i+1)*n//stripes-i*n//stripes
  out+=l;lens.append(len(l));active.append(sum(bool(x) for x in pieces))
  # Model a 128-entry index/block, count physical boundary block sharing.
  blocks+=sum((b+127)//128-a//128 for a,b in zip(starts[i],starts[i+1]) if a<b)
 assert out==baseline
 unique_blocks=sum((len(r)+127)//128 for r in runs)
 return dict(order=order,layout=layout,runs=count,stripes=stripes,duplicate_control=duplicates,rows=n,pivots=pivots,binary_searches_upper=2*count*pivots,partition_ns=split_ns,min_rows=min(lens),max_rows=max(lens),avg_active_runs=sum(active)/stripes,source_blocks=unique_blocks,stripe_block_visits=blocks,sha256=digest([original[k[-1]] for k in out]))
result=[]
for order in [(4,),(0,),(5,)]:
 for layout in ('shuffle','clustered','reverse','round-robin'):
  for count in (4,16,64):
   for stripes in (2,8,32):
    for dup in (False,True):result.append(partition(order,layout,count,stripes,dup))
out={'source_sha256':hashlib.sha256(src.read_bytes()).hexdigest(),'sqlite':sqlite3.sqlite_version,'arms':len(result),'results':result}
(P/'studies/5389/out/reference.json').write_text(json.dumps(out,indent=2)+'\n')
print('exact arms',len(result),'max partition pivots',max(x['pivots'] for x in result),'max source block ratio',max(x['stripe_block_visits']/x['source_blocks'] for x in result))
