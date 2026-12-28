import pathlib,struct,zlib,zstandard,json,hashlib,sys,numpy as np
zd=zstandard.ZstdDecompressor()
def sha(b):return hashlib.sha256(b).hexdigest()
def u64(b,p):return struct.unpack_from('<Q',b,p)[0]
def tile(b,start,kind,generic=False):
 if generic:
  ver,w,n,dt,cell,enc,ps=struct.unpack_from('<IQQBQB I',b,start);assert ver==22 and enc==0 and ps==18
  end=start+34+ps+w;pos=start+34+ps
 else:pos=start;end=n=None
 count=u64(b,pos);pos+=8;out=[]
 for i in range(count):
  orig,wire,meta=struct.unpack_from('<III',b,pos);pos+=12;m=b[pos:pos+meta];pos+=meta;d=b[pos:pos+wire];pos+=wire
  if kind=='none':assert meta==0 and orig==wire;out.append(d);continue
  nm,nd=struct.unpack_from('<II',m);assert nm==0 and len(m)==8+8*nd;off=0;decoded=0
  for j in range(nd):
   a,c=struct.unpack_from('<II',m,8+j*8);s=d[off:off+c]
   if kind=='gzip':v=zlib.decompress(s)
   elif kind=='zstd':v=zd.decompress(s,max_output_size=a)
   else:
    assert kind=='rle' and len(s)%3==0
    v=b''.join(s[k:k+1]*int.from_bytes(s[k+1:k+3],'big') for k in range(0,len(s),3))
   assert len(v)==a;off+=c;decoded+=a;out.append(v)
  assert off==wire and decoded==orig
 result=b''.join(out)
 if generic:assert pos==end and len(result)==n
 return result,pos

def vec(b,offset,n):
 v,_=tile(b,offset,'gzip',True);assert u64(v,0)==n and len(v)==8+8*n;return struct.unpack_from('<'+'Q'*n,v,8)
def parse(root,oracle,capacity):
 f=next((root/'__fragments').glob('*/__fragment_metadata.tdb'));b=f.read_bytes();footer=u64(b,len(b)-8);pos=len(b)-8-footer;ver,name=struct.unpack_from('<IQ',b,pos);pos+=12;assert ver==22;schema=b[pos:pos+name].decode();pos+=name
 assert b[pos:pos+2]==b'\0\0';pos+=2
 n,split=struct.unpack_from('<QQ',b,pos);pos+=16;bounds=[b[pos:pos+split].decode(),b[pos+split:pos+n].decode()];pos+=n;fixed=struct.unpack_from('<ii',b,pos);pos+=8
 count,last,ts,deleted=struct.unpack_from('<QQBB',b,pos);pos+=18;assert not ts and not deleted and 0<last<=capacity
 sizes,vsz,valid=(struct.unpack_from('<5Q',b,pos+i*40) for i in range(3));pos+=120
 rtree=u64(b,pos);pos+=8
 tabs=[struct.unpack_from('<5Q',b,pos+i*40) for i in range(8)];pos+=320;assert pos+16==len(b)-8
 assert sizes[2]==0 and vsz[2]==valid[2]==0
 def col(idx,file,table,size,kind):
  w=(f.parent/file).read_bytes();assert len(w)==size;offsets=vec(b,tabs[table][idx],count);assert offsets[0]==0;ends=offsets[1:]+(size,);out=[]
  for a,z in zip(offsets,ends):
   v,e=tile(w,a,kind);assert e==z;out.append((v,[a,z]))
  return out
 columns={
  'a0':col(0,'a0.tdb',0,sizes[0],'none'), 'a0_validity':col(0,'a0_validity.tdb',3,valid[0],'rle'),
  'a1':col(1,'a1.tdb',0,sizes[1],'zstd'), 'a1_var':col(1,'a1_var.tdb',1,vsz[1],'none'),
  'd0':col(3,'d0.tdb',0,sizes[3],'zstd'), 'd0_var':col(3,'d0_var.tdb',1,vsz[3],'zstd'), 'd1':col(4,'d1.tdb',0,sizes[4],'zstd')}
 # Offset values are per-tile logical entries. Cross-check declared var decoded sizes.
 lengths={1:vec(b,tabs[2][1],count),3:vec(b,tabs[2][3],count)}
 def splitvar(o,d,n,expected):
  assert len(d)==expected and len(o)==8*n;o=list(struct.unpack('<'+'Q'*n,o));assert o[0]==0 and o==sorted(o) and o[-1]<=len(d)
  return [d[a:z] for a,z in zip(o,o[1:]+[len(d)])]
 items=[];tiles=[]
 for i in range(count):
  n=last if i+1==count else capacity;raw={k:v[i][0] for k,v in columns.items()};vals=np.frombuffer(raw['a0'],dtype='<i2');rows=np.frombuffer(raw['d1'],dtype='<i4');validity=raw['a0_validity'];assert len(vals)==len(rows)==len(validity)==n and set(validity)<={0,1}
  stations=splitvar(raw['d0'],raw['d0_var'],n,lengths[3][i]);labels=splitvar(raw['a1'],raw['a1_var'],n,lengths[1][i]);items.extend([s.decode(),int(x),int(v) if ok else None,l.decode()] for s,x,v,ok,l in zip(stations,rows,vals,validity,labels));tiles.append(dict(tile=i,cells=n,columns={k:dict(byte_range=v[i][1],decoded_sha=sha(v[i][0]),decoded_bytes=len(v[i][0])) for k,v in columns.items()},nulls=validity.count(0),empty_labels=sum(not x for x in labels)))
 items.sort(key=lambda v:(v[0],v[1]));assert items==oracle['items'];assert sha(json.dumps(items).encode())==oracle['logical_sha'];assert [min(x[0] for x in items),max(x[0] for x in items)]==bounds and (min(x[1] for x in items),max(x[1] for x in items))==fixed
 return dict(root=str(root),fragment=f.parent.name,schema=schema,capacity=capacity,tiles=tiles,cells=len(items),logical_sha=oracle['logical_sha'])
base=pathlib.Path(sys.argv[1]);out=[]
for num,cap in [(3009,10000),(3010,512)]:out.append(parse(base/f'zs-tiledb-varnull{num}',json.load(open(f'studies/{num}/out/result.json')),cap))
print(json.dumps(out,indent=2))
