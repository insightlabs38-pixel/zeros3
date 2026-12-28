import pathlib,sys,json,struct,hashlib,random,math,numpy as np,pyarrow as pa,pyarrow.parquet as pq
root=pathlib.Path(sys.argv[1]);root.mkdir();source=pathlib.Path(sys.argv[2]);seed=np.fromfile(source,dtype='<i2')[:8192];assert len(seed)==8192
class GeoWKB(pa.ExtensionType):
 def __init__(self,meta):self.meta=meta;super().__init__(pa.binary(),'geoarrow.wkb')
 def __arrow_ext_serialize__(self):return json.dumps(self.meta,separators=(',',':')).encode()
 @classmethod
 def __arrow_ext_deserialize__(cls,st,ser):return cls(json.loads(ser))
rows=[]
for i,v in enumerate(seed):
 lon=-120+(i%128)*.05;lat=35+(i//128)*.08;order='<' if i%2 else '>';mode=1 if i%2 else 0
 if i%131==0:p=None;box=None;kind=None
 elif i%127==0:p=struct.pack(order+'BII',mode,2,0);box=None;kind=2
 elif i%3==0:p=struct.pack(order+'BIdd',mode,1,lon,lat);box=[lon,lat,lon,lat];kind=1
 elif i%3==1:
  pts=[(lon,lat),(lon+.011,lat+.017)];p=struct.pack(order+'BII',mode,2,len(pts))+b''.join(struct.pack(order+'dd',*q) for q in pts);box=[lon,lat,lon+.011,lat+.017];kind=2
 else:
  pts=[(lon,lat),(lon+.015,lat),(lon+.015,lat+.013),(lon,lat+.013),(lon,lat)];p=struct.pack(order+'BIII',mode,3,1,len(pts))+b''.join(struct.pack(order+'dd',*q) for q in pts);box=[lon,lat,lon+.015,lat+.013];kind=3
 rows.append(dict(id=i,v=int(v),wkb=p,box=box,kind=kind))
rng=random.Random(3118);perm=list(range(len(rows)));rng.shuffle(perm);ordered=list(range(len(rows)));receipts=[]
def geometry_sha(vals):
 h=hashlib.sha256()
 for p in vals:
  h.update(struct.pack('<i',-1 if p is None else len(p)))
  if p is not None:h.update(p)
 return h.hexdigest()
for name,indices,native in [('legacy-clustered',ordered,False),('legacy-shuffled',perm,False),('native-clustered',ordered,True),('native-shuffled',perm,True)]:
 xs=[rows[i] for i in indices];wkb=pa.array([x['wkb'] for x in xs],type=pa.binary());meta={}
 if native:wkb=pa.ExtensionArray.from_storage(GeoWKB({}),wkb)
 else:
  boxes=[x['box'] for x in xs if x['box'] is not None];bb=[min(x[0] for x in boxes),min(x[1] for x in boxes),max(x[2] for x in boxes),max(x[3] for x in boxes)]
  meta={b'geo':json.dumps({'version':'1.1.0','primary_column':'geometry','columns':{'geometry':{'encoding':'WKB','geometry_types':['Point','LineString','Polygon'],'bbox':bb,'covering':{'bbox':{k:['bbox',k] for k in ['xmin','ymin','xmax','ymax']}}}}},separators=(',',':')).encode()}
 cols={'id':pa.array([x['id'] for x in xs],type=pa.int32()),'value':pa.array([x['v'] for x in xs],type=pa.int16()),'geometry':wkb}
 if not native:
  ty=pa.struct([(k,pa.float64()) for k in ['xmin','ymin','xmax','ymax']]);cols['bbox']=pa.array([None if x['box'] is None else dict(zip(['xmin','ymin','xmax','ymax'],x['box'])) for x in xs],type=ty)
 table=pa.table(cols).replace_schema_metadata(meta);p=root/(name+'.parquet');pq.write_table(table,p,row_group_size=256,compression='zstd',use_dictionary=False,write_page_index=True,store_schema=False)
 f=pq.ParquetFile(p,arrow_extensions_enabled=False);actual=f.read();assert actual['id'].to_pylist()==indices and actual['geometry'].to_pylist()==[x['wkb'] for x in xs]
 assert ('Geometry(' in str(f.schema))==native
 groups=[]
 for j in range(f.metadata.num_row_groups):
  rg=f.metadata.row_group(j);c=rg.column(2);geo=c.to_dict().get('geo_statistics');boxstats=None
  if not native:boxstats=[dict(min=rg.column(k).statistics.min,max=rg.column(k).statistics.max,nulls=rg.column(k).statistics.null_count) for k in range(3,7)]
  groups.append(dict(rows=rg.num_rows,geometry_wire=c.total_compressed_size,geo=geo,covering=boxstats))
 receipts.append(dict(file=p.name,wire=p.stat().st_size,wire_sha=hashlib.sha256(p.read_bytes()).hexdigest(),geometry_sha=geometry_sha(actual['geometry'].to_pylist()),schema=str(f.schema).splitlines()[1:],groups=groups,native=native))
# Distinct spherical edge semantics and wrapped longitude; actual writer does
# not necessarily provide a usable statistics object for this logical type.
vals=[struct.pack('<BII4d',1,2,2,179.,10.,-179.,11.),struct.pack('<BIdd',1,1,179.9,8.),None]
col=pa.ExtensionArray.from_storage(GeoWKB({'edges':'spherical'}),pa.array(vals,type=pa.binary()));p=root/'native-geography.parquet';pq.write_table(pa.table({'geometry':col}),p,store_schema=False,compression='zstd');f=pq.ParquetFile(p,arrow_extensions_enabled=False);assert 'Geography(' in str(f.schema) and f.read()['geometry'].to_pylist()==vals
receipts.append(dict(file=p.name,wire=p.stat().st_size,wire_sha=hashlib.sha256(p.read_bytes()).hexdigest(),geometry_sha=geometry_sha(vals),schema=str(f.schema).splitlines()[1:],geo=f.metadata.row_group(0).column(0).to_dict().get('geo_statistics'),native=True,spherical=True))
# Flat exact fixture to independently verify envelopes using OGR.
with (root/'geometry.wkbframes').open('wb') as out:
 for x in rows:
  p=x['wkb'];out.write(struct.pack('<ii',x['id'],-1 if p is None else len(p)))
  if p is not None:out.write(p)
print(json.dumps(dict(arrow=pa.__version__,source_sha=hashlib.sha256(source.read_bytes()).hexdigest(),rows=len(rows),sources=receipts),indent=2,allow_nan=False))
