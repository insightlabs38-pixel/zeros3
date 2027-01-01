"""Reference: explicit repetition contexts and multiplicity, actual nested derived rows."""
import gzip,json,collections,pathlib,hashlib,bisect,statistics,time
import duckdb
ROOT=pathlib.Path(__file__).resolve().parents[2]
p=ROOT/'fixtures/pypi4979/events.jsonl.gz'
assert hashlib.sha256(p.read_bytes()).hexdigest()=='f04870220dda2b97d2489ac914d9614429a93c25c724f8ecc7adb340a71f50c4'
g=collections.defaultdict(list)
with gzip.open(p,'rt') as f:
 for l in f:
  x=json.loads(l);g[x['project'],x['t']//86400000000].append(x)
rows=[]
for k,v in sorted(g.items()):
 for i in range(0,len(v),256):
  part=v[i:i+256]
  # Separate peer and suffix sets are derived sibling repetition contexts,
  # not producer-declared relationships or position-aligned copies.
  events=[dict(sz=x['v'],whl=x['filename'].endswith('.whl'),id=x['id']) for x in part]
  suffixes=sorted({x['filename'].rsplit('.',1)[-1] for x in part})
  peer=sorted({x['v'] for x in part if x['filename'].endswith('.whl')})
  rows.append((len(rows),2,events,suffixes,peer))
assert len(rows)==3531 and sum(len(v[2]) for v in rows)==21559
# Explicitly labeled synthetic shape controls. SQL has no native distinction
# between missing/null; independent state code retains the distinction.
rows.extend([(len(rows),0,None,[],[]),(len(rows)+1,1,None,[],[]),(len(rows)+2,2,[],[],[]),(len(rows)+3,2,[None,{'sz':None,'whl':True,'id':'null-size'},{'sz':2,'whl':None,'id':'null-wheel'}],['whl','other'],[1,4])])
threshold=int(statistics.median(x['sz'] for _,_,es,_,_ in rows[:3531] for x in es))
db=duckdb.connect()
db.execute("create table g(id int, state int, events struct(sz ubigint, whl bool, id varchar)[], suffixes varchar[], peers ubigint[])")
db.executemany("insert into g values (?,?,?,?,?)",rows)
print(json.dumps(dict(duckdb=duckdb.__version__,real_rows=3531,real_children=21559,synthetic_controls=4,threshold=threshold)))
def es(r):return r[2] or []
def ok(e):return e is not None and e['sz'] is not None and e['sz']>threshold
def whl(e):return e is not None and e['whl'] is True
def measure(name,q,expect):
 t=time.perf_counter();got=db.sql(q).fetchall();dt=time.perf_counter()-t
 assert got==expect,(name,got[:10],expect[:10],len(got),len(expect))
 digest=hashlib.sha256(json.dumps(got,separators=(',',':')).encode()).hexdigest()
 print(json.dumps(dict(case=name,results=len(got),sha256=digest,wall_s=dt,preview=got[:3])),flush=True)
same=[(r[0],) for r in rows if any(ok(e) and whl(e) for e in es(r))]
independent=[(r[0],) for r in rows if any(ok(e) for e in es(r)) and any(whl(e) for e in es(r))]
measure("same_element_exists",f"select id from g where exists(select 1 from unnest(events) as x(e) where e.sz>{threshold} and e.whl) order by id",same)
measure("independent_parent_exists",f"select id from g where exists(select 1 from unnest(events) as x(e) where e.sz>{threshold}) and exists(select 1 from unnest(events) as x(e) where e.whl) order by id",independent)
assert set(same)<=set(independent) and set(independent)-set(same)
size_sum=lambda r:sum(e['sz'] for e in es(r) if e is not None and e['sz'] is not None)
present=lambda r:[e['sz'] for e in es(r) if e is not None and e['sz'] is not None]
measure("sum_event_context","select id,sum(e.sz),count(e.sz) from g,unnest(events) as x(e) group by id order by id",[(r[0],size_sum(r) if present(r) else None,len(present(r))) for r in rows if es(r)])
measure("explicit_cartesian_aggregate","select id,sum(e.sz),count(e.sz) from g,unnest(events) as x(e),unnest(suffixes) as y(v) group by id order by id",[(r[0],size_sum(r)*len(r[3]) if present(r) else None,len(present(r))*len(r[3])) for r in rows if es(r) and r[3]])
pairs=[];zipped=0;explicit=0
for r in rows:
 c=sum(len(r[4])-bisect.bisect_right(r[4],v) for v in present(r))
 if c:pairs.append((r[0],c))
 explicit+=c
 zipped+=sum(e is not None and e['sz'] is not None and e['sz']<v for e,v in zip(es(r),r[4]))
measure("explicit_cross_context_pair_filter","select id,count(*) from g,unnest(events) as x(e),unnest(peers) as y(v) where e.sz<v group by id order by id",pairs)
measure("shape_states","select id,state,coalesce(len(events),0) from g where state<>2 or len(events)=0 or id>=3531 order by id",[(r[0],r[1],len(es(r))) for r in rows if r[1]!=2 or not es(r) or r[0]>=3531])
logical=sum(len(es(r)) for r in rows);cartesian=sum(len(es(r))*len(r[3]) for r in rows)
rawsum=sum(size_sum(r) for r in rows);duplicated=sum(size_sum(r)*len(r[3]) for r in rows)
assert explicit!=zipped and rawsum!=duplicated
print(json.dumps(dict(same_element_parents=len(same),independent_exists_parents=len(independent),different_parents=len(set(independent)-set(same)),actual_leaf_occurrences=logical,explicit_cartesian_rows=cartesian,leaf_size_sum=rawsum,cartesian_size_sum=duplicated,cross_context_pairs=explicit,incorrect_zip_pairs=zipped)))
