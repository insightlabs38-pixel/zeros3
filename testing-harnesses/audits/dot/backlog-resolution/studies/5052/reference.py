import json,random,struct,hashlib,pathlib,sys,bisect,zlib
from pyroaring import BitMap64
import pyarrow.parquet as pq
r=pathlib.Path(__file__).resolve().parents[2];f=r/'fixtures/puffin5045';src=pathlib.Path(sys.argv[1])
refs=[json.loads(l) for l in (r/'studies/5045/out/reference.jsonl').read_text().splitlines() if json.loads(l)['kind']=='external_producer']
b=(f/'mixed-generated.puffin').read_bytes()
for x in refs:
 raw=b[x['off']:x['off']+x['length']];assert zlib.crc32(raw[4:-4])==struct.unpack('>I',raw[-4:])[0]
 m=BitMap64.deserialize(raw[8:-4]);vals=list(m);assert hashlib.sha256(b''.join(struct.pack('<Q',i) for i in vals)).hexdigest()==x['position_sha']
 family=x['label'].split('-',1)[0]
 top=max(vals,default=0)+1;groups=[]
 if family in ('owid','go'):
  p=pq.ParquetFile(src/(family+'-zstd.parquet'));a=0
  for i in range(p.num_row_groups):
   z=a+p.metadata.row_group(i).num_rows;groups.append((a,z));a=z
  top=a
 rng=random.Random(5052)
 qs=groups+[(0,0),(0,1),(0,1<<63),(1<<63,1<<63),((1<<63)-1,1<<63)]
 for pos in [0,1,63,64,65535,65536,65537,1<<32,top]:
  for delta in [0,1,16,63,64,1024,65536]:
   qs.append((max(0,pos-delta),min(1<<63,pos+delta)))
 for i in range(256):
  a=rng.randrange(max(top,1));z=min(1<<63,a+rng.choice([0,1,16,64,256,4096,65536,1<<24,1<<32]));qs.append((a,z))
 qs=sorted(set(qs))
 got=[m.range_cardinality(a,z) for a,z in qs]
 exp=[bisect.bisect_left(vals,z)-bisect.bisect_left(vals,a) for a,z in qs];assert got==exp,x['label']
 print(json.dumps(dict(label=x['label'],file=x['file'],off=x['off'],length=x['length'],cardinality=len(vals),position_sha=x['position_sha'],queries=[[a,z,v] for (a,z),v in zip(qs,got)]),sort_keys=True))
