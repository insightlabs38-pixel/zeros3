"""Actual NOAA predicate/range-selected ALP vector accesses and bounded page-cache accounting.
No simulated algorithm is called a native performance result.
"""
import pathlib,sys,json,struct,hashlib,collections,bisect,random,statistics
import pyarrow as pa,pyarrow.parquet as pq
from fastparquet import cencoding
base=pathlib.Path(__file__).resolve().parents[1]
r=json.loads((base/'3947/out/result.json').read_text())
t=pq.read_table(base/'3947/out/observations-derived.parquet')
cols=[c.to_pylist() for c in t.columns];nr=t.num_rows
sha=lambda v:hashlib.sha256(v).hexdigest()
def geometry(directory,group):
 raw,comp=[next(f for f in r['files']if f['group']==group and f['encoding']=='alp' and f['codec']==c)for c in ('uncompressed','zstd(3)')]
 a=(directory/raw['file']).read_bytes();b=(directory/comp['file']).read_bytes()
 assert sha(a)==raw['sha']and sha(b)==comp['sha']
 pages={};mapping={};ords=collections.Counter()
 for p,q in zip(raw['pages'],comp['pages']):
  assert all(p[k]==q[k]for k in ('g','c','start','end'))
  groupbase=p['g']*group;k=(p['g'],p['c']);ordinal=ords[k];ords[k]+=1;pk=(*k,ordinal)
  x=a[p['offset']:p['offset']+p['length']];y=b[q['offset']:q['offset']+q['length']]
  h=cencoding.ThriftObject.from_buffer(x,'PageHeader');u=cencoding.ThriftObject.from_buffer(y,'PageHeader');hx,hy=h.to_bytes(),u.to_bytes()
  bb=x[len(hx):];compressed=y[len(hy):];assert pa.Codec('zstd').decompress(compressed,u.uncompressed_page_size).to_pybytes()==bb
  ndef=struct.unpack_from('<I',bb)[0];at=4+ndef
  indexes=[groupbase+i for i in range(p['start'],p['end'])if cols[p['c']][groupbase+i]is not None]
  if not indexes:continue
  major,flags,lg,n=struct.unpack_from('<BBBi',bb,at);assert major==flags==0 and n==len(indexes)
  vs=1<<lg;count=(n+vs-1)//vs;starts=struct.unpack_from('<'+'I'*count,bb,at+7)
  assert starts[0]==count*4
  pages[pk]=dict(stored=len(y),decoded=len(bb),vectors={})
  for v in range(count):
   start=at+7+starts[v];end=at+7+starts[v+1]if v+1<count else len(bb)
   assert start<end<=len(bb)
   pages[pk]['vectors'][v]=end-start
   for row in indexes[v*vs:(v+1)*vs]:
    assert (p['c'],row)not in mapping;mapping[p['c'],row]=(pk,v)
 assert len(mapping)==sum(len(c)-c.count(None)for c in cols)
 return pages,mapping
def workloads():
 rng=random.Random(3954)
 yield 'uniform-point',[(list(range(8)),[rng.randrange(nr)])for _ in range(512)]
 yield 'locality-point',[(list(range(8)),[rng.randrange(18000,20048)])for _ in range(512)]
 for width in (32,512,8192):
  yield f'range-{width}',[([0,1,2,3],list(range(a,a+width)))for a in [rng.randrange(nr-width)for _ in range(64)]]
 # Actual row selection from original readings; output projection separately.
 hot=[i for i,x in enumerate(cols[0])if x is not None and x>30]
 snow=[i for i,x in enumerate(cols[4])if x is not None and x>0]
 yield 'actual-hot-days',[([0,1,2,3],hot)]
 yield 'actual-snow-days',[([0,1,2,3],snow)]
def price(pages,trace,cap,decoded):
 cache=collections.OrderedDict();used=peak=wire=decode=hits=0
 for pk,v in trace:
  p=pages[pk]
  if pk in cache:
   cache.move_to_end(pk);hits+=1
   if not decoded:decode+=p['decoded']
   continue
  wire+=p['stored'];decode+=p['decoded'];n=p['decoded'] if decoded else p['stored']
  if n>cap:continue
  while used+n>cap:
   _,old=cache.popitem(last=False);used-=old
  cache[pk]=n;used+=n;peak=max(peak,used)
 assert peak<=cap
 return dict(wire=wire,decode=decode,hits=hits,peak=peak)
def price_raw(pages,trace,cap):
 cache=collections.OrderedDict();used=peak=wire=hits=0
 for key in trace:
  pk,v=key;n=pages[pk]['vectors'][v]
  if key in cache:cache.move_to_end(key);hits+=1;continue
  wire+=n
  if n>cap:continue
  while used+n>cap:
   _,old=cache.popitem(last=False);used-=old
  cache[key]=n;used+=n;peak=max(peak,used)
 assert peak<=cap
 return dict(cap=cap,wire=wire,hits=hits,peak=peak)
def run(src):
 out=[]
 for group in (32768,65536):
  pages,mapping=geometry(src,group)
  for name,queries in workloads():
   # Deduplicate exact vector requests within each query. Preserve explicit caller query order;
   # physical order inside a query is ordinary column/range order.
   trace=[];selected=0;rows=0
   for projections,indices in queries:
    unique={}
    for c in projections:
     for i in indices:
      k=mapping.get((c,i))
      if k is not None:unique[k]=True;rows+=1
    trace.extend(unique)
    selected+=sum(pages[pk]['vectors'][v]for pk,v in unique)
   r=dict(group=group,workload=name,queries=len(queries),nonnull_requested_values=rows,vector_requests=len(trace),unique_pages=len({pk for pk,v in trace}),raw_selected_bytes=selected,raw_unique_vector_bytes=sum(pages[pk]['vectors'][v]for pk,v in set(trace)),uncached=price(pages,trace,0,True),caches=[],raw_vector_caches=[])
   for cap in (65536,262144,1048576,4194304):
    for decoded in (False,True):r['caches'].append(dict(cap=cap,decoded=decoded,**price(pages,trace,cap,decoded)))
    r['raw_vector_caches'].append(price_raw(pages,trace,cap))
   out.append(r)
 return out
if __name__=='__main__':print(json.dumps(run(pathlib.Path(sys.argv[1])),sort_keys=True,separators=(',',':')))
