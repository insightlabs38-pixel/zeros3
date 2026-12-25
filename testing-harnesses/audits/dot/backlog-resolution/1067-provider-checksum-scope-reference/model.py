import hashlib,base64,json,pathlib,time,zlib,sys
sources=[pathlib.Path('/tmp/zs-oci1057-corpus/a77ffc89b04d40ee726adf82bcd567d10582fca827895f83b20bda61043c4ae7.gz'),pathlib.Path('/tmp/zs-oci1055-corpus/0e427c87cfcbd2628f9779860e52122099c00eeb3d7ceb57e50533615584e4ff.zst')]
out=[]
for p in sources:
 d={}
 for part in (5<<20,8<<20,16<<20,32<<20):
  start=time.perf_counter_ns(); whole=hashlib.sha256();crc=0;parts=[];n=0
  with p.open('rb') as f:
   while (b:=f.read(part)):
    whole.update(b);crc=zlib.crc32(b,crc);n+=len(b)
    parts.append(hashlib.sha256(b).digest())
  full=whole.hexdigest();assert full==p.stem
  each=dict(bytes=n,part_bytes=part,parts=len(parts),full_sha256=full,full_crc32_ieee=f'{crc:08x}',composite_sha256=base64.b64encode(hashlib.sha256(b''.join(parts)).digest()).decode()+'-'+str(len(parts)),digest_list_bytes=32*len(parts),processing_ns=time.perf_counter_ns()-start)
  d[str(part)]=each
 assert len({x['full_sha256'] for x in d.values()})==1 and len({x['full_crc32_ieee'] for x in d.values()})==1
 out.append(dict(source=p.name,variants=d,distinct_composite=len({x['composite_sha256'] for x in d.values()})))
print(json.dumps(out,indent=2))
