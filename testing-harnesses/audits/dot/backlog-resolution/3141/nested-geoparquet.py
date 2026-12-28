import pathlib,sys,json,hashlib,pyarrow as pa,pyarrow.parquet as pq
root=pathlib.Path(sys.argv[1]);root.mkdir()
class Geo(pa.ExtensionType):
 def __init__(self):super().__init__(pa.binary(),'geoarrow.wkb')
 def __arrow_ext_serialize__(self):return b'{}'
 @classmethod
 def __arrow_ext_deserialize__(cls,st,ser):return cls()
a=json.load(open('studies/3140/out/result.json'));groups=[a[:5],a[5:9],a[9:],a]
p=root/'complex.parquet';schema=pa.schema([('geometry',Geo())])
with pq.ParquetWriter(p,schema,compression='zstd',store_schema=False,use_dictionary=False) as writer:
 for rows in groups:
  storage=pa.array([bytes.fromhex(x['wkb']) for x in rows]+[None],type=pa.binary());writer.write_table(pa.table({'geometry':pa.ExtensionArray.from_storage(Geo(),storage)}))
f=pq.ParquetFile(p,arrow_extensions_enabled=False);result=[]
for i,rows in enumerate(groups):
 actual=f.read_row_group(i)['geometry'].to_pylist();assert actual==[bytes.fromhex(x['wkb']) for x in rows]+[None]
 stats=f.metadata.row_group(i).column(0).to_dict()['geo_statistics'];boxes=[x['planar_bbox'] for x in rows if x['planar_bbox'] is not None]
 if boxes:
  expected=[min(x[0] for x in boxes),max(x[2] for x in boxes),min(x[1] for x in boxes),max(x[3] for x in boxes)]
  assert [stats[k] for k in ['xmin','xmax','ymin','ymax']]==expected
 else:assert all(stats[k] is None for k in ['xmin','xmax','ymin','ymax'])
 assert set(stats['geospatial_types'])=={x['code'] for x in rows},(i,stats)
 result.append(dict(group=i,rows=len(actual),geo=stats))
print(json.dumps(dict(file=p.name,wire=p.stat().st_size,wire_sha=hashlib.sha256(p.read_bytes()).hexdigest(),groups=result),indent=2))
