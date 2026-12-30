import pathlib,sys,json,gzip,hashlib,random
root=pathlib.Path(sys.argv[1]);long=pathlib.Path(sys.argv[2]);rows=[]
for source,manifest in [(root,'studies/4141/out/source.sha256'),(long,'studies/4144/out/source.sha256')]:
 for line in pathlib.Path(manifest).read_text().splitlines():
  h,name=line.split()[:2]
  if not name.endswith('.gz') and name not in ('wrapping_original_sanger.fastq','zero_length.fastq','example_dos.fastq'):continue
  p=(source/name).read_bytes();assert hashlib.sha256(p).hexdigest()==h
  raw=gzip.decompress(p) if name.endswith('.gz') else p
  lines=raw.splitlines(keepends=True);i=0;offset=0;records=[]
  def get():
   global i,offset
   a=lines[i];i+=1;offset+=len(a);return a.rstrip(b'\r\n')
  while i<len(lines):
   first=offset;head=get();assert head.startswith(b'@')
   seq=[]
   while True:
    a=get()
    if a.startswith(b'+'):break
    seq.append(a)
   assert seq and (len(a)==1 or a[1:]==head[1:])
   n=sum(map(len,seq));size=0;qlines=0
   while size<n or qlines==0:
    q=get();size+=len(q);qlines+=1;assert size<=n
   assert size==n
   records.append((first,offset-first))
  assert offset==len(raw)
  rng=random.Random(4196);sample=sorted(set([0,len(records)//2,len(records)-1]+[rng.randrange(len(records)) for _ in range(128)]))
  xs=[]
  for ord in sample:
   a,n=records[ord];xs.append(dict(ordinal=ord,offset=a,size=n,sha=hashlib.sha256(raw[a:a+n]).hexdigest()))
  rows.append(dict(name=name,wireSHA=h,rawSHA=hashlib.sha256(raw).hexdigest(),rawBytes=len(raw),records=len(records),samples=xs))
print(json.dumps(rows,separators=(',',':')))
