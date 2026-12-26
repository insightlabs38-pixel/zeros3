import pathlib,struct,zlib,json,random,hashlib
import pyarrow.parquet as pq
from pyroaring import BitMap64
d=pathlib.Path(__file__).parent/"data";d.mkdir(exist_ok=True)
rows=[]
def spans(xs):
 out=[]
 for v in sorted(set(xs)):
  if out and out[-1][1]==v:out[-1][1]=v+1
  else:out.append([v,v+1])
 return out
def add(name,path,rs,parquet=0):
 bm=BitMap64()
 for a,b in rs:bm.add_range(a,b)
 bm.run_optimize()
 v=b"\xd1\xd3\x39\x64"+bm.serialize()
 blob=struct.pack(">I",len(v))+v+struct.pack(">I",zlib.crc32(v))
 (d/f"{name}.external.dv").write_bytes(blob)
 rows.append(dict(Name=name,Path=path,Ranges=rs,Count=len(bm),ParquetBytes=parquet,external_sha256=hashlib.sha256(blob).hexdigest()))
for p in sorted(pathlib.Path("/tmp/zs-resume/studies/1936/data/output").glob("*position-deletes.parquet")):
 t=pq.read_table(p);paths=set(t["file_path"].to_pylist());pos=t["pos"].to_pylist()
 assert pos==sorted(pos) and len(set(pos))==len(pos) and len(paths)<=1
 add(p.name.removesuffix("-position-deletes.parquet"),next(iter(paths),"s3://empty/reference.parquet"),spans(pos),p.stat().st_size)
rng=random.Random(1959)
add("sparse","s3://test/sparse",spans(rng.sample(range(3_000_000),8192)))
add("dense-bitset","s3://test/dense",spans(range(0,65536,2)))
add("million-contiguous","s3://test/million",[[123,1_000_123]])
add("wide-boundaries","s3://test/wide",[[0,1],[65534,65538],[(1<<32)-3,(1<<32)+4],[(1<<48)+8,(1<<48)+13],[(1<<63)-3,1<<63]])
add("mixed","s3://test/mixed",spans(list(range(5,100,10))+list(range(65536,70000))+list(range(131072,196608,3))+[3*65536+5]))
(d/"manifest.json").write_text(json.dumps(rows,indent=2)+"\n")
print("actual and control independent producer blobs",len(rows))
