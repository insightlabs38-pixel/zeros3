import pathlib,sys,json,hashlib,struct,random,numpy as np,pyarrow as pa,pyarrow.parquet as pq
root=pathlib.Path(sys.argv[1]);root.mkdir();source=pathlib.Path(sys.argv[2]);v=np.fromfile(source,dtype='<i2')[:131072]
class Geo(pa.ExtensionType):
 def __init__(self):super().__init__(pa.binary(),'geoarrow.wkb')
 def __arrow_ext_serialize__(self):return b'{}'
 @classmethod
 def __arrow_ext_deserialize__(cls,st,ser):return cls()
def geometry(i,edit=0):
 x=-120+(i%256)*.02;y=35+(i//256)*.035+edit*.00001;o='<' if i%2 else '>';m=1 if i%2 else 0
 if i%137==0:return None
 if i%3==0:return struct.pack(o+'BIdd',m,1,x,y)
 if i%3==1:
  q=[(x,y),(x+.003,y+.004)];return struct.pack(o+'BII',m,2,len(q))+b''.join(struct.pack(o+'dd',*a) for a in q)
 q=[(x,y),(x+.005,y),(x+.005,y+.006),(x,y+.006),(x,y)];return struct.pack(o+'BIII',m,3,1,len(q))+b''.join(struct.pack(o+'dd',*a) for a in q)
base=[(i,int(x),geometry(i)) for i,x in enumerate(v)];change=base.copy();change[100:100]=[(131072+i,int(v[i]),geometry(131072+i)) for i in range(31)];del change[18000:18019]
for i in range(23000,23016):
 k,w,g=change[i];change[i]=(k,w+1,geometry(k,1))
def seq_sha(rows):
 h=hashlib.sha256()
 for i,v,p in rows:h.update(struct.pack('<ih',i,v));h.update(struct.pack('<i',-1 if p is None else len(p)));h.update(p or b'')
 return h.hexdigest()
out=[]
for group_size in [262144]:
 for mode in ['fixed256k','cdc64k','fixed1m','cdc-default']:
  for ver,rows in enumerate([base,change]):
   typ=Geo();g=pa.ExtensionArray.from_storage(typ,pa.array([r[2] for r in rows],type=pa.binary()));t=pa.table({'id':pa.array([r[0] for r in rows],type=pa.int32()),'value':pa.array([r[1] for r in rows],type=pa.int16()),'geometry':g})
   path=root/f'rg{group_size}-{mode}-v{ver}.parquet';opts=dict(row_group_size=group_size,compression='zstd',use_dictionary=False,write_page_index=True,write_batch_size=128,store_schema=False,data_page_size=(1<<20) if mode in ('fixed1m','cdc-default') else (256<<10))
   if mode=='cdc64k':opts['use_content_defined_chunking']={'min_chunk_size':64<<10,'max_chunk_size':256<<10,'norm_level':0}
   elif mode=='cdc-default':opts['use_content_defined_chunking']=True
   pq.write_table(t,path,**opts);f=pq.ParquetFile(path,arrow_extensions_enabled=False);q=f.read();got=list(zip(q['id'].to_pylist(),q['value'].to_pylist(),q['geometry'].to_pylist()));assert got==rows and 'Geometry(' in str(f.schema)
   out.append(dict(file=path.name,mode=mode,group_size=group_size,version=ver,wire=path.stat().st_size,wire_sha=hashlib.sha256(path.read_bytes()).hexdigest(),sequence_sha=seq_sha(got),rows=len(rows),groups=f.metadata.num_row_groups,geometry_wire=sum(f.metadata.row_group(i).column(2).total_compressed_size for i in range(f.metadata.num_row_groups))))
print(json.dumps(out,indent=2))
