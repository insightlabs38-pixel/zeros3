import pathlib,sys,struct,zlib,json,hashlib,tiledb,numpy as np
p=pathlib.Path(sys.argv[1]);ctx=tiledb.Ctx(tiledb.Config({'sm.compute_concurrency_level':2,'sm.io_concurrency_level':2}))
width={0:4,1:8,2:4,3:8,4:1,5:1,6:1,7:2,8:2,9:4,10:8,11:1,12:1,13:2,14:4,15:2,16:4,40:1,41:1}
dtype={0:'int32',1:'int64',2:'float32',3:'float64',5:'int8',6:'uint8',7:'int16',8:'uint16',9:'uint32',10:'uint64'}
def decode(b):
 v,w,n,dt,c,e,ps=struct.unpack_from('<IQQBQB I',b);assert v==22 and e==0 and ps==18
 count=struct.unpack_from('<Q',b,34+ps)[0];off=42+ps;parts=[]
 for i in range(count):
  o,s,m=struct.unpack_from('<III',b,off);off+=12;meta=b[off:off+m];off+=m;d=zlib.decompress(b[off:off+s]);off+=s;assert len(d)==o and struct.unpack_from('<II',meta)==(0,1);parts.append(d)
 assert off==len(b) and sum(map(len,parts))==n;return b''.join(parts)
def parse(b):
 pos=0
 def take(n):
  nonlocal pos
  assert n<=len(b)-pos;v=b[pos:pos+n];pos+=n;return v
 def u8():return take(1)[0]
 def u32():return struct.unpack('<I',take(4))[0]
 def u64():return struct.unpack('<Q',take(8))[0]
 def string():return take(u32()).decode()
 def filters():
  cap,n=u32(),u32();return dict(cap=cap,filters=[dict(type=u8(),options=take(u32()).hex()) for _ in range(n)])
 v=u32();assert v==22
 out=dict(version=v,dups=u8(),array_type=u8(),tile_order=u8(),cell_order=u8(),capacity=u64(),coords=filters(),offsets=filters(),validity=filters())
 dims=[]
 for _ in range(u32()):
  name=string();typ=u8();num=u32();f=filters();domain=take(u64());null=u8();extent=None if null else take(width[typ])
  dims.append(dict(name=name,type=typ,cell_val_num=num,filters=f,domain=domain.hex(),tile_extent=None if extent is None else extent.hex()))
 attrs=[]
 for _ in range(u32()):
  name=string();typ=u8();num=u32();f=filters();fill=take(u64());nullable=u8();validity=u8();order=u8();enum=string()
  attrs.append(dict(name=name,type=typ,cell_val_num=num,filters=f,fill=fill.hex(),nullable=nullable,validity=validity,order=order,enumeration=enum))
 labels=u32();assert labels==0
 enum=u32();assert enum==0
 domver=u32();empty=u8();assert domver==1 and empty==1
 assert pos==len(b),(pos,len(b))
 out.update(dimensions=dims,attributes=attrs,labels=labels,enumerations=enum,current_domain=dict(version=domver,empty=empty))
 return out
out=[]
for f in sorted((p/'__schema').iterdir()):
 if not f.is_file():continue
 raw=decode(f.read_bytes());s=parse(raw);ts=int(f.name.split('_')[2])
 with tiledb.open(str(p),'r',timestamp=ts,ctx=ctx) as a:
  schema=a.schema
  assert schema.sparse==bool(s['array_type']) and schema.capacity==s['capacity'] and schema.ndim==len(s['dimensions']) and schema.nattr==len(s['attributes'])
  for i,x in enumerate(s['dimensions']):
   d=schema.domain.dim(i);assert d.name==x['name'] and str(d.dtype)==dtype[x['type']]
   assert np.array(d.domain,dtype=d.dtype).astype(d.dtype.newbyteorder('<')).tobytes().hex()==x['domain']
   assert np.array(d.tile,dtype=d.dtype).astype(d.dtype.newbyteorder('<')).tobytes().hex()==x['tile_extent']
  for i,x in enumerate(s['attributes']):
   a=schema.attr(i);assert a.name==x['name'] and str(a.dtype)==dtype[x['type']]
   assert np.asarray(a.fill,dtype=a.dtype).astype(a.dtype.newbyteorder('<')).tobytes().hex()==x['fill']
 out.append(dict(name=f.name,decoded_sha=hashlib.sha256(raw).hexdigest(),wire_sha=hashlib.sha256(f.read_bytes()).hexdigest(),schema=s))
print(json.dumps(out,indent=2))
