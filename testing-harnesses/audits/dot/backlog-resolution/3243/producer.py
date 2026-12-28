import pathlib,sys,json,hashlib,struct,pyarrow as pa,pyarrow.parquet as pq
src=pathlib.Path(sys.argv[1]);root=pathlib.Path(sys.argv[2]);root.mkdir(exist_ok=True)
pins=json.load(open('studies/3118/out/result.json'))['sources'];pin=next(x for x in pins if x['file']==src.name);assert hashlib.sha256(src.read_bytes()).hexdigest()==pin['wire_sha'];a=pq.ParquetFile(src,arrow_extensions_enabled=False).read(columns=['geometry'])['geometry'].combine_chunks()
class Geo(pa.ExtensionType):
 def __init__(self):super().__init__(pa.binary(),'geoarrow.wkb')
 def __arrow_ext_serialize__(self):return b'{}'
 @classmethod
 def __arrow_ext_deserialize__(cls,st,ser):return cls()
g=Geo();table=pa.table({'geometry':pa.ExtensionArray.from_storage(g,a)});out=[]
def uv(x):
 b=bytearray()
 while x>=128:b.append(128|(x&127));x>>=7
 b.append(x);return bytes(b)
for codec in ['gzip','zstd']:
 for page in ['1.0','2.0']:
  p=root/f'{codec}-v{page}.parquet';pq.write_table(table,p,row_group_size=512,compression=codec,data_page_version=page,use_dictionary=page=='2.0',data_page_size=1024,write_batch_size=64,write_page_checksum=True,write_page_index=True,store_schema=False)
  f=pq.ParquetFile(p,arrow_extensions_enabled=False,page_checksum_verification=True);assert f.read()['geometry'].combine_chunks().to_pylist()==a.to_pylist();groups=[]
  for gi in range(f.metadata.num_row_groups):
   vals=f.read_row_group(gi)['geometry'].to_pylist();h=hashlib.sha256();l=hashlib.sha256();prev=None;n=0
   for v in vals:
    level=int(v is not None)
    if prev is None:prev=level
    if level!=prev:l.update(uv(n<<4|prev));n=0;prev=level
    n+=1
    if v is not None:h.update(struct.pack('<I',len(v)));h.update(v)
   if n:l.update(uv(n<<4|prev))
   groups.append(dict(group=gi,rows=len(vals),nonnull=sum(v is not None for v in vals),value_sha=h.hexdigest(),levels_sha=l.hexdigest(),geo=f.metadata.row_group(gi).column(0).to_dict()['geo_statistics']))
  out.append(dict(file=p.name,wire_sha=hashlib.sha256(p.read_bytes()).hexdigest(),bytes=p.stat().st_size,codec=codec,page=page,groups=groups))
print(json.dumps(out,indent=2))
