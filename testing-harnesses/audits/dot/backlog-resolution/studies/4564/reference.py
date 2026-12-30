"""Independent original APFS checkpoint, OMAP leaf, FS B-tree leaf and raw extent proof."""
import pathlib,sys,struct,json,hashlib,stat
p=pathlib.Path(sys.argv[1])/'apfs.raw';b=p.read_bytes();sha=lambda z:hashlib.sha256(z).hexdigest();target=int(sys.argv[2]);ext=json.load(open(f'studies/4563/out/xid{target}.json'));assert sha(b)==ext['fileSHA']
bs=struct.unpack_from('<I',b,36)[0];count=len(b)//bs;assert bs==4096 and count*bs==len(b)
def check(z):
 m=2**32-1;a=c=0
 for (w,) in struct.iter_unpack('<I',z[8:]):a=(a+w)%m;c=(c+a)%m
 lo=m-(a+c)%m;hi=m-(a+lo)%m;assert struct.unpack_from('<Q',z)[0]==lo|(hi<<32)
def block(i):
 assert 0<=i<count;z=b[i*bs:(i+1)*bs];check(z);return z
def hdr(z):return struct.unpack_from('<QQII',z,8)
def nx(i):
 z=block(i);assert z[32:36]==b'NXSB' and struct.unpack_from('<IQ',z,36)==(bs,count)
 oid,xid,typ,sub=hdr(z);assert oid==1 and typ&0xffff==1;nd,ndat,db,dat,nextd,nextdata,di,dl,dati,datl=struct.unpack_from('<IIQQIIIIII',z,104);assert nd>0 and nd<2**31 and db+nd<=count and dat+ndat<=count and di<nd and 0<dl<=nd
 active=[db+(di+j)%nd for j in range(dl)];return dict(block=i,xid=xid,descBase=db,descCount=nd,descActive=active,dataBase=dat,dataBlocks=ndat,dataActive=[dat+(dati+j)%ndat for j in range(datl)],omap=struct.unpack_from('<Q',z,160)[0],volumeOID=struct.unpack_from('<Q',z,184)[0],sha=sha(z))
first=nx(0);candidates=[]
for i in range(first['descBase'],first['descBase']+first['descCount']):
 z=b[i*bs:(i+1)*bs]
 if z[32:36]!=b'NXSB':continue
 n=nx(i);assert i in n['descActive'];maps=[]
 for j in n['descActive']:
  if j==i:continue
  v=block(j);o,x,t,st=hdr(v);assert x==n['xid'] and t&0xffff==12;flags,cnt=struct.unpack_from('<II',v,32);assert 40+cnt*40<=bs
  records=[]
  for k in range(cnt):
   ty,sub,size,pad,fs,oid,addr=struct.unpack_from('<IIIIQQQ',v,40+k*40);assert pad==0 and size==bs and addr in n['dataActive'];raw=block(addr);assert hdr(raw)==(oid,n['xid'],ty,sub);records.append(dict(type=ty,subtype=sub,oid=oid,fsOID=fs,block=addr,sha=sha(raw)))
  maps.append(dict(block=j,flags=flags,mappings=records,sha=sha(v)))
 assert maps and maps[-1]['flags']&1 and {r['block'] for m in maps for r in m['mappings']}==set(n['dataActive']);n['maps']=maps;candidates.append(n)
latest=max(candidates,key=lambda q:q['xid']);assert latest['xid']==first['xid'] and latest['omap']==first['omap'] and latest['volumeOID']==first['volumeOID'];chosen=next(x for x in candidates if x['xid']==target);assert chosen['volumeOID']!=0
def leaf(i,fixed):
 z=block(i);o,x,t,sub=hdr(z);flags,level,n,to,tl=struct.unpack_from('<HHIHH',z,32);assert level==0 and flags&3==3 and bool(flags&4)==fixed;kb=56+to+tl;vb=bs-40;assert 56<=kb<=vb;out=[];ks=[];vs=[]
 for j in range(n):
  if fixed:ko,vo=struct.unpack_from('<HH',z,56+to+4*j);kl=vl=16;assert (j+1)*4<=tl
  else:ko,kl,vo,vl=struct.unpack_from('<HHHH',z,56+to+8*j);assert (j+1)*8<=tl
  a,c=kb+ko,vb-vo;assert a>=kb and a+kl<=c and c+vl<=vb;ks.append((a,a+kl));vs.append((c,c+vl));out.append((z[a:a+kl],z[c:c+vl]))
 spans=sorted(ks+vs);assert all(a[1]<=c[0] for a,c in zip(spans,spans[1:]));return z,out
def omap(i,oid,cut):
 z=block(i);o,x,t,sub=hdr(z);assert o==i and x<=cut and t&0xffff==11;tree=struct.unpack_from('<Q',z,48)[0];node,items=leaf(tree,True);assert hdr(node)[3]==11
 records=[]
 for k,v in items:
  a,x=struct.unpack('<QQ',k);flags,size,paddr=struct.unpack('<IIQ',v);records.append(dict(oid=a,xid=x,flags=flags,size=size,block=paddr))
 found=max((v for v in records if v['oid']==oid and v['xid']<=cut),key=lambda a:a['xid']);assert found['flags']==0 and found['size']==bs;return found['block'],dict(block=i,tree=tree,records=records,sha=sha(z),treeSHA=sha(node))
voladdr,containerMap=omap(chosen['omap'],chosen['volumeOID'],chosen['xid']);vol=block(voladdr);assert vol[32:36]==b'APSB' and hdr(vol)[0]==chosen['volumeOID'] and hdr(vol)[1]<=chosen['xid'];volumeMapOid,rootOid=struct.unpack_from('<QQ',vol,128)
fsaddr,volumeMap=omap(volumeMapOid,rootOid,chosen['xid']);fs,items=leaf(fsaddr,False);assert hdr(fs)[0]==rootOid and hdr(fs)[3]==14
inodes={};dirs=[];xattrs={};extents={};recordTypes={}
for k,v in items:
 h=struct.unpack_from('<Q',k)[0];typ,oid=h>>60,h&((1<<60)-1);recordTypes[str(typ)]=recordTypes.get(str(typ),0)+1
 if typ==3:
  parent,private=struct.unpack_from('<QQ',v);mode=struct.unpack_from('<H',v,80)[0];size=0;fields=[]
  if len(v)>92:
   n,used=struct.unpack_from('<HH',v,92);at=96+4*n;start=at
   for j in range(n):
    t,flags,sz=struct.unpack_from('<BBH',v,96+4*j);z=v[at:at+sz];assert len(z)==sz;fields.append(t)
    if t==8:assert sz==40;size=struct.unpack_from('<Q',z)[0]
    at+=(sz+7)//8*8
   assert at-start==used and at<=len(v)
  inodes[oid]=dict(inode=oid,parent=parent,private=private,mode=mode,size=size,fields=fields)
 elif typ==9:
  n=struct.unpack_from('<I',k,8)[0]&1023;assert len(k)==12+n and k[-1]==0;name=k[12:-1].decode();child=struct.unpack_from('<Q',v)[0];dirs.append(dict(parent=oid,inode=child,name=name))
 elif typ==8:
  logical=struct.unpack_from('<Q',k,8)[0];length,physical,crypto=struct.unpack('<QQQ',v);assert length>>56==0 and crypto==0;length&=(1<<56)-1;assert physical*bs+length<=len(b);extents.setdefault(oid,[]).append(dict(logical=logical,offset=physical*bs,allocated=length))
 elif typ==4:
  n=struct.unpack_from('<H',k,8)[0];assert len(k)==10+n and k[-1]==0;name=k[10:-1].decode();flags,n=struct.unpack_from('<HH',v);assert len(v)==4+n
  if flags&1:private,size=struct.unpack_from('<QQ',v,4);xattrs.setdefault(oid,[]).append(dict(name=name,flags=flags,size=size,private=private))
  else:assert flags&2;xattrs.setdefault(oid,[]).append(dict(name=name,flags=flags,size=n,sha=sha(v[4:])))
def data(private,size):
 raw=bytearray(size);out=[];covered=0
 for e in sorted(extents.get(private,[]),key=lambda e:e['logical']):
  a=e['logical'];take=min(e['allocated'],size-a);assert a==covered and take>=0;z=b[e['offset']:e['offset']+take];raw[a:a+take]=z;covered+=take;out.append(e|dict(bytes=take,sha=sha(z)))
 assert covered==size
 return dict(size=size,sha=sha(raw),extents=out)
rows=[]
def walk(oid,path):
 inode=inodes[oid];row=inode|dict(path=path,xattrs=[])
 if stat.S_ISREG(inode['mode']):row.update(data(inode['private'],inode['size']))
 for a in xattrs.get(oid,[]):
  if a['flags']&1:a=a|data(a['private'],a['size'])
  row['xattrs'].append(a)
 rows.append(row)
 if stat.S_ISDIR(inode['mode']):
  for e in dirs:
   if e['parent']==oid:walk(e['inode'],path.rstrip('/')+'/'+e['name'])
walk(2,'/');expect={x['path']:x for x in ext['rows']};assert set(expect)=={r['path'] for r in rows}
for r in rows:
 x=expect[r['path']];assert r['inode']==x['inode'] and r['parent']==x['parent'] and r['mode']==x['mode']
 if 'sha' in r:assert r['size']==x['size'] and r['sha']==x['sha'] and [(e['offset'],e['bytes'],e['sha']) for e in r['extents']]==[(e['offset'],e['bytes'],e['sha']) for e in x['extents']]
 for a in r['xattrs']:
  y=next(v for v in x['xattrs'] if v['name']==a['name']);assert a['size']==y['size'] and a['sha']==y['sha']
print(json.dumps(dict(fileSHA=sha(b),blockBytes=bs,blockCount=count,bootstrap=first,candidates=candidates,chosen=chosen,containerMap=containerMap,volumeBlock=voladdr,volumeSHA=sha(vol),volumeMap=volumeMap,fsBlock=fsaddr,fsSHA=sha(fs),recordTypes=recordTypes,rows=rows),separators=(',',':')))
