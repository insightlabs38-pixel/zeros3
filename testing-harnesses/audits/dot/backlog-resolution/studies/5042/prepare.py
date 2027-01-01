import hashlib,json,pathlib,struct
import numpy as np,scipy.io
r=pathlib.Path(__file__).resolve().parents[2];out=r/'fixtures/integral5042';out.mkdir(exist_ok=True)
for name,kind,width in [('ash219',3,0),('ca-CondMat',3,0),('ca-GrQc',3,0),('Wordnet3',1,1),('Wordnet3',1,8),('geom',1,1),('geom',1,8)]:
 p=r/'fixtures/typed5007'/(name+'.mtx');b=p.read_bytes();m=scipy.io.mmread(p).tocoo()
 coords=sorted(zip(map(int,m.row),map(int,m.col),map(int,m.data)))
 assert len(coords)==len({(x,y) for x,y,_ in coords})
 rows,dim=map(int,m.shape);records=[(x,y,0 if kind==3 else v&((1<<(width*8))-1)) for x,y,v in coords]
 if kind==1:assert all(-(1<<(width*8-1))<=v<(1<<(width*8-1)) for _,_,v in coords)
 def write(label,records,rows,dim,kind,width,upstream,source_sha):
  q=out/(label+'.bin');h=hashlib.sha256(b'ZeroS3 sparse integral bits v1\0'+struct.pack('<QQQQ',rows,dim,kind,width));oh={}
  with q.open('wb') as f:
   for x,y,v in records:
    z=struct.pack('<QQQ',x,y,v);f.write(z);h.update(z);oh.setdefault(x,[]).append((y,v))
  sample=[]
  for x in sorted(set([0,min(rows-1,rows//2),rows-1]+([records[len(records)//3][0]] if records else []))) if rows else []:
   a=hashlib.sha256();v=oh.get(x,[])
   for y,b in v:a.update(struct.pack('<QQ',y,b))
   sample.append(dict(row=x,entries=len(v),sha=a.hexdigest()))
  print(json.dumps(dict(file=q.name,label=label,rows=rows,dimensions=dim,kind=kind,width=width,entries=len(records),source_sha=source_sha,upstream=upstream,wire_sha=hashlib.sha256(q.read_bytes()).hexdigest(),logical_sha=h.hexdigest(),sample=sample),sort_keys=True),flush=True)
 write(name+f'-{kind}-{width}',records,rows,dim,kind,width,name,hashlib.sha256(b).hexdigest())
# Explicit actual NumPy integer dtype controls with signed/unsigned extrema.
for kind,width,dtype,values in [(1,8,'<i8',[-(1<<63),-1,0,1,(1<<63)-1]),(2,8,'<u8',[0,1,1<<63,(1<<64)-1]),(1,2,'<i2',[-32768,-1,0,32767]),(2,1,'u1',[0,1,255])]:
 a=np.asarray(values,dtype=dtype)
 records=[(i//2,i%2,int(v)&((1<<(width*8))-1)) for i,v in enumerate(a)]
 write(f'endpoint-{kind}-{width}',records,4,8,kind,width,'numpy-dtype-control',hashlib.sha256(a.tobytes()).hexdigest())
