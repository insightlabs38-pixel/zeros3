import pathlib,sys,json,hashlib,struct,random,numpy as np,pyarrow as pa,pyarrow.parquet as pq
root=pathlib.Path(sys.argv[1]);root.mkdir();source=pathlib.Path(sys.argv[2]);v=np.fromfile(source,dtype='<i2')[:32768]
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
base=[(i,int(x),geometry(i)) for i,x in enumerate(v)];change=base.copy();change[100:100]=[(32768+i,int(v[i]),geometry(32768+i)) for i in range(31)];del change[18000:18019]
for i in range(23000,23016):
 k,w,g=change[i];change[i]=(k,w+1,geometry(k,1))
def seq_sha(rows):
 h=hashlib.sha256()
 for i,v,p in rows:h.update(struct.pack('<ih',i,v));h.update(struct.pack('<i',-1 if p is None else len(p)));h.update(p or b'')
 return h.hexdigest()
out=[]
for group_size in [4096]:
 for mode in ['content-fixed','content-cdc']:
  for ver,rows in enumerate([base,change]):
   typ=Geo();g=pa.ExtensionArray.from_storage(typ,pa.array([r[2] for r in rows],type=pa.binary()));t=pa.table({'id':pa.array([r[0] for r in rows],type=pa.int32()),'value':pa.array([r[1] for r in rows],type=pa.int16()),'geometry':g})
   path=root/f'rg{group_size}-{mode}-v{ver}.parquet';opts=dict(row_group_size=group_size,compression='zstd',use_dictionary=False,write_page_index=True,write_batch_size=128,store_schema=False,data_page_size=32768)
   if mode=='content-cdc':opts['use_content_defined_chunking']={'min_chunk_size':8192,'max_chunk_size':32768,'norm_level':1}
   cuts=[0];start=0
   for i,r in enumerate(rows):
    n=i+1-start
    # Stable source-row identity anchors. This is not a general content
    # hash for records without a persistent ID.
    record=struct.pack('<ih',r[0],r[1])+struct.pack('<i',-1 if r[2] is None else len(r[2]))+(r[2] or b'')
    anchor=int.from_bytes(hashlib.sha256(record).digest()[:8],'little')
    if n>=8192 or n>=2048 and anchor&2047==0:cuts.append(i+1);start=i+1
   if cuts[-1]!=len(rows):cuts.append(len(rows))
   opts.pop('row_group_size')
   with pq.ParquetWriter(path,t.schema,**opts) as writer:
    for a,z in zip(cuts,cuts[1:]):writer.write_table(t.slice(a,z-a),row_group_size=z-a)
   f=pq.ParquetFile(path,arrow_extensions_enabled=False);q=f.read();got=list(zip(q['id'].to_pylist(),q['value'].to_pylist(),q['geometry'].to_pylist()));assert got==rows and 'Geometry(' in str(f.schema)
   out.append(dict(file=path.name,mode=mode,group_size=group_size,version=ver,wire=path.stat().st_size,wire_sha=hashlib.sha256(path.read_bytes()).hexdigest(),sequence_sha=seq_sha(got),rows=len(rows),groups=f.metadata.num_row_groups,rowgroups=[dict(rows=z-a,first=rows[a][0],last=rows[z-1][0]) for a,z in zip(cuts,cuts[1:])],geometry_wire=sum(f.metadata.row_group(i).column(2).total_compressed_size for i in range(f.metadata.num_row_groups))))
print(json.dumps(out,indent=2))
