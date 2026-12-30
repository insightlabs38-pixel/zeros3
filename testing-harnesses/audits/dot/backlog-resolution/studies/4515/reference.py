"""Independent width-aware HDF5 userblock physical map; no source rewriting."""
import pathlib,sys,struct,math,itertools,hashlib,json
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest()
s=pathlib.Path('studies/4464/reference.py').read_text();exec(s[s.index('M=(1<<32)'):s.index('def parse(')])
def parse(b,base,w):
 def span(a,n):
  assert 0<=a<=len(b)-base and 0<=n<=len(b)-base-a;return b[base+a:base+a+n]
 def u(a,n):return int.from_bytes(span(a,n),'little')
 def check(a,n):assert lookup3(span(a,n))==u(a+n,4),(a,n)
 assert span(0,8)==b'\x89HDF\r\n\x1a\n' and span(8,1)[0] in (2,3) and span(9,2)==bytes([w,w]);assert u(12,w)==base and u(12+2*w,w)==len(b);check(0,12+4*w);root=u(12+3*w,w)
 def msgs(a):
  assert span(a,5)==b'OHDR\x02';f=u(a+5,1);p=a+6+(16 if f&32 else 0)+(4 if f&16 else 0);n=1<<(f&3);length=u(p,n);p+=n;end=p+length;check(a,end-a);m={}
  while p+4<=end:
   ty=u(p,1);sz=u(p+1,2);hdr=6 if f&4 else 4;assert p+hdr+sz<=end and ty!=16
   if ty:assert ty not in m;m[ty]=span(p+hdr,sz)
   p+=hdr+sz
  assert not any(span(p,end-p));return m
 l=msgs(root)[6];assert l[:2]==b'\x01\0' and l[3:-w]==b'weather';ds=int.from_bytes(l[-w:],'little');m=msgs(ds);d=m[1];rank=d[1];assert rank==2 and d[0]==2 and d[3]==1
 shape=[int.from_bytes(d[4+i*w:4+(i+1)*w],'little') for i in range(rank)];mx=[int.from_bytes(d[4+(rank+i)*w:4+(rank+i+1)*w],'little') for i in range(rank)] if d[2]&1 else shape
 v=m[8];assert v[:2]==b'\x04\x02' and v[3]==rank+1;n=v[4];dims=[int.from_bytes(v[5+i*n:5+(i+1)*n],'little') for i in range(rank+1)];ch=dims[:-1];elem=dims[-1];idx=v[5+(rank+1)*n];tail=v[6+(rank+1)*n:];coords=list(itertools.product(*[range(0,x,y) for x,y in zip(shape,ch)]));rows=[];undef=(1<<(w*8))-1
 def add(c,a,n,mask):
  assert n>0 and a!=undef;z=span(a,n);rows.append(dict(coordinates=list(c),offset=base+a,wireBytes=n,wireSHA=sha(z),mask=mask))
 if idx==1:
  assert len(coords)==1 and len(tail)==2*w+4;n=int.from_bytes(tail[:w],'little');mask=int.from_bytes(tail[w:w+4],'little');a=int.from_bytes(tail[w+4:],'little');add(coords[0],a,n,mask)
 elif idx==2:
  assert len(tail)==w;a=int.from_bytes(tail,'little');n=math.prod(ch)*elem
  for i,c in enumerate(coords):add(c,a+i*n,n,0)
 elif idx==3:
  assert len(tail)==1+w;a=int.from_bytes(tail[1:],'little');assert span(a,6)==b'FAHD\0\x01';es=u(a+6,1);pb=u(a+7,1);count=u(a+8,w);data=u(a+8+w,w);check(a,8+2*w);assert count==len(coords) and count<=1<<pb and es>w+4
  assert span(data,6)==b'FADB\0\x01' and u(data+6,w)==a;prefix=6+w;check(data,prefix+count*es)
  for i,c in enumerate(coords):
   p=data+prefix+i*es;a=u(p,w);n=u(p+w,es-w-4);mask=u(p+es-4,4)
   if a==undef:assert n==0 and mask==0;continue
   add(c,a,n,mask)
 elif idx==5:
  indexAddr=int.from_bytes(tail[-w:],'little')
 return dict(base=base,root=base+root,objectHeader=base+ds,shape=shape,chunk=ch,indexType=idx,chunks=sorted(rows,key=lambda c:c['coordinates']),userblockSHA=sha(b[:base]),indexAddr=indexAddr if idx==5 else None)
rows=[]
for study in (4514,):
 for q in json.load(open(f'studies/{study}/out/result.json'))['rows']:
  if q['indexType']!=5:continue
  original=(root/q['file']).read_bytes();assert sha(original)==q['fileSHA'];base=q['userblock'];w=q['offsetSize'];meta=parse(original,base,w);b=original[base:];a=meta['indexAddr'];assert b[a:a+6]==b'BTHD\0\x0b';assert lookup3(b[a:a+18+2*w])==int.from_bytes(b[a+18+2*w:a+22+2*w],'little')
  nsize,rsize,depth=struct.unpack_from('<IHH',b,a+6);ptr=int.from_bytes(b[a+16:a+16+w],'little');nr=int.from_bytes(b[a+16+w:a+18+w],'little');total=int.from_bytes(b[a+18+w:a+18+2*w],'little');rank=len(meta['shape']);sizebytes=rsize-w-4-8*rank;assert 1<=sizebytes<=8
  cap=[(nsize-10)//rsize];tot=[cap[0]];nbytes=max(1,(cap[0].bit_length()+7)//8);pbytes=[0];tbytes=[0]
  for level in range(1,depth+1):
   tb=0 if level==1 else max(1,(tot[level-1].bit_length()+7)//8);p=w+nbytes+tb;c=(nsize-10-p)//(rsize+p);cap.append(c);tot.append(c+(c+1)*tot[level-1]);pbytes.append(p);tbytes.append(tb)
  seen=set();records=[];nodes=[];metaBytes=22+2*w
  def walk(addr,nr,level,expectedTotal):
   global metaBytes
   assert addr not in seen and 0<nr<=cap[level] and addr+nsize<=len(b);seen.add(addr);assert b[addr:addr+6]==(b'BTLF' if level==0 else b'BTIN')+b'\0\x0b'
   length=6+nr*rsize+(nr+1)*pbytes[level] if level else 6+nr*rsize
   assert lookup3(b[addr:addr+length])==int.from_bytes(b[addr+length:addr+length+4],'little');metaBytes+=length+4;nodes.append(dict(address=base+addr,level=level,records=nr,bytes=length+4))
   start=len(records)
   for j in range(nr):
    p=addr+6+j*rsize;off=int.from_bytes(b[p:p+w],'little');sz=int.from_bytes(b[p+w:p+w+sizebytes],'little');mask=int.from_bytes(b[p+w+sizebytes:p+w+4+sizebytes],'little');xy=list(struct.unpack_from('<'+'Q'*rank,b,p+w+4+sizebytes));coord=[k*x for k,x in zip(meta['chunk'],xy)];assert all(x<n for x,n in zip(coord,meta['shape'])) and sz>0 and off+sz<=len(b) and mask in (0,1)
    records.append(dict(coordinates=coord,offset=base+off,wireBytes=sz,wireSHA=sha(b[off:off+sz]),mask=mask))
   if level:
    startp=addr+6+nr*rsize
    for j in range(nr+1):
     x=startp+j*pbytes[level];ch=int.from_bytes(b[x:x+w],'little');n=int.from_bytes(b[x+w:x+w+nbytes],'little');tc=n if not tbytes[level] else int.from_bytes(b[x+w+nbytes:x+pbytes[level]],'little');walk(ch,n,level-1,tc)
   assert len(records)-start==expectedTotal,(addr,nr,level,expectedTotal,len(records)-start)
  walk(ptr,nr,depth,total);records.sort(key=lambda c:c['coordinates']);assert records==q['chunks'];assert len(records)==total
  rows.append(dict(file=q['file'],sourceStudy=study,fileSHA=q['fileSHA'],depth=depth,root=base+ptr,recordSize=rsize,nodeSize=nsize,capacity=cap,totalCapacity=tot,nodes=nodes,metadataBytes=metaBytes,chunks=records));print(q['file'],depth,len(nodes),len(records),file=sys.stderr,flush=True)
print(json.dumps(dict(rows=rows,files=len(rows),chunks=sum(len(r['chunks']) for r in rows),wireBytes=sum(c['wireBytes'] for r in rows for c in r['chunks']),nodes=sum(len(r['nodes']) for r in rows),maxDepth=max(r['depth'] for r in rows)),separators=(',',':')))
