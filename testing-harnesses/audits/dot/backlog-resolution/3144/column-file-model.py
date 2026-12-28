import pathlib,sys,json,hashlib,pyarrow as pa,pyarrow.parquet as pq
root=pathlib.Path(sys.argv[1]);root.mkdir();base=pathlib.Path(sys.argv[2]);b=base.read_bytes();meta=next(x for x in json.load(open('studies/3118/out/result.json'))['sources'] if x['file']==base.name);assert hashlib.sha256(b).hexdigest()==meta['wire_sha']
f=pq.ParquetFile(base,arrow_extensions_enabled=False);t=f.read();ids=t['id'].to_pylist();old=t['value'].to_pylist();geom=t['geometry'].to_pylist();assert ids==list(range(len(ids)))
values=old.copy();updated=[13,30,500,501,1000,1077,2001,3000,4095,4096,5000,6001,7000,7800,8100,8191]
for i in updated:values[i]+=1
class Geo(pa.ExtensionType):
 def __init__(self):super().__init__(pa.binary(),'geoarrow.wkb')
 def __arrow_ext_serialize__(self):return b'{}'
 @classmethod
 def __arrow_ext_deserialize__(cls,st,ser):return cls()
g=pa.ExtensionArray.from_storage(Geo(),pa.array(geom,type=pa.binary()))
full=pa.table({'id':pa.array(ids,type=pa.int32()),'value':pa.array(values,type=pa.int16()),'geometry':g})
opts=dict(row_group_size=256,compression='zstd',use_dictionary=False,write_page_index=True,store_schema=False)
p=root/'full.parquet';pq.write_table(full,p,**opts)
# Controlled column-file prototype is ordinary Parquet, explicit base binding,
# no claim of Iceberg format v4 manifests or table support.
schema=pa.schema([pa.field('value',pa.int16(),metadata={b'PARQUET:field_id':b'2'})]);side=pa.Table.from_arrays([pa.array(values,type=pa.int16())],schema=schema)
q=root/'value.parquet';pq.write_table(side,q,**opts)
new=pq.ParquetFile(p,arrow_extensions_enabled=False).read();col=pq.ParquetFile(q,arrow_extensions_enabled=False);assert col.metadata.num_rows==len(ids) and 'field_id=2 value' in str(col.schema)
got=col.read()['value'].to_pylist();assert got==values
delete={30,501,4096,5000,8191};full_live=[(i,v,g) for i,v,g in zip(new['id'].to_pylist(),new['value'].to_pylist(),new['geometry'].to_pylist()) if i not in delete];side_live=[(i,v,g) for i,v,g in zip(ids,got,geom) if i not in delete];assert full_live==side_live
receipt=dict(base=base.name,base_sha=meta['wire_sha'],base_wire=len(b),rows=len(ids),field_id=2,sidecar_wire=q.stat().st_size,sidecar_sha=hashlib.sha256(q.read_bytes()).hexdigest(),full_wire=p.stat().st_size,full_sha=hashlib.sha256(p.read_bytes()).hexdigest(),updates=updated,deleted_positions=sorted(delete),live_rows=len(full_live),ordinary_parquet=True)
print(json.dumps(receipt,indent=2))
