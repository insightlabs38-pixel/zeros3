import pathlib,sys,json,struct,math,hashlib,pyarrow as pa,pyarrow.parquet as pq
root=pathlib.Path(sys.argv[1]);root.mkdir()
class Geo(pa.ExtensionType):
 def __init__(self,meta):self.meta=meta;super().__init__(pa.binary(),'geoarrow.wkb')
 def __arrow_ext_serialize__(self):return json.dumps(self.meta,separators=(',',':')).encode()
 @classmethod
 def __arrow_ext_deserialize__(cls,st,ser):return cls(json.loads(ser))
def point(i,dim,empty=False):
 order='<' if i%2 else '>';m=1 if i%2 else 0;code=1+1000*dim;coords=[float(i-15),float(i)*.125]
 if dim in (1,3):coords.append(float(i)*2-10)
 if dim in (2,3):coords.append(float(i)*3+100)
 if empty:coords=[float('nan')]*len(coords)
 return struct.pack(order+'BI'+'d'*len(coords),m,code,*coords)
groups=[
 [point(i,1) for i in range(32)],[point(i,2) for i in range(32)],[point(i,3) for i in range(32)],
 [point(i,i%4) for i in range(32)],
 [None if i%2 else struct.pack('<BII',1,2,0) for i in range(32)],
 [None for i in range(32)],
 [point(i,1,True) for i in range(32)],
 [point(i,1) if i%2 else point(i,1,True) for i in range(32)]
]
rows=[v for g in groups for v in g];p=root/'dimensions.parquet';col=pa.ExtensionArray.from_storage(Geo({'crs':'EPSG:32618'}),pa.array(rows,type=pa.binary()));pq.write_table(pa.table({'geometry':col}),p,row_group_size=32,compression='zstd',use_dictionary=False,store_schema=False)
f=pq.ParquetFile(p,arrow_extensions_enabled=False);assert f.read()['geometry'].to_pylist()==rows
stats=[]
for i in range(f.metadata.num_row_groups):
 c=f.metadata.row_group(i).column(0);stats.append(dict(group=i,rows=f.metadata.row_group(i).num_rows,geo=c.to_dict()['geo_statistics'],geometry_wire=c.total_compressed_size))
with (root/'geometry.wkbframes').open('wb') as out:
 for i,payload in enumerate(rows):
  out.write(struct.pack('<ii',i,-1 if payload is None else len(payload)))
  if payload is not None:out.write(payload)
print(json.dumps(dict(file=p.name,wire=p.stat().st_size,wire_sha=hashlib.sha256(p.read_bytes()).hexdigest(),schema=str(f.schema).splitlines()[1:],groups=stats),indent=2,allow_nan=True))
