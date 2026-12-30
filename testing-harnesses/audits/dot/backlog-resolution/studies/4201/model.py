import pathlib,sys,json,gzip,hashlib,heapq,struct,tempfile,itertools,time,collections,random,bisect,pyarrow as pa
base=pathlib.Path(sys.argv[1]);long=pathlib.Path(sys.argv[2]);target=pathlib.Path(sys.argv[3])
mf=json.loads(pathlib.Path('studies/4196/out/result.json').read_text());previous=json.loads(pathlib.Path('studies/4199/out/page-16384.json').read_text())
src=pathlib.Path('studies/4198/model.py').read_text();exec(src[src.index('def u('):src.index('results=[];tokens={')])
def source(f):return (long if f['name'].startswith(('chicken-','insect-')) else base)/f['name']
def headers(f):
 path=source(f)
 with path.open('rb') as stream:assert hashlib.file_digest(stream,'sha256').hexdigest()==f['wireSHA']
 h=hashlib.sha256()
 def lines():
  with (gzip.open(path,'rb') if path.name.endswith('.gz') else path.open('rb')) as r:
   buf=b'';pos=0;eof=False
   while True:
    a=buf.find(b'\n',pos);b=buf.find(b'\r',pos)
    ends=[x for x in (a,b) if x>=0]
    if ends:
     end=min(ends);n=end+1
     if buf[end]==13:
      if n==len(buf) and not eof:
       more=r.read(65536);buf=buf[pos:]+more;pos=0;eof=not more
       continue
      if n<len(buf) and buf[n]==10:n+=1
     line=buf[pos:n];pos=n;h.update(line);yield line.rstrip(b'\r\n');continue
    if eof:
     if pos<len(buf):line=buf[pos:];h.update(line);yield line
     return
    rest=buf[pos:];more=r.read(65536);buf=rest+more;pos=0;eof=not more
  return
 it=iter(lines());n=0
 for head in it:
  assert head.startswith(b'@');key=head[1:];seq=0;sl=0
  while True:
   line=next(it)
   if line.startswith(b'+'):break
   seq+=len(line);sl+=1
  assert sl and (len(line)==1 or line[1:]==key)
  ql=0;ln=0
  while ln<seq or ql==0:ln+=len(next(it));ql+=1
  assert ln==seq
  yield key,n;n+=1
 assert n==f['records'] and h.hexdigest()==f['rawSHA'],(f['name'],n,h.hexdigest())
def rec_bytes(key,ordinal):return struct.pack('>IQ',len(key),ordinal)+key
def read_run(path):
 with path.open('rb') as p:
  while True:
   h=p.read(12)
   if not h:return
   assert len(h)==12
   n,o=struct.unpack('>IQ',h);b=p.read(n);assert len(b)==n;yield b,o
def write_run(path,rows):
 n=0;h=hashlib.sha256()
 with path.open('wb') as p:
  for key,o in rows:b=rec_bytes(key,o);p.write(b);h.update(b);n+=len(b)
 return n,h.hexdigest()
result=[]
for f in mf:
 start=time.perf_counter();limit=1<<20;maxRows=8192
 with tempfile.TemporaryDirectory(dir=target) as d:
  d=pathlib.Path(d);runs=[];batch=[];payload=0;peak=0;peakRows=0;written=0;read=0;idx=0
  def flush():
   global batch,payload,idx,written
   if not batch:return
   batch.sort();p=d/f'run{idx}';idx+=1
   n,h=write_run(p,batch);runs.append(p);written+=n;batch=[];payload=0
  for k,o in headers(f):
   cost=len(k)+12
   if batch and (payload+cost>limit or len(batch)>=maxRows):flush()
   assert cost<=limit
   batch.append((k,o));payload+=cost;peak=max(peak,payload);peakRows=max(peakRows,len(batch))
  flush();initial=len(runs);passes=0
  while len(runs)>1:
   nxt=[]
   for at in range(0,len(runs),8):
    v=runs[at:at+8]
    if len(v)==1:nxt+=v;continue
    p=d/f'run{idx}';idx+=1;read+=sum(q.stat().st_size for q in v)
    n,h=write_run(p,heapq.merge(*(read_run(q) for q in v)));written+=n;nxt.append(p)
    for q in v:q.unlink()
   runs=nxt;passes+=1
  final=runs[0];read+=final.stat().st_size
  h=hashlib.sha256();pages=[];first=[];prev=b'';page=bytearray();ordCount=0
  for key,g in itertools.groupby(read_run(final),key=lambda x:x[0]):
   ords=[o for k,o in g]
   for o in ords:h.update(rec_bytes(key,o));ordCount+=1
   q=row(key,ords,prev)
   if page and len(page)+len(q)>16384:pages.append(bytes(page));page=bytearray();prev=b'';q=row(key,ords,prev)
   if not page:first.append(key)
   page+=q;prev=key
  if page:pages.append(bytes(page))
  assert ordCount==f['records']
  compressed=[pa.compress(p,'zstd').to_pybytes() for p in pages]
  directory=b''.join(u(len(k))+k+u(len(p))+u(len(c)) for k,p,c in zip(first,pages,compressed))
  zsum=sum(map(len,compressed));dz=z(directory);wall=time.perf_counter()-start
  expected=next(q for q in previous['files'] if q['file']==f['name'])
  assert zsum==expected['pageZstd'] and dz==expected['dirZstd'] and len(pages)==expected['pages']
  # Independent materialized comparator done after external phase.
  allrows=sorted(headers(f));oracle=hashlib.sha256()
  for k,o in allrows:oracle.update(rec_bytes(k,o))
  assert oracle.hexdigest()==h.hexdigest()
  rng=random.Random(4201);queries=0
  for k,o in [allrows[rng.randrange(len(allrows))] for _ in range(64)]:
   ix=bisect.bisect_right(first,k)-1;page=pa.decompress(compressed[ix],len(pages[ix]),'zstd').to_pybytes();assert o in page_decode(page)[k];queries+=1
  result.append(dict(file=f['name'],records=ordCount,initialRuns=initial,mergePasses=passes,peakRunSerializedBytes=peak,peakRows=peakRows,writtenRunBytes=written,readRunBytes=read,sortedSHA=h.hexdigest(),pageBytes=zsum,dirBytes=dz,queries=queries,externalWallSeconds=wall))
print(json.dumps(result,indent=2))
