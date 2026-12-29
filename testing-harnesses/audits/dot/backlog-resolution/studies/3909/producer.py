import pathlib,sys,re,json,hashlib,struct
import pyarrow as pa,pyarrow.parquet as pq
import fastparquet
from fastparquet import cencoding
base=pathlib.Path(sys.argv[1]);base.mkdir(parents=True,exist_ok=True)
src=pathlib.Path('/tmp/zs-base235/zeros3.go').read_bytes();assert hashlib.sha256(src).hexdigest()=='f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69'
lines=[re.findall(r'[\w]+|[^\w\s]',x) for x in src.decode().splitlines()]
N=16384;C=16
arrays=[]
for col in range(C):
 shift,slot=divmod(col,8)
 values=[]
 for row in range(N):
  ts=lines[(row*11+shift*19)%len(lines)]
  values.append(ts[slot] if slot<len(ts) else None)
 arrays.append(pa.array(values,type=pa.string()))
table=pa.table(arrays,names=[f'token{c:03d}' for c in range(C)])
result=[]
for mode in ('plain','mixed'):
 path=base/f'{mode}.parquet'
 pq.write_table(table,path,row_group_size=8192,data_page_size=1024,write_batch_size=128,use_dictionary=False if mode=='plain' else [f'token{c:03d}'for c in range(0,C,2)],compression='snappy',write_page_index=True,write_statistics=True,data_page_version='2.0',version='2.6')
 raw=path.read_bytes();pf=pq.ParquetFile(path);assert pf.read().equals(table)
 fp=fastparquet.ParquetFile(path)
 scopes=[]
 for g,rg in enumerate(fp.row_groups):
  for c,z in enumerate(rg.columns):
   off,ln=z.offset_index_offset,z.offset_index_length
   assert 0<=off<off+ln<=len(raw)
   idx=cencoding.ThriftObject.from_buffer(raw[off:off+ln],'OffsetIndex')
   loc=idx.page_locations
   assert len(loc)>1 and loc[0].first_row_index==0
   scopes.append(dict(group=g,col=c,pages=len(loc),offset=off,length=ln,sha=hashlib.sha256(raw[off:off+ln]).hexdigest(),first=[dict(offset=x.offset,length=x.compressed_page_size,first=x.first_row_index) for x in loc[:4]]))
 result.append(dict(file=path.name,sha=hashlib.sha256(raw).hexdigest(),size=len(raw),footer=pf.metadata.serialized_size,rows=N,cols=C,groups=pf.metadata.num_row_groups,scopes=scopes))
print(json.dumps(result,sort_keys=True,separators=(',',':')))
