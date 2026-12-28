import pathlib,sys,struct,json,hashlib,copy,zlib,pyarrow.parquet as pq,pyarrow as pa
# Compact Thrift typed tree. Preserve unknown nested types/values; only
# explicitly enumerated file-relative footer fields are edited.
def uv(v):
 assert v>=0;b=bytearray()
 while v>=128:b.append((v&127)|128);v>>=7
 b.append(v);return bytes(b)
def zz(v):return v*2 if v>=0 else -2*v-1
def unz(v):return -(v//2)-1 if v&1 else v//2
class Reader:
 def __init__(self,b,at=0):self.b=b;self.at=at
 def take(self,n):assert 0<=n<=len(self.b)-self.at;v=self.b[self.at:self.at+n];self.at+=n;return v
 def u(self):
  v=0
  for i in range(10):
   x=self.take(1)[0];v|=(x&127)<<(7*i)
   if x<128:return v
  raise ValueError('varint')
 def val(self,t,item=False):
  if t in (1,2):return self.take(1)[0]==1 if item else t==1
  if t==3:return self.take(1)[0]
  if t in (4,5,6):return unz(self.u())
  if t==7:return self.take(8)
  if t==8:return self.take(self.u())
  if t in (9,10):
   h=self.take(1)[0];n=h>>4;k=h&15
   if n==15:n=self.u()
   return k,[self.val(k,True)for _ in range(n)]
  if t==11:
   n=self.u()
   if not n:return 0,0,[]
   h=self.take(1)[0];k=h>>4;v=h&15
   return k,v,[(self.val(k,True),self.val(v,True))for _ in range(n)]
  if t==12:return self.st()
  raise ValueError(('type',t))
 def st(self):
  out={};last=0
  while True:
   h=self.take(1)[0]
   if h==0:return out
   k=h&15;d=h>>4;i=last+d if d else unz(self.u());assert i>0 and i not in out;out[i]=(k,self.val(k));last=i
def enc(t,v,item=False):
 if t in (1,2):return bytes([1 if v else 2])if item else b''
 if t==3:return bytes([v])
 if t in (4,5,6):return uv(zz(v))
 if t==7:return v
 if t==8:return uv(len(v))+v
 if t in (9,10):
  k,a=v;n=len(a);head=bytes([(min(n,15)<<4)|k]);return head+(uv(n)if n>=15 else b'')+b''.join(enc(k,x,True)for x in a)
 if t==11:
  k,q,a=v;return uv(len(a))+(bytes([(k<<4)|q])+b''.join(enc(k,x,True)+enc(q,y,True)for x,y in a)if a else b'')
 if t==12:return st(v)
 raise ValueError(('type',t))
def st(v):
 b=bytearray();last=0
 for i,(t,x)in v.items():
  if t in (1,2):t=1 if x else 2
  d=i-last
  if 0<d<=15:b.append((d<<4)|t)
  else:b.append(t);b+=uv(zz(i))
  b+=enc(t,x);last=i
 b.append(0);return bytes(b)
def val(d,k):return d[k][1]
def setv(d,k,v):d[k]=(d[k][0],v)
def sha(b):return hashlib.sha256(b).hexdigest()
def project(path,selected,outpath):
 b=path.read_bytes();assert b[:4]==b[-4:]==b'PAR1';fsize=struct.unpack_from('<I',b,len(b)-8)[0];fstart=len(b)-8-fsize;rd=Reader(b,fstart);footer=rd.st();assert rd.at==len(b)-8
 assert not any(k>9 for k in footer) and 8 not in footer and 9 not in footer
 if 5 in footer:
  for kv in val(footer,5)[1]:
   assert val(kv,1) not in (b'pandas',b'geo'),'file-wide metadata needs explicit projection policy'
 groups=val(footer,4)[1];assert len(set(selected))==len(selected)and all(0<=i<len(groups) for i in selected)
 dest=bytearray(b'PAR1');newgroups=[];indices=[];blooms=[];chunks=[];spans=[]
 for ordinal,gi in enumerate(selected):
  g=copy.deepcopy(groups[gi]);assert all(k<=7 for k in g);cols=val(g,1)[1];first=len(dest)
  for ci,c in enumerate(cols):
   assert all(k<=9 for k in c) and 8 not in c and 9 not in c and (1 not in c or val(c,1)==b'')
   md=val(c,3);assert all(k<=17 for k in md),'unknown offset fields';assert 14 in md or 15 not in md
   if 14 in md:
    bo=val(md,14);assert 4<=bo<fstart;br=Reader(b,bo);bh=br.st();bn=val(bh,1);assert bn>0 and bn%32==0 and all(val(bh,k)=={1:(12,{})}for k in [2,3,4]);bl=br.at-bo+bn;assert bo+bl<=fstart and (15 not in md or val(md,15)==bl);blooms.append((md,bo,bl));spans.append((bo,bo+bl))
   starts=[val(md,k)for k in (9,10,11)if k in md];start=min(starts);length=val(md,7);end=start+length;assert 4<=start<end<=fstart and all(start<=x<end for x in starts)
   old_pages={};a=start
   while a<end:
    r=Reader(b,a);h=r.st();comp=val(h,3);z=r.at+comp;assert comp>=0 and z<=end
    if 4 in h:assert val(h,4)&0xffffffff==zlib.crc32(b[r.at:z])
    old_pages[a]=(z-a,val(h,1));a=z
   assert a==end;off=len(dest);delta=off-start;dest+=b[start:end]
   chunks.append(dict(source_group=gi,column=ci,source=start,dest=off,bytes=length,sha=sha(b[start:end])));spans.append((start,end))
   for k in (9,10,11):
    if k in md:setv(md,k,val(md,k)+delta)
   setv(c,2,0) # deprecated offset; no separate ColumnMetaData retained
   for k,sz,kind in [(4,5,'offset'),(6,7,'column')]:
    assert (k in c)==(sz in c)
    if k in c:indices.append((c,k,sz,kind,start,end,delta,old_pages));spans.append((val(c,k),val(c,k)+val(c,sz)))
  if 5 in g:setv(g,5,first)
  if 7 in g:
   if ordinal<=32767:setv(g,7,ordinal)
   else:del g[7]
  newgroups.append(g)
 sorted_spans=sorted(spans);assert all(x[1]<=y[0]for x,y in zip(sorted_spans,sorted_spans[1:]))
 indexrows=[]
 for c,k,sz,kind,start,end,delta,pg in indices:
  off=val(c,k);n=val(c,sz);assert 4<=off<off+n<=fstart;v=b[off:off+n]
  if kind=='offset':
   rd=Reader(v);x=rd.st();assert rd.at==len(v);prev=-1
   for loc in val(x,1)[1]:
    o=val(loc,1);size=val(loc,2);row=val(loc,3);assert o in pg and pg[o][0]==size and pg[o][1]in (0,3)and row>prev;prev=row;setv(loc,1,o+delta)
   v=st(x)
  setv(c,k,len(dest));setv(c,sz,len(v));dest+=v;indexrows.append(dict(kind=kind,source=off,source_bytes=n,dest_bytes=len(v),sha=sha(v)))
 bloomrows=[]
 for md,off,n in blooms:
  z=b[off:off+n];setv(md,14,len(dest));dest+=z;bloomrows.append(dict(old=off,new=val(md,14),bytes=n,sha=sha(z),has_length=15 in md))
 setv(footer,3,sum(val(g,3)for g in newgroups));kt=val(footer,4)[0];setv(footer,4,(kt,newgroups));ft=st(footer);dest+=ft+struct.pack('<I',len(ft))+b'PAR1';outpath.write_bytes(dest)
 inp=pq.ParquetFile(path,page_checksum_verification=True,arrow_extensions_enabled=False);out=pq.ParquetFile(outpath,page_checksum_verification=True,arrow_extensions_enabled=False);expect=pa.concat_tables([inp.read_row_group(i)for i in selected])if selected else pa.Table.from_batches([],schema=inp.schema_arrow)
 assert out.read().equals(expect) and out.metadata.num_row_groups==len(selected)
 for j,i in enumerate(selected):
  for ci in range(inp.metadata.num_columns):
   a=inp.metadata.row_group(i).column(ci);z=out.metadata.row_group(j).column(ci);assert a.has_offset_index==z.has_offset_index and a.has_column_index==z.has_column_index and a.to_dict().get('geo_statistics')==z.to_dict().get('geo_statistics')
 for q in chunks:assert sha(dest[q['dest']:q['dest']+q['bytes']])==q['sha']
 return dict(source=path.name,source_sha=sha(b),selected=selected,rows=expect.num_rows,bytes=len(dest),source_bytes=len(b),sha=sha(dest),page_chunks=len(chunks),page_bytes=sum(q['bytes']for q in chunks),offset_indexes=sum(q['kind']=='offset'for q in indexrows),column_indexes=sum(q['kind']=='column'for q in indexrows),chunks=chunks,indexes=indexrows,blooms=bloomrows)
import ctypes,random
lib=ctypes.CDLL('libxxhash.so.0');lib.XXH64.argtypes=[ctypes.c_void_p,ctypes.c_size_t,ctypes.c_uint64];lib.XXH64.restype=ctypes.c_uint64
salts=[0x47b6137b,0x44974d91,0x8824ad5b,0xa2b7289d,0x705495c7,0x2df1424b,0x9efc4947,0x5c6bfb31]
def check(bits,v):
 raw=v.encode('utf8');h=lib.XXH64(raw,len(raw),0);block=((h>>32)*(len(bits)//32))>>32;w=struct.unpack_from('<8I',bits,block*32);x=h&0xffffffff
 return all(a&(1<<(((x*s)&0xffffffff)>>27))for a,s in zip(w,salts))
def inspect(p):
 b=p.read_bytes();n=struct.unpack_from('<I',b,len(b)-8)[0];r=Reader(b,len(b)-8-n);f=r.st();out=[]
 for gi,g in enumerate(val(f,4)[1]):
  for ci,c in enumerate(val(g,1)[1]):
   md=val(c,3);off=val(md,14);r=Reader(b,off);h=r.st();n=val(h,1);bits=b[r.at:r.at+n];a=pq.ParquetFile(p).read_row_group(gi).column(ci).to_pylist();vals={x for x in a if x is not None};assert all(check(bits,x)for x in vals)
   absent=[f'absent-projection-{j}'for j in range(1000)];assert all(x not in vals for x in absent);fp=sum(check(bits,x)for x in absent)
   out.append(dict(group=gi,column=ci,offset=off,declared_length=val(md,15)if 15 in md else None,computed_length=r.at-off+n,sha=sha(b[off:r.at+n]),present=len(vals),false_positive=fp))
 return out
root=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(exist_ok=True);rows=[]
for p in sorted(root.glob('*.parquet')):
 before=inspect(p)
 for j,sel in enumerate([[],[0]]):
  q=project(p,sel,out/f'{p.stem}-{j}.parquet');after=inspect(out/f'{p.stem}-{j}.parquet')
  if sel:
   assert len(after)==len(before)
   for a,b in zip(before,after):
    for k in ['declared_length','computed_length','sha','present','false_positive']:assert a[k]==b[k],(k,a,b)
  else:assert not after
  q.update(file=f'{p.stem}-{j}.parquet',original_blooms=before,projected_blooms=after);rows.append(q)
print(json.dumps(rows,indent=2))
