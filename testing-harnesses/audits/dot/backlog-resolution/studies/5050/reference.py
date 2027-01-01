import bisect,hashlib,json,pathlib,random,struct,sys,time,zlib,itertools
import pyarrow.parquet as pq
from pyroaring import BitMap64
r=pathlib.Path(__file__).resolve().parents[2];src=pathlib.Path(sys.argv[1]);fixtures=r/'fixtures/puffin5045'
refs=[json.loads(l) for l in (r/'studies/5045/out/reference.jsonl').read_text().splitlines() if json.loads(l)['kind']=='external_producer']
b=(fixtures/'mixed-generated.puffin').read_bytes()
def digest(v):return hashlib.sha256(b''.join(struct.pack('<Q',x) for x in v)).hexdigest()
def blob_size(v):
 v.run_optimize();return len(v.serialize())+12
by_family={}
for x in refs:
 q=b[x['off']:x['off']+x['length']];assert struct.unpack('>I',q[:4])[0]+8==len(q) and zlib.crc32(q[4:-4])==struct.unpack('>I',q[-4:])[0]
 m=BitMap64.deserialize(q[8:-4]);vals=list(m);assert len(vals)==x['cardinality'] and digest(vals)==x['position_sha']
 label=x['label'];family=label.split('-',1)[0]
 if family in ('owid','go'):
  file=src/(family+'-zstd.parquet');p=pq.ParquetFile(file);bounds=[0]
  for i in range(p.num_row_groups):bounds.append(bounds[-1]+p.metadata.row_group(i).num_rows)
  groups=list(zip(bounds,bounds[1:]));by_family.setdefault(family,[]).append((x,m,vals))
  all_rows=bounds[-1]
 else:
  all_rows=max(vals,default=0)+1;groups=[(0,min(all_rows,65536)),(max(0,all_rows-64),all_rows)]
 rng=random.Random(5050);qrs=groups.copy()
 for i in range(256):
  lo=rng.randrange(max(all_rows,1));hi=min(all_rows,lo+rng.choice([1,16,256,4096,65536,1<<24]))
  if hi>=lo:qrs.append((lo,hi))
 # Native library count compared with sorted ordinal oracle; no decoding of values for the query.
 got=[m.range_cardinality(lo,hi) for lo,hi in qrs];expected=[bisect.bisect_left(vals,hi)-bisect.bisect_left(vals,lo) for lo,hi in qrs];assert got==expected,label
 start=time.perf_counter_ns()
 for _ in range(8):
  for lo,hi in qrs:m.range_cardinality(lo,hi)
 count_ns=(time.perf_counter_ns()-start)/(8*len(qrs))
 counts=got[:len(groups)];whole=sum(n==hi-lo for n,(lo,hi) in zip(counts,groups));untouched=sum(n==0 for n in counts)
 print(json.dumps(dict(kind='range',label=label,queries=len(qrs),groups=len(groups),whole_deleted=whole,untouched=untouched,partial=len(groups)-whole-untouched,positions=len(vals),vector_bytes=x['length'],flat_uint64_bytes=len(vals)*8,parquet_bytes=x['parquet_position_wire'],mean_count_ns=round(count_ns,1),source_sha=x['position_sha']),sort_keys=True),flush=True)
for family,entries in sorted(by_family.items()):
 for (a,m,x),(b,n,y) in itertools.combinations(entries,2):
  u=m|n;expected=sorted(set(x)|set(y));assert list(u)==expected
  independent=a['length']+b['length'];size=blob_size(u)
  print(json.dumps(dict(kind='union',family=family,a=a['label'],b=b['label'],left=len(x),right=len(y),overlap=len(x)+len(y)-len(expected),union=len(expected),old_two_blobs=independent,merged_blob=size,position_sha=digest(expected)),sort_keys=True),flush=True)
