"""Independent HFS+ primary/alternate geometry, catalog threads and fork data."""
import pathlib,sys,struct,json,hashlib,stat
root=pathlib.Path(sys.argv[1]);b=(root/'hfsplus.raw').read_bytes();sha=lambda v:hashlib.sha256(v).hexdigest();ext=json.load(open('studies/4584/out/result.json'));assert sha(b)==ext['fileSHA'];v=b[1024:1536];a=b[-1024:-512];u16=lambda z,p:struct.unpack_from('>H',z,p)[0];u32=lambda z,p:struct.unpack_from('>I',z,p)[0];u64=lambda z,p:struct.unpack_from('>Q',z,p)[0]
assert v[:4]==a[:4]==b'H+\0\4';bs=u32(v,40);blocks=u32(v,44);assert bs>=512 and bs&(bs-1)==0 and bs*blocks==len(b) and v[40:48]==a[40:48] and v[112:]==a[112:] and u32(v,4)&0x100 and not u32(v,4)&0x2000
def fork(z,off):
 n,clump,nb=struct.unpack_from('>QII',z,off);runs=[];logical=0
 for j in range(8):
  at,k=struct.unpack_from('>II',z,off+16+8*j)
  if k==0:assert at==0;continue
  assert at>0 and at+k<=blocks;runs.append(dict(logical=logical*bs,offset=at*bs,allocated=k*bs));logical+=k
 assert logical==nb and n<=logical*bs;data=bytearray();actual=[]
 for r in runs:
  take=min(r['allocated'],max(0,n-len(data)));x=b[r['offset']:r['offset']+take];data.extend(x);actual.append(dict(r,bytes=take,sha=sha(x)))
 assert len(data)==n
 return dict(size=n,blocks=nb,extents=actual,sha=sha(data)),bytes(data)
def tree(raw):
 assert len(raw)>=512;size=u16(raw,32);assert size>=512 and size&(size-1)==0 and len(raw)%size==0
 def node(i):
  assert 0<=i<len(raw)//size;z=raw[i*size:(i+1)*size];f,back,kind,height,count,res=struct.unpack_from('>IIbBHH',z);off=[u16(z,size-2*(j+1)) for j in range(count+1)];assert 14<=off[0] and off[-1]<=size-2*(count+1) and all(c<d for c,d in zip(off,off[1:]));return dict(index=i,forward=f,back=back,kind=kind,height=height,records=count,sha=sha(z)),[z[x:y] for x,y in zip(off,off[1:])]
 h,rs=node(0);assert h['kind']==1 and len(rs)==3
 depth,root,count,first,last,ns,maxkey,nodes,free=struct.unpack_from('>HIIIIHHII',rs[0]);assert ns==size and nodes==len(raw)//size;out=[];records=[];seen=set();i=first;prior=0
 if depth==0:assert root==count==first==last==0
 else:
  while i:
   assert i not in seen;seen.add(i);n,r=node(i);assert n['kind']==-1 and n['height']==1 and n['back']==prior;out.append(n);records.extend(r);prior=i;i=n['forward']
  assert prior==last and len(records)==count
 return dict(nodeBytes=size,depth=depth,root=root,records=count,first=first,last=last,nodes=nodes,free=free,header=h,leaves=out),records
cat,catraw=fork(v,272);attrs,attrraw=fork(v,352);overflow,ofraw=fork(v,192);catalog,records=tree(catraw);attrTree,arecs=tree(attrraw);ofTree,orecs=tree(ofraw);assert catalog['depth']==1 and ofTree['depth']==0
entries={};threads={};xattrs={};rawNames={}
for r in records:
 kl,par,nl=struct.unpack_from('>HIH',r);assert kl==6+2*nl and 2+kl+2<=len(r);nameRaw=r[8:8+2*nl];name=nameRaw.decode('utf-16be');data=r[2+kl:];typ=u16(data,0)
 if typ in (1,2):
  assert len(data)==(88 if typ==1 else 248);inode=u32(data,8);assert inode not in entries;mode=u16(data,42);entry=dict(inode=inode,parent=par,name=name,rawName=nameRaw.hex(),type=typ,mode=mode,recordSHA=sha(r),uid=u32(data,32),gid=u32(data,36));entries[inode]=entry
  if typ==2:
   f,z=fork(data,88);resource,rdata=fork(data,168);entry.update(data=f,resource=resource)
   if stat.S_ISLNK(mode):entry.update(targetSHA=sha(z),targetBytes=len(z))
 else:
  assert typ in (3,4) and not name and len(data)>=10;n=u16(data,8);assert len(data)==10+2*n;threads[par]=dict(type=typ,parent=u32(data,4),rawName=data[10:].hex(),recordSHA=sha(r))
for inode,r in entries.items():t=threads[inode];assert t['parent']==r['parent'] and t['rawName']==r['rawName'] and t['type']==r['type']+2
for r in arecs:
 kl,pad,inode,start,n=struct.unpack_from('>HHIIH',r);assert pad==0 and start==0 and kl==12+2*n;name=r[14:14+2*n].decode('utf-16be');data=r[2+kl:];assert u32(data,0)==0x10;length=u32(data,12);assert len(data) in (16+length,17+length);xattrs.setdefault(inode,[]).append(dict(name=name,size=length,sha=sha(data[16:16+length]),recordSHA=sha(r)))
rows=[]
def walk(inode,path):
 r=entries[inode];row=dict(r,path=path,xattrs=xattrs.get(inode,[]),thread=threads[inode]);row['systemPrivate']=inode in (16,17);rows.append(row)
 if r['type']==1:
  for child,c in entries.items():
   if c['parent']==inode:walk(child,path.rstrip('/')+'/'+c['name'].replace('\0','\u2400'))
walk(2,'/');want={x['path']:x for x in ext['rows']};assert set(want)=={x['path'] for x in rows}
for r in rows:
 q=want[r['path']];assert q['inode']==r['inode'] and q['mode']==r['mode'] and q['parent']==r['parent']
 if 'data' in r and stat.S_ISREG(r['mode']):assert r['data']['size']==q['size'] and r['data']['sha']==q['sha']
 if 'targetSHA' in r:assert r['targetSHA']==q['targetSHA'] and r['targetBytes']==q['targetBytes']
 if 'resource' in q:assert q['resource']['sha']==r['resource']['sha'] and q['resource']['size']==r['resource']['size']
 assert [(x['name'],x['size'],x['sha']) for x in r['xattrs']]==[(x['name'],x['size'],x['sha']) for x in q['xattrs']]
print(json.dumps(dict(fileSHA=sha(b),blockBytes=bs,blocks=blocks,primarySHA=sha(v),alternateSHA=sha(a),headerDifferences=[i for i in range(len(v)) if v[i]!=a[i]],catalogFork=cat,attributeFork=attrs,overflowFork=overflow,catalog=catalog,attributes=attrTree,overflow=ofTree,rows=rows),separators=(',',':')))
