import pathlib,sys,hashlib,json,struct,math,itertools
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest()
def parse_legacy(b,target):
 u=lambda a,n:int.from_bytes(b[a:a+n],'little')
 def span(a,n):assert 0<=a<=len(b) and 0<=n<=len(b)-a;return b[a:a+n]
 assert span(0,8)==b'\x89HDF\r\n\x1a\n' and b[8]==0 and b[13]==8 and b[14]==8
 base=u(24,8);eof=u(40,8);assert base==0 and eof==len(b);root=u(64,8)
 def messages(a):
  assert span(a,1)==b'\x01';n=u(a+2,2);size=u(a+8,4);span(a+16,size);pos=a+16;end=pos+size;result={}
  for i in range(n):
   assert pos+8<=end;ty=u(pos,2);sz=u(pos+2,2);flags=u(pos+4,1);assert sz%8==0 and pos+8+sz<=end
   if ty:assert ty not in result;result[ty]=(span(pos+8,sz),flags)
   pos+=8+sz
  assert pos==end;return result
 rm=messages(root);sym=rm[17][0];gb=int.from_bytes(sym[:8],'little');heap=int.from_bytes(sym[8:16],'little');assert span(heap,8)==b'HEAP\0\0\0\0';hs=u(heap+8,8);hp=u(heap+24,8);h=span(hp,hs)
 def name(off):
  assert 0<=off<len(h);end=h.index(0,off);return h[off:end].decode()
 def node(a,typ,keysize,seen,wantlevel=None):
  assert a not in seen;seen.add(a);assert span(a,4)==b'TREE' and u(a+4,1)==typ;level=u(a+5,1);n=u(a+6,2);assert n>0 and (wantlevel is None or level==wantlevel)
  pos=a+24;span(pos,n*(keysize+8)+keysize);keys=[]
  for _ in range(n):keys.append((span(pos,keysize),u(pos+keysize,8)));pos+=keysize+8
  if level:
   out=[]
   for _,child in keys:out.extend(node(child,typ,keysize,seen,level-1))
   return out
  return keys
 group_nodes=set();g=[]
 for _,sn in node(gb,0,8,group_nodes):
  assert span(sn,5)==b'SNOD\x01';n=u(sn+6,2);span(sn+8,n*40)
  for i in range(n):
   off=sn+8+40*i;g.append((name(u(off,8)),u(off+8,8)))
 matches=[v for v in g if v[0]==target];assert len(matches)==1;dsname,ds=matches[0];dm=messages(ds);d=dm[1][0];assert d[0]==1;rank=d[1];assert 1<=rank<=8
 shape=[int.from_bytes(d[8+8*i:16+8*i],'little') for i in range(rank)];layout=dm[8][0];assert layout[0]==3 and layout[1]==2 and layout[2]==rank+1
 ib=int.from_bytes(layout[3:11],'little');dims=[int.from_bytes(layout[11+4*i:15+4*i],'little') for i in range(rank+1)];assert all(x>0 for x in dims);chunksize=dims[:-1];dtype=dm[3][0];assert int.from_bytes(dtype[4:8],'little')==dims[-1]
 filters=[]
 if 11 in dm:
  f=dm[11][0];assert f[0]==1;nf=f[1];p=8
  for _ in range(nf):
   fid,nlen,fl,nv=struct.unpack_from("<HHHH",f,p);assert nlen%8==0;p+=8+nlen;params=list(struct.unpack_from("<"+"I"*nv,f,p));p+=4*(nv+nv%2);filters.append(dict(id=fid,flags=fl,params=params))
  assert p==len(f)
 tree_nodes=set();entries=[];coords=set();ranges=[]
 for k,off in node(ib,1,8+8*(rank+1),tree_nodes):
  sz,mask=struct.unpack_from('<II',k);xy=list(struct.unpack_from('<'+'Q'*(rank+1),k,8));assert xy[-1]==0 and all(0<=xy[i]<shape[i] and xy[i]%chunksize[i]==0 for i in range(rank));assert mask<1<<len(filters) and sz>0 and tuple(xy) not in coords;coords.add(tuple(xy));wire=span(off,sz);ranges.append((off,off+sz))
  entries.append(dict(coordinates=xy[:-1],offset=off,wireBytes=sz,wireSHA=sha(wire),mask=mask))
 ranges.sort();assert all(a[1]<=b[0] for a,b in zip(ranges,ranges[1:]));entries.sort(key=lambda q:q['coordinates'])
 return dict(name=dsname,objectHeader=ds,rootGroup=root,chunkTree=ib,treeNodes=len(tree_nodes),groupNodes=len(group_nodes),shape=shape,chunk=chunksize,bits=dims[-1]*8,filters=filters,indexType=0,chunks=entries)

M=(1<<32)-1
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
def parse_modern(b):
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
 layout=m[8];assert layout[0:2]==b'\x04\x02' and layout[3]==rank+1;dimsize=layout[4];dims=[int.from_bytes(layout[5+i*dimsize:5+(i+1)*dimsize],'little') for i in range(rank+1)];index=layout[5+(rank+1)*dimsize];tail=layout[6+(rank+1)*dimsize:];elem=dims[-1];chunk=dims[:-1];filters=[]
 if 11 in m:
  f=m[11];assert f[0]==2;nf=f[1];p=2
  for _ in range(nf):
   fid=struct.unpack_from("<H",f,p)[0];p+=2;assert fid<256;fl,nv=struct.unpack_from("<HH",f,p);p+=4;params=list(struct.unpack_from("<"+"I"*nv,f,p));p+=4*nv;filters.append(dict(id=fid,flags=fl,params=params))
  assert p==len(f)
 coords=list(itertools.product(*[range(0,n,k) for n,k in zip(shape,chunk)]));records=[];indexAddr=None
 def add(coord,off,n,mask):
  assert n>0 and off+n<=len(b);records.append(dict(coordinates=list(coord),offset=off,wireBytes=n,wireSHA=sha(span(off,n)),mask=mask))
 if index==1:
  assert len(coords)==1 and layout[2]==2 and len(tail)==20;n=int.from_bytes(tail[:8],'little');mask=int.from_bytes(tail[8:12],'little');off=int.from_bytes(tail[12:20],'little');add(coords[0],off,n,mask)
 elif index==2:
  assert not filters and len(tail)==8;off=int.from_bytes(tail,'little');n=math.prod(chunk)*elem
  for i,c in enumerate(coords):add(c,off+i*n,n,0)
 elif index==3:
  assert len(tail)==9;pagebits=tail[0];indexAddr=int.from_bytes(tail[1:],'little');a=indexAddr;assert span(a,6)==b'FAHD\0'+bytes([bool(filters)]);es=b[a+6];pb=b[a+7];n=u(a+8,8);data=u(a+16,8);checksum(a,24)
  assert pb==pagebits and n==len(coords) and n<=1<<pb and (es>=13 if filters else es==8);assert span(data,6)==b'FADB\0'+bytes([bool(filters)]) and u(data+6,8)==a;checksum(data,14+n*es)
  for i,c in enumerate(coords):
   off=data+14+i*es;address=u(off,8);size=u(off+8,es-12) if filters else math.prod(chunk)*elem;mask=u(off+es-4,4) if filters else 0
   if address==(1<<64)-1:assert not filters or size==0 and mask==0;continue
   add(c,address,size,mask)
 else:indexAddr=int.from_bytes(tail[-8:],'little')
 return dict(root=root,objectHeader=ds,shape=shape,maxdims=maxdims,chunk=chunk,bits=elem*8,filters=filters,indexType=index,indexAddr=indexAddr,layoutTail=tail.hex(),chunks=records)


rows=[]
for q in json.load(open('studies/4484/out/result.json'))['rows']:
 b=(root/q['file']).read_bytes();assert sha(b)==q['fileSHA'];r=parse_modern(b) if q['modern'] else parse_legacy(b,'weather')
 for k in ('shape','chunk','bits','filters','indexType'):assert r[k]==q[k],(q['file'],k,r[k],q[k])
 assert r['chunks']==[{k:c[k] for k in ('coordinates','offset','wireBytes','wireSHA','mask')} for c in q['chunks']],q['file']
 rows.append(dict(file=q['file'],fileSHA=q['fileSHA'],modern=q['modern'],**r));print(q['file'],len(r['chunks']),file=sys.stderr,flush=True)
print(json.dumps(dict(rows=rows,files=len(rows),chunks=sum(len(r['chunks']) for r in rows),wireBytes=sum(c['wireBytes'] for r in rows for c in r['chunks'])),separators=(',',':')))
