import hashlib,json,struct,pathlib,sys,zlib
p=pathlib.Path(sys.argv[1]);rows=[]
def sha(b):return hashlib.sha256(b).hexdigest()
def read_tile(b):
 v,w,n,dt,cell,enc,ps=struct.unpack_from('<IQQB QB I',b);assert v==22 and enc==0 and ps==18
 count=struct.unpack_from('<Q',b,34+ps)[0];off=42+ps;parts=[]
 for i in range(count):
  original,filtered,meta=struct.unpack_from('<III',b,off);off+=12
  m=b[off:off+meta];off+=meta;d=b[off:off+filtered];off+=filtered
  nm,nd=struct.unpack_from('<II',m);assert nm==0 and nd==1
  orig,wire=struct.unpack_from('<II',m,8);v=zlib.decompress(d)
  assert orig==original==len(v) and wire==filtered;parts.append(v)
 assert off==len(b) and sum(map(len,parts))==n
 return b''.join(parts)
# Exact public API enum values and fixed byte widths for encountered producer kinds.
width={0:4,1:8,2:4,3:8,4:1,5:1,6:1,7:2,8:2,9:4,10:8,11:1,12:1,13:2,14:4,15:2,16:4,40:1,41:1}
state={}
for f in sorted((p/'__meta').iterdir()):
 if not f.is_file():continue
 b=read_tile(f.read_bytes());off=0;records=[]
 while off<len(b):
  n=struct.unpack_from('<I',b,off)[0];off+=4
  k=b[off:off+n].decode();off+=n;deleted=b[off];off+=1
  assert deleted in (0,1)
  if deleted:state.pop(k,None);records.append(dict(key=k,deleted=True));continue
  dtype,count=struct.unpack_from('<BI',b,off);off+=5
  size=width[dtype]*count;value=b[off:off+size];off+=size;assert len(value)==size
  row=dict(key=k,deleted=False,dtype=dtype,count=count,bytes=size,sha=sha(value),value=value.hex() if size<64 else None)
  state[k]=row;records.append(row)
 assert off==len(b)
 rows.append(dict(file=f.name,records=records,live={k:state[k] for k in sorted(state)}))
print(json.dumps(rows,indent=2))
