from pathlib import Path
import sys,hashlib,json
from fastavro import writer,reader,__version__
import backports.zstd
out=Path(sys.argv[1]);out.mkdir(parents=True,exist_ok=True)
src=Path('/tmp/zs-base227/zeros3.go').read_bytes()
elf=Path('/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/go').read_bytes()
schema={'type':'record','name':'row','fields':[{'name':'id','type':'long','field-id':1},{'name':'name','type':'string','field-id':2},{'name':'payload','type':'bytes','field-id':3}]}
meta=[]
for name,raw,scan in [('source-small',src[:512<<10],64<<10),('source-wide',src[:4<<20],1<<20),('ELF-wide',elf[:4<<20],4<<20),('source-repeat',src[1000:1000+16384]*64,1<<20)]:
 items=[{'id':i,'name':name,'payload':raw[at:at+1024]} for i,at in enumerate(range(0,len(raw),1024))]
 for codec in ['null','zstandard']:
  p=out/(name+'.'+codec+'.avro')
  with p.open('wb') as f:writer(f,schema,items,codec=codec,sync_interval=scan,sync_marker=hashlib.sha256(name.encode()).digest()[:16])
  with p.open('rb') as f:got=list(reader(f));assert got==items
  meta.append({'name':name,'codec':codec,'file':p.name,'bytes':p.stat().st_size,'sha':hashlib.sha256(p.read_bytes()).hexdigest(),'records':len(items),'source_sha':hashlib.sha256(raw).hexdigest(),'sync_interval':scan})
print(json.dumps({'fastavro':__version__,'backports_zstd':'1.9.0','fixtures':meta},sort_keys=True))
