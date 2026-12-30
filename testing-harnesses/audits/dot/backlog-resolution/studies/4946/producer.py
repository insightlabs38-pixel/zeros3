import pathlib,sys,json,hashlib,struct,numpy as np,scipy.sparse as sp,scipy.io as sio
base=pathlib.Path(sys.argv[1]);dest=pathlib.Path(sys.argv[2]);dest.mkdir(parents=True,exist_ok=True);out=[];sha=lambda b:hashlib.sha256(b).hexdigest()
for x in json.load(open('studies/3358/out/source.json')):
 if (x['corpus'],x['mode']) not in [('kos','f32'),('nips','f64')]:continue
 f=x['files'][0];p=(base/f['file']).read_bytes();assert sha(p)==f['sha'];n,d,w=struct.unpack_from('<III',p);at=12;row=[];col=[];bits=[]
 for i in range(n):
  k=struct.unpack_from('<I',p,at)[0];at+=4
  for j in range(k):c=struct.unpack_from('<I',p,at)[0];at+=4;v=int.from_bytes(p[at:at+w],'little');at+=w;row.append(i);col.append(c);bits.append(v)
 assert at==len(p);dt='<f'+str(w);ut='<u'+str(w);a=sp.coo_matrix((np.asarray(bits,dtype=ut).view(dt),(row,col)),shape=(n,d)).tocsr();excluded=set(np.linspace(0,n-1,192,dtype='i4').tolist());eligible=[i for i in range(n)if i not in excluded];rng=np.random.default_rng(41821);idx=np.sort(rng.choice(eligible,768,replace=False));sub=a[idx];top=np.argsort(np.bincount(np.asarray(col),minlength=d))[-768:]
 for mode in ['symmetric','skew-symmetric']:
  if mode=='symmetric':lower=sp.tril(sub@sub.T,k=0,format='coo')
  else:
   sq=sub[:,top];lower=sp.tril(sq-sq.T,k=-1,format='coo')
  # Assemble precisely mirrored bits from genuine derived lower entries.
  r=list(map(int,lower.row));c=list(map(int,lower.col));v=list(lower.data.astype(dt));used=set(zip(r,c))
  if mode=='skew-symmetric':
   # One deliberately explicit negative-zero lower entry in an absent slot.
   ij=next((i,j)for i in range(768)for j in range(i)if(i,j)not in used);r.append(ij[0]);c.append(ij[1]);v.append(np.array([-0.0],dtype=dt)[0])
  r0,c0,v0=list(r),list(c),list(v)
  for i,j,z in zip(r0,c0,v0):
   if i!=j:r.append(j);c.append(i);v.append(z if mode=='symmetric' else -z)
  m=sp.coo_matrix((np.asarray(v,dtype=dt),(r,c)),shape=(768,768));name=x['corpus']+'-'+x['mode']+'-'+mode;path=dest/(name+'.mtx');sio.mmwrite(path,m,field='real',symmetry=mode,precision=9 if w==4 else 17)
  b=path.read_bytes();z=sio.mmread(path).tocoo();assert z.shape==(768,768);expected=sorted((int(i),int(j),int(k))for i,j,k in zip(m.row,m.col,m.data.view(ut)));got=sorted((int(i),int(j),int(k))for i,j,k in zip(z.row,z.col,z.data.astype(dt).view(ut)));assert expected==got
  h=hashlib.sha256(b'ZeroS3 sparse float bits v1\x00'+struct.pack('<QQQ',768,768,w));forbidden=False
  for i,j,q in got:h.update(struct.pack('<QQQ',i,j,q))
  lines=[line for line in b.splitlines()[1:] if line and not line.startswith(b'%')];shape=tuple(map(int,lines[0].split()));assert shape[:2]==(768,768) and shape[2]==len(lines)-1
  for line in lines[1:]:
   i,j,*_=line.split();assert int(i)>=int(j) and (mode!='skew-symmetric' or int(i)>int(j))
  out.append(dict(name=name,file=path.name,width=w,mode=mode,wireSHA=sha(b),wireBytes=len(b),stored=shape[2],expanded=len(got),rows=768,dim=768,sourceSHA=h.hexdigest()))
print(json.dumps(out,separators=(',',':')))
