import pathlib,sys,struct,json,hashlib,os,tempfile
import pyarrow as pa,pyarrow.parquet as pq
base=pathlib.Path(sys.argv[1]);root=pathlib.Path(sys.argv[2]);root.mkdir(exist_ok=True)
s=pathlib.Path('studies/3250/bloom-project.py').read_text();exec(s[:s.index('import ctypes,random')])
src=base/'zs-pq-bloom3254'/'airport-zstd.parquet';b=src.read_bytes();assert sha(b)=='a4098b0f2415b6c7a23b781fa6941b6e206a62547d74ad13fdca26877afed8a5'
n=struct.unpack_from('<I',b,len(b)-8)[0];footer=len(b)-8-n;r=Reader(b,footer);meta=r.st();groups=val(meta,4)[1];assert len(groups)==4
p=root/'spread.parquet';span=96<<20;placements=[];at=footer
with p.open('wb')as f:
 f.write(b[:footer])
 for gi in [0,3]:
  if gi==3:at=footer+span
  f.seek(at)
  for ci,c in enumerate(val(groups[gi],1)[1]):
   old,z=val(c,4),val(c,5);raw=b[old:old+z];assert len(raw)==z
   setv(c,4,at);f.write(raw);placements.append(dict(group=gi,column=ci,old=old,new=at,bytes=z,sha=sha(raw)));at+=z
 ft=st(meta);f.write(ft+struct.pack('<I',len(ft))+b'PAR1')
a=pq.ParquetFile(src,page_checksum_verification=True);z=pq.ParquetFile(p,page_checksum_verification=True);assert z.read().equals(a.read())
with tempfile.TemporaryDirectory(prefix='zs-pqspread3283-',dir='/tmp')as t:
 q=project(p,[0,3],pathlib.Path(t)/'project.parquet')
stat=p.stat();print(json.dumps(dict(source=src.name,source_sha=sha(b),file=p.name,sha=sha(p.read_bytes()),logical_bytes=stat.st_size,allocated_bytes=stat.st_blocks*512,spans=placements,selected=[0,3],selected_index_bytes=sum(x['bytes']for x in placements),index_spread=placements[-1]['new']+placements[-1]['bytes']-placements[0]['new'],external_projection=q),indent=2))
