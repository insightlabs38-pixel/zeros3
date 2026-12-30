"""Independent width-aware HDF5 userblock physical map; no source rewriting."""
import pathlib,sys,struct,math,itertools,hashlib,json
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest()
s=pathlib.Path('studies/4464/reference.py').read_text();exec(s[s.index('M=(1<<32)'):s.index('def parse(')])
def parse(b,base,w,lw):
 def span(a,n):
  assert 0<=a<=len(b)-base and 0<=n<=len(b)-base-a;return b[base+a:base+a+n]
 def u(a,n):return int.from_bytes(span(a,n),'little')
 def check(a,n):assert lookup3(span(a,n))==u(a+n,4),(a,n)
 assert span(0,8)==b'\x89HDF\r\n\x1a\n' and span(8,1)[0] in (2,3) and span(9,2)==bytes([w,lw]);assert u(12,w)==base and u(12+2*w,w)==len(b);check(0,12+4*w);root=u(12+3*w,w)
 def msgs(a):
  assert span(a,5)==b'OHDR\x02';f=u(a+5,1);p=a+6+(16 if f&32 else 0)+(4 if f&16 else 0);n=1<<(f&3);length=u(p,n);p+=n;end=p+length;check(a,end-a);m={}
  while p+4<=end:
   ty=u(p,1);sz=u(p+1,2);hdr=6 if f&4 else 4;assert p+hdr+sz<=end and ty!=16
   if ty:assert ty not in m;m[ty]=span(p+hdr,sz)
   p+=hdr+sz
  assert not any(span(p,end-p));return m
 l=msgs(root)[6];assert l[:2]==b'\x01\0' and l[3:-w]==b'weather';ds=int.from_bytes(l[-w:],'little');m=msgs(ds);d=m[1];rank=d[1];assert rank==2 and d[0]==2 and d[3]==1
 shape=[int.from_bytes(d[4+i*lw:4+(i+1)*lw],'little') for i in range(rank)];mx=[int.from_bytes(d[4+(rank+i)*lw:4+(rank+i+1)*lw],'little') for i in range(rank)] if d[2]&1 else shape
 v=m[8];assert v[:2]==b'\x04\x02' and v[3]==rank+1;n=v[4];dims=[int.from_bytes(v[5+i*n:5+(i+1)*n],'little') for i in range(rank+1)];ch=dims[:-1];elem=dims[-1];idx=v[5+(rank+1)*n];tail=v[6+(rank+1)*n:];coords=list(itertools.product(*[range(0,x,y) for x,y in zip(shape,ch)]));rows=[];undef=(1<<(w*8))-1
 def add(c,a,n,mask):
  assert n>0 and a!=undef;z=span(a,n);rows.append(dict(coordinates=list(c),offset=base+a,wireBytes=n,wireSHA=sha(z),mask=mask))
 if idx==1:
  assert len(coords)==1 and len(tail)==w+lw+4;n=int.from_bytes(tail[:lw],'little');mask=int.from_bytes(tail[lw:lw+4],'little');a=int.from_bytes(tail[lw+4:],'little');add(coords[0],a,n,mask)
 elif idx==2:
  assert len(tail)==w;a=int.from_bytes(tail,'little');n=math.prod(ch)*elem
  for i,c in enumerate(coords):add(c,a+i*n,n,0)
 elif idx==3:
  assert len(tail)==1+w;a=int.from_bytes(tail[1:],'little');assert span(a,6)==b'FAHD\0\x01';es=u(a+6,1);pb=u(a+7,1);count=u(a+8,lw);data=u(a+8+lw,w);check(a,8+lw+w);assert count==len(coords) and es>w+4
  assert span(data,6)==b'FADB\0\x01' and u(data+6,w)==a;prefix=6+w;pageSize=1<<pb;pages=(count+pageSize-1)//pageSize
  if pages==1:
   check(data,prefix+count*es);runs=[(0,count,data+prefix)]
  else:
   bmp=(pages+7)//8;check(data,prefix+bmp);runs=[]
   for j in range(pages):
    if not u(data+prefix+j//8,1)&(128>>(j%8)):continue
    n=min(pageSize,count-j*pageSize);p=data+prefix+bmp+4+j*(pageSize*es+4);check(p,n*es);runs.append((j*pageSize,n,p))
  for start,count,p0 in runs:
   for i in range(count):
    p=p0+i*es;a=u(p,w);n=u(p+w,es-w-4);mask=u(p+es-4,4)
    if a==undef:assert n==0 and mask==0;continue
    add(coords[start+i],a,n,mask)
 elif idx==5:
  a=int.from_bytes(tail[-w:],'little');assert span(a,6)==b'BTHD\0\x0b';ns=u(a+6,4);rs=u(a+10,2);depth=u(a+12,2);assert depth==0;leaf=u(a+16,w);nc=u(a+16+w,2);total=u(a+18+w,lw);check(a,18+w+lw);assert total==nc and span(leaf,6)==b'BTLF\0\x0b';check(leaf,6+nc*rs);sb=rs-w-4-2*8;assert sb>0
  for i in range(nc):
   p=leaf+6+i*rs;address=u(p,w);n=u(p+w,sb);mask=u(p+w+sb,4);c=[u(p+w+sb+4+j*8,8)*ch[j] for j in range(rank)];add(c,address,n,mask)
 return dict(base=base,root=base+root,objectHeader=base+ds,shape=shape,chunk=ch,indexType=idx,chunks=sorted(rows,key=lambda c:c['coordinates']),userblockSHA=sha(b[:base]))
rows=[]
for q in json.load(open('studies/4522/out/result.json'))['rows']:
 b=(root/q['file']).read_bytes();assert sha(b)==q['fileSHA'];r=parse(b,q['userblock'],q['offsetSize'],q['lengthSize']);assert r['shape']==q['shape'] and r['chunk']==q['chunk'] and r['indexType']==q['indexType']
 if r['indexType']!=4:assert r['chunks']==q['chunks'],q['file']
 rows.append(dict(file=q['file'],fileSHA=q['fileSHA'],offsetSize=q['offsetSize'],lengthSize=q['lengthSize'],**r))
print(json.dumps(dict(rows=rows,files=len(rows),verified=sum(r['indexType']!=4 for r in rows),chunks=sum(len(r['chunks']) for r in rows),wireBytes=sum(c['wireBytes'] for r in rows for c in r['chunks'])),separators=(',',':')))
