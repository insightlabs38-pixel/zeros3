"""Metadata-only exFAT image producer using a verified empty official mkfs image.
File data is not materialized; output describes exact placements of known immutable source objects.
"""
from pathlib import Path
import hashlib,json,struct,sys
from fatmeta import Node,add,walk,units,sha_file
B=4096
def u16(a,o):return struct.unpack_from('<H',a,o)[0]
def u32(a,o):return struct.unpack_from('<I',a,o)[0]
def u64(a,o):return struct.unpack_from('<Q',a,o)[0]
def p16(a,o,v):struct.pack_into('<H',a,o,v)
def p32(a,o,v):struct.pack_into('<I',a,o,v)
def p64(a,o,v):struct.pack_into('<Q',a,o,v)
def rot(data,bits,skip=()):
 mask=(1<<bits)-1;x=0
 for i,v in enumerate(data):
  if i not in skip:x=(((x>>1)|((x&1)<<(bits-1)))+v)&mask
 return x
def upcase_table(b):
 words=struct.unpack('<'+'H'*(len(b)//2),b);out=[];j=0
 while j<len(words):
  v=words[j];j+=1
  if v==0xffff and len(out)<0xffff:
   n=words[j];j+=1;out.extend(range(len(out),len(out)+n))
  else:out.append(v)
 assert len(out)==65536,len(out)
 return out
def fileent(n,up):
 name=units(n.name);assert 0<len(name)<=255
 names=(len(name)+14)//15
 p=bytearray(32);p[0]=0x85;p[1]=1+names;p16(p,4,0x10 if n.isdir else 0x20)
 dt=((2026-1980)<<9|1<<5|1)<<16
 for off in (8,12,16):p32(p,off,dt)
 p[22:25]=bytes([0x80]*3)
 s=bytearray(32);s[0]=0xc0;s[1]=3 if n.cluster else 1;s[3]=len(name)
 upper=struct.pack('<'+'H'*len(name),*(up[v] for v in name));p16(s,4,rot(upper,16))
 size=n.count*B if n.isdir else n.size
 p64(s,8,size);p32(s,20,n.cluster);p64(s,24,size)
 out=p+s
 for i in range(names):
  a=bytearray(32);a[0]=0xc1;chunk=name[i*15:(i+1)*15]
  for j,v in enumerate(chunk):p16(a,2+2*j,v)
  out+=a
 p16(out,2,rot(out,16,(2,3)));return out
def make(tree,manifest,blank,out):
 out.mkdir(parents=True,exist_ok=True)
 root=Node('','');files=[]
 for line in manifest.read_text().splitlines():
  sz,sha,path=line.split('\t',2);sz=int(sz);src=tree/path
  assert src.is_file() and src.stat().st_size==sz and sha_file(src)==sha
  add(root,path,path,sz,sha);files.append((path,sz,sha))
 chosen=next((p,n,h) for p,n,h in files if 4096<n<1<<20)
 for alt in ('exFAT Reference/Long Filename With Spaces.bin','exFAT Reference/Research αβγ.json'):add(root,alt,*chosen)
 add(root,'exFAT Reference/Empty file.txt','',0,hashlib.sha256(b'').hexdigest())
 nodes=list(walk(root));allfiles=[n for n in nodes if not n.isdir]
 with blank.open('rb') as src:
  def rd(a,n):src.seek(a);x=src.read(n);assert len(x)==n;return x
  boot=bytearray(rd(0,24*512));s=boot[:512]
  bs=1<<s[108];spc=1<<s[109];assert bs==512 and bs*spc==B and s[110]==1
  total=u64(s,72)*bs;fo,fl,ho,clusters,rc=struct.unpack_from('<5I',s,80)
  data=ho*bs;assert data%B==0 and blank.stat().st_size==total
  fat=bytearray(rd(fo*bs,fl*bs))
  def off(c):assert 2<=c<clusters+2;return data+(c-2)*B
  def chain(c):
   out=set();seq=[]
   while True:
    assert c not in out and 2<=c<clusters+2;out.add(c);seq.append(c)
    n=u32(fat,c*4)
    if n>=0xfffffff8:return seq
    c=n
  rc0=chain(rc);assert rc0==[rc]
  special=[];bitmap=None;upcase=None
  for at in range(0,B,32):
   e=rd(off(rc)+at,32)
   if not e[0]:break
   if e[0]&0x80:special.append(e)
   if e[0]==0x81:bitmap=e
   if e[0]==0x82:upcase=e
  assert bitmap is not None and upcase is not None
  bi,bl=u32(bitmap,20),u64(bitmap,24);ui,ul=u32(upcase,20),u64(upcase,24)
  bc,uc=chain(bi),chain(ui)
  bm=bytearray(b''.join(rd(off(c),B) for c in bc));upbuf=b''.join(rd(off(c),B) for c in uc)
  assert rot(upbuf[:ul],32)==u32(upcase,4)
  up=upcase_table(upbuf[:ul]);assert bl==(clusters+7)//8
  used={i+2 for i in range(clusters) if bm[i//8]>>(i%8)&1}
  assert used==set(bc+uc+rc0)==set(range(2,rc+1))
  for n in nodes:
   if n.isdir:
    each=[tuple(up[v] for v in units(c.name)) for c in n.children.values()]
    assert len(set(each))==len(each),'filesystem case folding collision'
    records=(len(special) if n.parent is None else 0)+1+sum(2+(len(units(c.name))+14)//15 for c in n.children.values())
    n.count=(records*32+B-1)//B
   else:n.count=(n.size+B-1)//B
  root.cluster=rc;nextcluster=rc+root.count
  def mark(c):
   assert 2<=c<clusters+2
   bm[(c-2)//8]|=1<<((c-2)%8);used.add(c)
  for i in range(root.count):mark(rc+i);p32(fat,(rc+i)*4,rc+i+1 if i+1<root.count else 0xffffffff)
  for n in nodes[1:]:
   if n.count:
    n.cluster=nextcluster;nextcluster+=n.count;assert nextcluster<=clusters+2
    for c in range(n.cluster,nextcluster):assert u32(fat,c*4)==0;mark(c)
  assert len(used)==nextcluster-2
  # PercentInUse is intentionally outside the existing boot checksum.
  pct=len(used)*100//clusters;boot[112]=pct;boot[12*bs+112]=pct
  for p in (0,12*bs):
   raw=boot[p:p+11*bs];check=rot(raw,32,(106,107,112));assert boot[p+11*bs:p+12*bs]==struct.pack('<I',check)*(bs//4)
  payload={}
  def meta(at,b):
   assert at%B==0
   b+=bytes((-len(b))%B)
   for j in range(0,len(b),B):
    assert at+j not in payload
    if any(b[j:j+B]):payload[at+j]=bytes(b[j:j+B])
  meta(0,boot);meta(fo*bs,fat)
  for i,c in enumerate(bc):meta(off(c),bm[i*B:(i+1)*B])
  for i,c in enumerate(uc):meta(off(c),upbuf[i*B:(i+1)*B])
  for n in nodes:
   if not n.isdir:continue
   d=bytearray()
   if n.parent is None:d+=b''.join(special)
   for _,c in sorted(n.children.items()):d+=fileent(c,up)
   assert len(d)+32<=n.count*B
   d+=bytes(n.count*B-len(d));meta(off(n.cluster),d)
 fields={'size':total,'cluster_bytes':B,'data_start':data,'clusters':clusters,'allocated_clusters':len(used),'metadata':[],'files':[],'directories':[n.path for n in nodes if n.isdir and n.parent is not None]}
 with (out/'metadata.bin').open('wb') as f:
  for a,b in sorted(payload.items()):
   fields['metadata'].append({'off':a,'source_off':f.tell(),'n':len(b),'sha256':hashlib.sha256(b).hexdigest()});f.write(b)
 for n in allfiles:fields['files'].append({'path':n.path,'source':n.src,'size':n.size,'sha256':n.sha,'off':off(n.cluster) if n.count else 0})
 (out/'plan.json').write_text(json.dumps(fields,ensure_ascii=False,sort_keys=True,separators=(',',':'))+'\n')
 print(out.name,len(allfiles),len(fields['directories']),sum(n.size for n in allfiles),len(payload)*B,len(used),clusters)
if __name__=='__main__':make(*(Path(x) for x in sys.argv[1:5]))
