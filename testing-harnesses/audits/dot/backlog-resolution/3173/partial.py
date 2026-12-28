import pathlib,sys,json,hashlib,struct,math,pyarrow as pa,pyarrow.parquet as pq
class Geo(pa.ExtensionType):
 def __init__(self):super().__init__(pa.binary(),'geoarrow.wkb')
 def __arrow_ext_serialize__(self):return b'{}'
 @classmethod
 def __arrow_ext_deserialize__(self,st,ser):return cls()
p=pathlib.Path(sys.argv[1])/'partial.parquet'
def point(x,y):return struct.pack('<BIdd',1,1,x,y)
# Controlled partial geometry, explicit NaN axis is not inferred as zero.
groups=[[point(float('nan'),1),point(5,5),None],[point(float('nan'),float('nan')),None]]
schema=pa.schema([('geometry',Geo())])
with pq.ParquetWriter(p,schema,compression='zstd',store_schema=False,use_dictionary=False,write_statistics=False) as w:
 for values in groups:
  a=pa.ExtensionArray.from_storage(Geo(),pa.array(values,type=pa.binary()));w.write_table(pa.table({'geometry':a},schema=schema))
f=pq.ParquetFile(p,arrow_extensions_enabled=False);stats=[]
for i,g in enumerate(groups):
 assert f.read_row_group(i)['geometry'].to_pylist()==g
 stats.append(f.metadata.row_group(i).column(0).to_dict()['geo_statistics'])
print(json.dumps(dict(file=p.name,sha=hashlib.sha256(p.read_bytes()).hexdigest(),bytes=p.stat().st_size,groups=[len(x) for x in groups],declared=stats),indent=2))
