"""Independent HDF5 v3 superblock, compact v2 object header, layout v4, selected physical indexes."""
import pathlib,sys,hashlib,json,struct,math,itertools
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest();M=(1<<32)-1
def rot(x,n):return ((x<<n)|(x>>(32-n)))&M
def lookup3(buf):
 a=b=c=(0xdeadbeef+len(buf))&M;pos=0
 while len(buf)-pos>12:
  x,y,z=struct.unpack_from('<III',buf,pos);a=(a+x)&M;b=(b+y)&M;c=(c+z)&M
  a=(a-c)&M;a^=rot(c,4);c=(c+b)&M;b=(b-a)&M;b^=rot(a,6);a=(a+c)&M;c=(c-b)&M;c^=rot(b,8);b=(b+a)&M;a=(a-c)&M;a^=rot(c,16);c=(c+b)&M;b=(b-a)&M;b^=rot(a,19);a=(a+c)&M;c=(c-b)&M;c^=rot(b,4);b=(b+a)&M;pos+=12
 tail=buf[pos:]
 if not tail:return c
 x,y,z=struct.unpack('<III',tail+b'\0'*(12-len(tail)));a=(a+x)&M;b=(b+y)&M;c=(c+z)&M
 c^=b;c=(c-rot(b,14))&M;a^=c;a=(a-rot(c,11))&M;b^=a;b=(b-rot(a,25))&M;c^=b;c=(c-rot(b,16))&M;a^=c;a=(a-rot(c,4))&M;b^=a;b=(b-rot(a,14))&M;c^=b;c=(c-rot(b,24))&M;return c
def parse(b):
 def span(a,n):assert 0<=a<=len(b) and 0<=n<=len(b)-a;return b[a:a+n]
 def u(a,n):return int.from_bytes(span(a,n),'little')
 def checksum(a,n):assert lookup3(span(a,n))==u(a+n,4),(a,n,lookup3(span(a,n)),u(a+n,4))
 assert span(0,8)==b'\x89HDF\r\n\x1a\n' and b[8] in (2,3) and b[9:11]==b'\x08\x08' and u(12,8)==0 and u(28,8)==len(b);checksum(0,44);root=u(36,8)
 def messages(a):
  assert span(a,5)==b'OHDR\x02';flags=b[a+5];pos=a+6
  if flags&32:pos+=16
  if flags&16:pos+=4
  n=1<<(flags&3);size=u(pos,n);pos+=n;end=pos+size;span(pos,size);checksum(a,end-a);m={}
  while end-pos>=4:
   ty=b[pos];sz=u(pos+1,2);fl=b[pos+3];hdr=6 if flags&4 else 4;assert pos+hdr+sz<=end and ty!=16
   if ty:assert ty not in m;m[ty]=span(pos+hdr,sz)
   pos+=hdr+sz
  assert not any(span(pos,end-pos));return m
 m=messages(root);link=m[6];assert link[:2]==b'\x01\0';n=link[2];assert link[3:3+n]==b'weather';ds=int.from_bytes(link[3+n:3+n+8],'little');m=messages(ds)
 d=m[1];assert d[0]==2 and d[3]==1;rank=d[1];shape=list(struct.unpack_from('<'+'Q'*rank,d,4));maxdims=list(struct.unpack_from('<'+'Q'*rank,d,4+rank*8)) if d[2]&1 else shape
 layout=m[8];assert layout[0:2]==b'\x04\x02' and layout[3]==rank+1;dimsize=layout[4];dims=[int.from_bytes(layout[5+i*dimsize:5+(i+1)*dimsize],'little') for i in range(rank+1)];index=layout[5+(rank+1)*dimsize];tail=layout[6+(rank+1)*dimsize:];elem=dims[-1];chunk=dims[:-1];params=[]
 if 11 in m:
  f=m[11];assert f[:2]==b'\x02\x01';fid,fl,nv=struct.unpack_from('<HHH',f,2);assert fid==4 and nv==4;params=list(struct.unpack_from('<IIII',f,8))
 coords=list(itertools.product(*[range(0,n,k) for n,k in zip(shape,chunk)]));records=[];indexAddr=None
 def add(coord,off,n,mask):
  assert n>0 and off+n<=len(b);records.append(dict(coordinates=list(coord),offset=off,wireBytes=n,wireSHA=sha(span(off,n)),mask=mask))
 if index==1:
  assert len(coords)==1 and layout[2]==2 and len(tail)==20;n=int.from_bytes(tail[:8],'little');mask=int.from_bytes(tail[8:12],'little');off=int.from_bytes(tail[12:20],'little');add(coords[0],off,n,mask)
 elif index==2:
  assert not params and len(tail)==8;off=int.from_bytes(tail,'little');n=math.prod(chunk)*elem
  for i,c in enumerate(coords):add(c,off+i*n,n,0)
 elif index==3:
  assert len(tail)==9;pagebits=tail[0];indexAddr=int.from_bytes(tail[1:],'little');a=indexAddr;assert span(a,6)==b'FAHD\0\x01';es=b[a+6];pb=b[a+7];n=u(a+8,8);data=u(a+16,8);checksum(a,24)
  assert pb==pagebits and n==len(coords) and es>=13;assert span(data,6)==b'FADB\0\x01' and u(data+6,8)==a
  pageSize=1<<pb;npages=(n+pageSize-1)//pageSize;bitmapSize=(npages+7)//8 if npages>1 else 0
  initialized=[];metadataBytes=28+14+bitmapSize+4
  if npages==1:checksum(data,14+n*es)
  else:checksum(data,14+bitmapSize)
  for page in range(npages):
   if npages>1:
    if not (b[data+14+page//8]&(128>>(page%8))):continue
    loc=data+14+bitmapSize+4+page*(pageSize*es+4);entries=min(pageSize,n-page*pageSize);checksum(loc,entries*es);metadataBytes+=entries*es+4
   else:loc=data+14;entries=n;metadataBytes+=entries*es
   initialized.append(page)
   for j in range(entries):
    i=page*pageSize+j;c=coords[i];off=loc+j*es;address=u(off,8);size=u(off+8,es-12);mask=u(off+es-4,4)
    if address==(1<<64)-1:assert size==0 and mask==0;continue
    add(c,address,size,mask)
 else:indexAddr=int.from_bytes(tail[-8:],'little')
 return dict(root=root,objectHeader=ds,shape=shape,maxdims=maxdims,chunk=chunk,bits=elem*8,params=params,indexType=index,indexAddr=indexAddr,layoutTail=tail.hex(),chunks=records,pages=npages,initializedPages=initialized,metadataBytes=metadataBytes)
rows=[]
for q in json.load(open('studies/4465/out/result.json'))['rows']:
 b=(root/q['file']).read_bytes();assert sha(b)==q['fileSHA'];r=parse(b)
 for k in ('shape','maxdims','chunk','bits','params','indexType'):assert r[k]==q[k],(q['file'],k,r[k],q[k])
 if r['indexType'] in (1,2,3):assert r['chunks']==q['chunks'],q['file']
 rows.append(dict(file=q['file'],fileSHA=q['fileSHA'],**r));print(q['file'],r['indexType'],len(r['chunks']),file=sys.stderr,flush=True)
print(json.dumps(dict(rows=rows,files=len(rows),verified=sum(r['indexType'] in (1,2,3) for r in rows),chunks=sum(len(r['chunks']) for r in rows),wireBytes=sum(c['wireBytes'] for r in rows for c in r['chunks'])),separators=(',',':')))
