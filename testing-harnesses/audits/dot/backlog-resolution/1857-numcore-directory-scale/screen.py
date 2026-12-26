import hashlib,json,struct,bisect,random
from pathlib import Path
base=Path('/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/resume0216/ma4168/data')
for p in sorted(base.glob('*.safetensors')):
 h=hashlib.sha256()
 with p.open('rb') as f:
  size=struct.unpack('<Q',f.read(8))[0];header=json.loads(f.read(size));f.seek(0)
  for chunk in iter(lambda:f.read(1<<20),b''):h.update(chunk)
 data0=size+8
 rows=sorted((data0+int(t['data_offsets'][0]),data0+int(t['data_offsets'][1])) for k,t in header.items() if k!='__metadata__')
 ends=[x[1] for x in rows];length=p.stat().st_size
 rng=random.Random(75);q=[rng.randrange(max(1,length-4096)) for _ in range(4096)]
 counts=[bisect.bisect_right(ends,x) for x in q]
 g=0;prev=0
 for a,b in rows:
  if a<prev:raise ValueError('overlap')
  g+=a-prev;prev=b
 g+=length-prev
 print(json.dumps(dict(name=p.name,sha256=h.hexdigest(),size=length,tensors=len(rows),gaps=g,random_4KiB_prefix_scan_mean=sum(counts)/len(counts),random_4KiB_prefix_scan_p95=sorted(counts)[int(.95*len(counts))],max_scan=max(counts),anchor64_count=(len(rows)+63)//64,anchor64_residual_mean=sum(x%64 for x in counts)/len(counts))))
