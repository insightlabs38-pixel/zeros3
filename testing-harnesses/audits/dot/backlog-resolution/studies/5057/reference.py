import pathlib,json,hashlib,struct,zlib,sys
from pyroaring import BitMap64
import pyarrow as pa,pyarrow.parquet as pq,pyarrow.compute as pc
import numpy as np
r=pathlib.Path(__file__).resolve().parents[2];src=pathlib.Path(sys.argv[1]);raw=(r/'fixtures/puffin5045/mixed-generated.puffin').read_bytes()
refs=[json.loads(l) for l in (r/'studies/5045/out/reference.jsonl').read_text().splitlines() if json.loads(l)['kind']=='external_producer']
for x in refs:
 family=x['label'].split('-',1)[0]
 if family not in ('owid','go'):continue
 p=src/(family+'-zstd.parquet');q=pq.ParquetFile(p)
 b=raw[x['off']:x['off']+x['length']];assert zlib.crc32(b[4:-4])==struct.unpack('>I',b[-4:])[0]
 dv=BitMap64.deserialize(b[8:-4]);assert len(dv)==x['cardinality']
 off=0
 for g in range(q.num_row_groups):
  t=q.read_row_group(g);n=t.num_rows
  # The schema-evolution descriptor is a model layered on actual source rows.
  # Parent validity comes from an actual nullable column, chosen by measured
  # availability in the existing source schema rather than fabricated nulls.
  candidates=[c for c in t.columns if c.null_count]
  par=(max(candidates,key=lambda c:c.null_count) if candidates else t.columns[0]).is_valid().to_numpy(zero_copy_only=False)
  live=np.ones(n,dtype=np.bool_)
  pos=list(dv.iter_equal_or_larger(off)) if hasattr(dv,'iter_equal_or_larger') else [v for v in dv if v>=off]
  pos=[v for v in pos if v<off+n];live[np.asarray([v-off for v in pos],dtype=np.int64)]=False
  assert len(pos)==dv.range_cardinality(off,off+n)
  flat=pa.repeat(pa.scalar(42,pa.int32()),n)
  # Physical child is absent from evolved schema; null parent still null.
  nested=pa.array(np.full(n,77,dtype=np.int32),mask=~par)
  queries=[('flat_eq',pc.equal(flat,42),np.ones(n,dtype=np.bool_),True),('flat_ne',pc.not_equal(flat,42),np.zeros(n,dtype=np.bool_),False),('flat_null',pc.is_null(flat),np.zeros(n,dtype=np.bool_),False),('flat_not_null',pc.is_valid(flat),np.ones(n,dtype=np.bool_),True),('nested_eq',pc.equal(nested,77),par,None),('nested_null',pc.is_null(nested),~par,None),('nested_ne',pc.not_equal(nested,77),np.zeros(n,dtype=np.bool_),False)]
  for label,a,mask,constant in queries:
   material=pc.fill_null(a,False).to_numpy(zero_copy_only=False)&live
   exact=mask&live;assert np.array_equal(material,exact)
   count=int(np.sum(exact))
   if constant is not None:
    only_count=n-len(pos) if constant else 0;assert count==only_count
   # Distinct count-only proof and exact-position enumeration, not native IO.
   print(json.dumps(dict(source=family,vector=x['label'],group=g,start=off,rows=n,deleted=len(pos),parent_null=int(np.sum(~par)),predicate=label,matched=count,metadata_cardinality_only=constant is not None,exact_row_positions_sha=hashlib.sha256((np.flatnonzero(exact).astype('<u8')+off).tobytes()).hexdigest()),sort_keys=True))
  off+=n
 assert off==sum(q.metadata.row_group(g).num_rows for g in range(q.num_row_groups))
