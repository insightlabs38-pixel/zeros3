import pathlib,sys,json,hashlib,struct,numpy as np,scipy.sparse as sp,scipy.io as sio
base=pathlib.Path(sys.argv[1]);dest=pathlib.Path(sys.argv[2]);dest.mkdir(parents=True,exist_ok=True);sha=lambda b:hashlib.sha256(b).hexdigest();prior={x['name']:x for x in json.load(open('studies/4938/out/reference.json'))['results']};out=[]
for x in json.load(open('studies/3358/out/source.json')):
 name=x['corpus']+'-'+x['mode'];f=x['files'][0];p=(base/f['file']).read_bytes();assert sha(p)==f['sha'];n,d,w=struct.unpack_from('<III',p);at=12;row=[];col=[];bits=[]
 for i in range(n):
  k=struct.unpack_from('<I',p,at)[0];at+=4
  for j in range(k):c=struct.unpack_from('<I',p,at)[0];at+=4;v=int.from_bytes(p[at:at+w],'little');at+=w;row.append(i);col.append(c);bits.append(v)
 assert at==len(p);a=sp.coo_matrix((np.asarray(bits,dtype='<u'+str(w)).view('<f'+str(w)),(row,col)),shape=(n,d));precision=9 if w==4 else 17;path=dest/(name+'.mtx');sio.mmwrite(path,a,field='real',symmetry='general',precision=precision)
 b=path.read_bytes();ref=next(q for q in prior[name]['cases'] if q['precision']==precision);assert sha(b)==ref['wireSHA'];out.append(dict(name=name,file=path.name,width=w,wireSHA=sha(b),wireBytes=len(b),entries=len(bits)))
print(json.dumps(out,separators=(',',':')))
