import pathlib,sys,csv,json,base64,hashlib,struct,tempfile
import pandas as pd,pyarrow as pa,pyarrow.parquet as pq
root=pathlib.Path(sys.argv[1]);src=pathlib.Path(sys.argv[2]);root.mkdir(exist_ok=True)
assert hashlib.sha256(src.read_bytes()).hexdigest()=='caeb10d97cf2946792f7f2b4e28b692c655bb6c5f0a8e048ea3625b538266dd3'
df=pd.read_csv(src,usecols=['iata','latitude','longitude','state']);n=len(df)
s=pathlib.Path('studies/3250/bloom-project.py').read_text();s=s[:s.index('import ctypes,random')].replace("not in (b'pandas',b'geo')","not in (b'geo',)");exec(s)
# Full DataFrame index semantics; materialized physical range and MultiIndex controls.
cases=[]
for mode,ix,preserve in [('default',pd.RangeIndex(n),None),('positive',pd.RangeIndex(-200,-200+3*n,3,name='station-id'),None),('negative',pd.RangeIndex(10000,10000-5*n,-5,name='descending'),None),('physical-range',pd.RangeIndex(-200,-200+3*n,3,name='station-id'),True),('multi',pd.MultiIndex.from_arrays([df['state'].fillna('NA'),range(n)],names=['region','station']),None)]:
 d=df.copy();d.index=ix;t=pa.Table.from_pandas(d,preserve_index=preserve);p=root/(mode+'.parquet')
 pq.write_table(t,p,row_group_size=256,compression='zstd',write_page_checksum=True,write_page_index=True)
 f=pq.ParquetFile(p,page_checksum_verification=True);assert f.read().to_pandas().equals(d)
 m=f.metadata.metadata;embedded=pa.ipc.read_schema(pa.BufferReader(base64.b64decode(m[b'ARROW:schema'])));assert embedded.metadata[b'pandas']==m[b'pandas']
 cases.append(dict(mode=mode,file=p.name,sha=sha(p.read_bytes()),bytes=p.stat().st_size,rows=n,groups=f.metadata.num_row_groups,index_columns=json.loads(m[b'pandas'])['index_columns'],embedded_copy=True))
results=[]
def idxsha(i):return hashlib.sha256(repr(list(i)).encode()).hexdigest()
def refooter(p,metadata):
 b=p.read_bytes();n=struct.unpack_from('<I',b,len(b)-8)[0];r=Reader(b,len(b)-8-n);f=r.st();kvs=val(f,5)[1]
 for kv in kvs:
  k=val(kv,1)
  if k in metadata:setv(kv,2,metadata[k])
 raw=st(f);return b[:len(b)-8-n]+raw+struct.pack('<I',len(raw))+b'PAR1'
with tempfile.TemporaryDirectory(prefix='zs-pandas-subset3266-',dir='/tmp') as tmp:
 for case in cases:
  p=root/case['file'];f=pq.ParquetFile(p,page_checksum_verification=True);d=f.read().to_pandas();g=f.metadata.num_row_groups
  for sel in [[],[2,3],[0,2,5],[3,1],list(range(g))]:
   q=pathlib.Path(tmp)/'projection.parquet';wire=project(p,sel,q)
   inds=[k for i in sel for k in range(i*256,min((i+1)*256,n))];expect=d.iloc[inds];actual=pq.ParquetFile(q,page_checksum_verification=True).read().to_pandas()
   same_values=actual.reset_index(drop=True).equals(expect.reset_index(drop=True));assert same_values
   row=dict(mode=case['mode'],selected=sel,rows=len(inds),expected_index_sha=idxsha(expect.index),baseline_index_sha=idxsha(actual.index),baseline_exact=actual.equals(expect),baseline_index_type=type(actual.index).__name__,external_projection_sha=wire['sha'])
   if case['mode'] in ['default','positive','negative'] and (not inds or inds==list(range(inds[0],inds[0]+len(inds)))):
    original=f.metadata.metadata;meta=json.loads(original[b'pandas']);desc=meta['index_columns'][0];start=desc['start']+(inds[0] if inds else 0)*desc['step'];desc['start']=start;desc['stop']=start+len(inds)*desc['step'];raw=json.dumps(meta,separators=(',',':')).encode()
    schema=pa.ipc.read_schema(pa.BufferReader(base64.b64decode(original[b'ARROW:schema'])));schema=schema.with_metadata({**schema.metadata,b'pandas':raw})
    data=refooter(q,{b'pandas':raw,b'ARROW:schema':base64.b64encode(schema.serialize().to_pybytes())});q.write_bytes(data)
    got=pq.ParquetFile(q,page_checksum_verification=True).read().to_pandas();assert got.equals(expect) and got.index.name==expect.index.name
    row['corrected_contiguous_exact']=True;row['corrected_index_sha']=idxsha(got.index);row['corrected_sha']=sha(data)
   results.append(row)
print(json.dumps(dict(pandas=pd.__version__,arrow=pa.__version__,sources=cases,projections=results),indent=2))
