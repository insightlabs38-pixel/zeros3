from pathlib import Path
import math,itertools,gzip,hashlib,json,struct,sys
import numpy as np
def req(x,msg):
 if not x:raise ValueError(msg)
def sha(b):return hashlib.sha256(b).hexdigest()
def canon(a):
 a=np.ascontiguousarray(a);return a.astype(a.dtype.newbyteorder('<'),copy=False).tobytes(order='C')
DT={2:'u1',4:'i2',8:'i4',16:'f4',64:'f8',256:'i1',512:'u2',768:'u4',1024:'i8',1280:'u8'}
def read(p):
 return gzip.decompress(p.read_bytes())if p.name.endswith('.gz')else p.read_bytes()
def parse(root,name):
 path=root/name;b=read(path);req(len(b)>=348,'header size');le=struct.unpack_from('<i',b)[0];be=struct.unpack_from('>i',b)[0];req(le in (348,540)or be in (348,540),'known header');order='<'if le in (348,540)else'>';version=1 if (le if order=='<'else be)==348 else 2;hs=348 if version==1 else 540;req(len(b)>=hs+4,'extension flag')
 def get(fmt,off):return struct.unpack_from(order+fmt,b,off)
 if version==1:
  magic=b[344:348];req(magic in (b'n+1\0',b'ni1\0'),'magic');pair=magic==b'ni1\0'
  dim=get('8h',40);code,bits=get('2h',70);pix=get('8f',76);offset,slope,inter=get('3f',108);qc,sc=get('2h',252);qb,qc2,qd=get('3f',256);origin=get('3f',268);srow=np.array(get('12f',280)).reshape(3,4)
 else:
  magic=b[4:12];req(magic in (b'n+2\0\r\n\x1a\n',b'ni2\0\r\n\x1a\n'),'magic');pair=magic[1:2]==b'i'
  code,bits=get('2h',12);dim=get('8q',16);pix=get('8d',104);offset=get('q',168)[0];slope,inter=get('2d',176);qc,sc=get('2i',344);qb,qc2,qd=get('3d',352);origin=get('3d',376);srow=np.array(get('12d',400)).reshape(3,4)
 req(1<=dim[0]<=7 and all(x>0 for x in dim[1:dim[0]+1]),'numeric shape');shape=dim[1:dim[0]+1];req(code in DT,'numeric datatype');dtype=np.dtype(order+DT[code]);req(bits==dtype.itemsize*8,'bit width');req(math.isfinite(offset)and offset>=0 and int(offset)==offset,'offset');offset=int(offset);req(pair or offset>=hs+4,'single file header overlap')
 ext=[];stop=len(b)if pair else offset;req(stop<=len(b),'extension bounds')
 if b[hs]!=0:
  at=hs+4
  while at<stop:
   req(at+8<=stop,'extension prefix');n,ec=get('2i',at);req(n>=16 and n%16==0 and at+n<=stop,'extension extent');ext.append(dict(code=ec,size=n));at+=n
  req(at==stop,'extension complete')
 else:req(not any(b[hs:hs+4]),'extender')
 qform=None;sform=None
 if qc:
  a2=1.0-qb*qb-qc2*qc2-qd*qd
  # Actual valid producer rounding near a 180-degree quaternion.
  threshold=3*np.finfo(np.float32 if version==1 else np.float64).eps;req(a2>=-threshold,'quaternion norm');qa=0. if abs(a2)<threshold else math.sqrt(max(0.,a2))
  R=np.array([[qa*qa+qb*qb-qc2*qc2-qd*qd,2*(qb*qc2-qa*qd),2*(qb*qd+qa*qc2)],[2*(qb*qc2+qa*qd),qa*qa+qc2*qc2-qb*qb-qd*qd,2*(qc2*qd-qa*qb)],[2*(qb*qd-qa*qc2),2*(qc2*qd+qa*qb),qa*qa+qd*qd-qb*qb-qc2*qc2]])
  R/=qa*qa+qb*qb+qc2*qc2+qd*qd;qform=np.eye(4);qform[:3,:3]=R@np.diag([pix[1],pix[2],pix[3]*(-1 if pix[0]<0 else 1)]);qform[:3,3]=origin
 if sc:sform=np.eye(4);sform[:3,:]=srow
 if not math.isfinite(slope)or slope==0:slope=1.;inter=0.
 req(math.isfinite(inter),'scaling')
 dp=path
 if pair:dp=root/name.replace('.hdr','.img');req(dp!=path,'pair path')
 raw=read(dp)if pair else b;size=math.prod(shape)*dtype.itemsize;req(offset+size<=len(raw),'voxel extent')
 return dict(version=version,shape=shape,dtype=dtype,offset=offset,slope=slope,inter=inter,qform_code=qc,sform_code=sc,qform=qform,sform=sform,extensions=ext,raw=np.frombuffer(raw[offset:offset+size],dtype=dtype).reshape(shape,order='F'),data_path=dp,header_bytes=stop if pair else offset,decompressed_bytes=len(raw),gzip=dp.name.endswith('.gz'))
def select(m,lo,hi):
 if m['gzip']:
  sl=tuple(slice(a,b)for a,b in zip(lo,hi));return m['raw'][sl],m['data_path'].stat().st_size,1
 shape=m['shape'];w=m['dtype'].itemsize;out=np.zeros(tuple(b-a for a,b in zip(lo,hi)),dtype=m['dtype']);strides=[math.prod(shape[:i])for i in range(len(shape))];n=reads=0
 with m['data_path'].open('rb',buffering=0)as f:
  for tail in itertools.product(*(range(lo[i],hi[i])for i in range(1,len(shape)))):
   o=m['offset']+w*(lo[0]+sum(tail[i-1]*strides[i]for i in range(1,len(shape))));length=w*(hi[0]-lo[0]);f.seek(o);wire=f.read(length);req(len(wire)==length,'range extent');n+=length;reads+=1
   out[(slice(None),)+tuple(tail[i-1]-lo[i]for i in range(1,len(shape)))]=np.frombuffer(wire,dtype=m['dtype'])
 return out,n,reads
def main():
 root=Path(sys.argv[1]);rows=json.load(open('studies/5265/out/producer.json'));res=[]
 for x in rows:
  m=parse(root,x['label'])
  for k in ('version','offset','slope','inter','qform_code','sform_code','extensions'):req(m[k]==x[k],(x['label'],k,m[k],x[k]))
  req(tuple(x['shape'])==m['shape']and m['dtype'].str==x['dtype'],'shape/dtype')
  for k in ('qform','sform'):
   req((m[k] is None and x[k] is None)or m[k]is not None and x[k]is not None and np.allclose(m[k],x[k],rtol=1e-6,atol=1e-4),(x['label'],k,m[k],x[k]))
  a=m['raw'];scaled=a.astype('f8')*m['slope']+m['inter'];req(sha(canon(a))==x['raw_sha']and sha(canon(scaled))==x['scaled_sha'],('whole',x['label']))
  queries=[]
  for q in x['queries']:
   v,n,c=select(m,q['lo'],q['hi']);scaled=v.astype('f8')*m['slope']+m['inter'];req(sha(canon(v))==q['raw_sha']and sha(canon(scaled))==q['scaled_sha'],('selected',x['label']))
   queries.append(dict(lo=q['lo'],hi=q['hi'],raw_sha=q['raw_sha'],scaled_sha=q['scaled_sha'],requested_data_bytes=n,read_calls=c))
  res.append(dict(label=x['label'],shape=x['shape'],version=x['version'],dtype=x['dtype'],offset=m['offset'],header_bytes=m['header_bytes'],decompressed_bytes=m['decompressed_bytes'],gzip=m['gzip'],extensions=m['extensions'],queries=queries,exact=True))
 print(json.dumps(res,indent=2,sort_keys=True))
if __name__=='__main__':main()
