import pathlib,sys,hashlib,json,base64,tempfile,decimal
import pandas as pd,pyarrow as pa,pyarrow.parquet as pq
root=pathlib.Path(sys.argv[1]);src=pathlib.Path(sys.argv[2]);root.mkdir(exist_ok=True)
assert hashlib.sha256(src.read_bytes()).hexdigest()=='caeb10d97cf2946792f7f2b4e28b692c655bb6c5f0a8e048ea3625b538266dd3'
d=pd.read_csv(src);n=len(d)
df=pd.DataFrame({'station-id':pd.Series(range(n),dtype='Int64'),'iata':pd.Series(d.iata,dtype='string'),'region':pd.Categorical(d.state),'latitude':pd.Series(d.latitude,dtype='Float64'),'timestamp':pd.to_datetime(pd.Series(range(n)),unit='s',utc=True).dt.tz_convert('America/New_York'),'nullable-bool':pd.Series([None if i%19==0 else bool(i%2)for i in range(n)],dtype='boolean'),'value-decimal':[None if i%17==0 else decimal.Decimal(f'{v:.6f}')for i,v in enumerate(d.latitude)],'coords':[[float(x),float(y)]if i%23 else None for i,(x,y) in enumerate(zip(d.latitude,d.longitude))],'detail':[{'city':str(x),'longitude':float(y)}if i%37 else None for i,(x,y) in enumerate(zip(d.city,d.longitude))]})
rows=[]
for mode,name,start,step in [('collision','station-id',-123,7),('numeric',2026,10000,-3)]:
 x=df.copy();x.index=pd.RangeIndex(start,start+step*n,step,name=name)
 t=pa.Table.from_pandas(x,preserve_index=None);p=root/(mode+'.parquet');pq.write_table(t,p,row_group_size=256,compression='zstd',write_page_index=True,write_page_checksum=True)
 f=pq.ParquetFile(p,page_checksum_verification=True);s=f.schema_arrow;got=f.read().to_pandas();pd.testing.assert_frame_equal(got,x,check_dtype=True)
 m=f.metadata.metadata;inner=pa.ipc.read_schema(pa.BufferReader(base64.b64decode(m[b'ARROW:schema'])));assert inner.metadata[b'pandas']==m[b'pandas']
 rows.append(dict(mode=mode,file=p.name,sha=hashlib.sha256(p.read_bytes()).hexdigest(),rows=n,groups=f.metadata.num_row_groups,bytes=p.stat().st_size,fields=[dict(name=z.name,type=str(z.type),nullable=z.nullable)for z in s],index_columns=json.loads(m[b'pandas'])['index_columns']))
print(json.dumps(rows,indent=2))
