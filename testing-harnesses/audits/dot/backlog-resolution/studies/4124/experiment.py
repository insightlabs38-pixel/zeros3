import pathlib,sys,json,hashlib,tarfile,gzip,io,bisect,random,collections,base64
import zstandard as zstd
def sha(b):return hashlib.sha256(b).hexdigest()
class ExactTar:
 def __init__(self,raw,existing):
  self.size=len(raw);self.spans=[];self.ends=[];self.members={};self.literal=bytearray();self.referenced=0;self.known=0
  ranges=[]
  with tarfile.open(fileobj=io.BytesIO(raw),mode='r:')as t:
   for m in t:
    if not m.isfile() or m.sparse is not None or m.size<=0:continue
    v=t.extractfile(m).read();a=m.offset_data;b=a+m.size
    if b>len(raw)or len(v)!=m.size or raw[a:b]!=v:continue
    k=sha(v);ranges.append((a,b,k,v,m.name))
  ranges.sort();at=0
  def lit(a,b):
   if a==b:return
   p=len(self.literal);self.literal.extend(raw[a:b]);self.spans.append((a,b,'literal',p));self.ends.append(b)
  for a,b,k,v,name in ranges:
   if a<at:raise ValueError('overlapping admitted payloads')
   lit(at,a);self.members[k]=v;self.spans.append((a,b,'member',k));self.ends.append(b)
   self.referenced+=b-a
   if k in existing:self.known+=b-a
   at=b
  lit(at,len(raw))
  assert self.referenced+len(self.literal)==len(raw)
 def read(self,off,n):
  if off<0 or n<0 or off+n>self.size:raise ValueError('range')
  out=bytearray();calls=collections.Counter();end=off+n;i=bisect.bisect_right(self.ends,off)
  while off<end:
   a,b,kind,p=self.spans[i];assert a<=off<b
   z=min(b,end);u,v=off-a,z-a
   if kind=='member':out.extend(self.members[p][u:v])
   else:out.extend(self.literal[p+u:p+v])
   calls[kind]+=1;off=z;i+=1
  return bytes(out),dict(calls)
 def receipt(self,raw,existing):
  whole,_=self.read(0,len(raw));assert whole==raw
  rng=random.Random(4124);counts={}
  for size in (1,4096,65536,1048576):
   n=min(size,len(raw));a=collections.Counter()
   for off in [0,len(raw)-n]+[rng.randrange(len(raw)-n+1)for _ in range(30)]:
    q,c=self.read(off,n);assert q==raw[off:off+n];a.update(c)
   counts[str(size)]=dict(a)
  for off in (-1,len(raw)+1):
   try:self.read(off,1)
   except ValueError:pass
   else:raise AssertionError('range accepted')
  mapping=json.dumps(self.spans,separators=(',',':')).encode()
  c=zstd.ZstdCompressor(level=3)
  return {'rawBytes':len(raw),'rawSHA':sha(raw),'memberSpans':sum(x[2]=='member'for x in self.spans),'distinctMembers':len(self.members),'memberLogicalBytes':self.referenced,'alreadyKnownMemberBytes':self.known,'literalBytes':len(self.literal),'literalZstd3Bytes':len(c.compress(bytes(self.literal))),'layoutBytes':len(mapping),'layoutZstd3Bytes':len(c.compress(mapping)),'queries':129,'calls':counts}
def main(root,owner):
 root=pathlib.Path(root);existing=set();raws={}
 for p in sorted(root.glob('chromFa*.tar.gz')):
  b=gzip.decompress(p.read_bytes());raws[p.name]=b
  with tarfile.open(fileobj=io.BytesIO(b),mode='r:')as t:
   for m in t:
    if m.isfile():existing.add(sha(t.extractfile(m).read()))
 # Pinned independent source file inventory verifies the already known members.
 manifest=json.loads((pathlib.Path(__file__).resolve().parent.parent/'4088/out/result.json').read_text())
 known={q['sha'] for q in manifest['rawFiles']};assert existing<=known
 results=[];allmembers={}
 for name,raw in raws.items():
  x=ExactTar(raw,known);r=x.receipt(raw,known);r['name']=name;results.append(r);allmembers.update(x.members)
 # Controlled PAX long names, links and arbitrary nonsemantic trailing bytes.
 source=pathlib.Path(owner).read_bytes()[:131071];w=io.BytesIO()
 with tarfile.open(fileobj=w,mode='w',format=tarfile.PAX_FORMAT)as t:
  h=tarfile.TarInfo('long/'+'x'*160+'.go');h.size=len(source);h.pax_headers={'comment':'explicit metadata'};t.addfile(h,io.BytesIO(source))
  d=tarfile.TarInfo('hard');d.type=tarfile.LNKTYPE;d.linkname=h.name;t.addfile(d)
  d=tarfile.TarInfo('link');d.type=tarfile.SYMTYPE;d.linkname=h.name;t.addfile(d)
  d=tarfile.TarInfo('empty');d.size=0;t.addfile(d,io.BytesIO(b''))
 control=w.getvalue()+b'controlled trailing bytes\x00\xff'
 x=ExactTar(control,{sha(source)});r=x.receipt(control,{sha(source)});r['name']='controlled-pax-long-link-trailer';results.append(r)
 return {'actualTars':len(raws),'actualUniqueMembers':len(allmembers),'actualUniqueMemberBytes':sum(len(v)for v in allmembers.values()),'exactActualTarEqual':len({sha(v)for v in raws.values()})==1,'results':results}
if __name__=='__main__':print(json.dumps(main(sys.argv[1],sys.argv[2]),sort_keys=True,separators=(',',':')))
