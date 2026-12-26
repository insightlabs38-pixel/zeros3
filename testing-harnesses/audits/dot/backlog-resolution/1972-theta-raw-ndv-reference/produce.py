import pyarrow.parquet as pq, pathlib,struct,json,hashlib
d=pathlib.Path(__file__).parent/"data"
base=pathlib.Path('/tmp/zs-resume/studies')
files=[(base/"1936/data"/f"{n}-{v}.parquet",c) for n in ["stable-edit","actual-near","actual-major"] for v in ["old","new"] for c in ["line","size"]]
files += [(p,"value") for p in sorted((base/"1926/data").glob("*.parquet"))][:7]
rows=[]
for i,(p,col) in enumerate(files):
 f=pq.ParquetFile(p);name=f"{i:02d}-{p.stem}-{col}";out=d/(name+".bin");count=null=empty=0
 with out.open("wb") as w:
  for batch in f.iter_batches(columns=[col],batch_size=256):
   for x in batch.column(0).to_pylist():
    if x is None:null+=1;continue
    if isinstance(x,int):x=struct.pack("<i",x)
    if not isinstance(x,bytes):raise ValueError(type(x))
    empty+=not x;count+=1;w.write(struct.pack("<I",len(x)));w.write(x)
 rows.append(dict(name=name,source=str(p.relative_to(base)),column=col,source_sha=hashlib.sha256(p.read_bytes()).hexdigest(),rows=count,nulls=null,empty=empty,stream_sha=hashlib.sha256(out.read_bytes()).hexdigest(),stream_bytes=out.stat().st_size))
# Controlled empty, single, all lengths 1–95, high-byte/zero-byte raw encodings.
for n,vals in [('empty',[]),('single',[b'\x00\xffx']*13),('tail-widths',[bytes((j*37+i)%256 for j in range(i)) for i in range(1,96)])]:
 p=d/(n+'.bin');p.write_bytes(b''.join(struct.pack('<I',len(x))+x for x in vals));rows.append(dict(name=n,rows=len(vals),stream_sha=hashlib.sha256(p.read_bytes()).hexdigest(),stream_bytes=p.stat().st_size))
(d/'manifest.json').write_text(json.dumps(rows,indent=2)+'\n');print(len(rows),"streams with exact source bytes")
