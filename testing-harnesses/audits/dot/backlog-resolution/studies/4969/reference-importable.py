"""DF237 tabix interoperability idea: page-framed BGZF byte streams.
Independent writer, actual htslib index and queries; no native endpoint claim.
"""
import sys,pathlib,hashlib,struct,zlib,binascii,gzip,random,tempfile,time,json
import pysam
root=pathlib.Path(sys.argv[1])
EOF=bytes.fromhex('1f8b08040000000000ff0600424302001b0003000000000000000000')
def sha(b):return hashlib.sha256(b).hexdigest()
def fnv(x):
 h=14695981039346656037
 for b in x:h=((h^b)*1099511628211)&((1<<64)-1)
 return h
def block(b):
 c=zlib.compressobj(6,zlib.DEFLATED,-15);d=c.compress(b)+c.flush()
 n=18+len(d)+8
 assert n<=65536 and len(b)<=65536
 return bytes.fromhex('1f8b08040000000000ff060042430200')+struct.pack('<H',n-1)+d+struct.pack('<II',binascii.crc32(b)&0xffffffff,len(b))
def stream(groups):
 return [block(g[i:i+61440]) for g in groups for i in range(0,len(g),61440)]+[EOF]
def pages(lines):
 out=[];cur=[];size=0;last=None
 def cut():
  nonlocal cur,size
  if cur:out.append(b''.join(cur));cur=[];size=0
 for line in lines:
  c=line.split(b'\t',1)[0]
  if last is not None and c!=last:cut()
  last=c;cur.append(line);size+=len(line)
  if fnv(line)%65536<len(line) or len(cur)>=8192 or size>=1048576:cut()
 cut();return out
def members(raw):
 at=0;out=[]
 while at<len(raw):
  assert raw[at:at+4]==b'\x1f\x8b\x08\x04' and raw[at+12:at+14]==b'BC'
  n=struct.unpack_from('<H',raw,at+16)[0]+1
  assert n>=26 and at+n<=len(raw)
  b=raw[at:at+n];gzip.decompress(b);out.append(b);at+=n
 assert at==len(raw)
 return out
def expected(lines,queries):
 by={}
 for l in lines:
  f=l.split(b'\t',3);by.setdefault(f[0].decode(),[]).append((int(f[1]),int(f[2]),l.rstrip(b'\n').decode()))
 return [[l for b,e,l in by.get(c,[]) if b<end and e>beg] for c,beg,end in queries]
def query_set(lines):
 r=random.Random(4969);out=[]
 for l in r.sample(lines,min(48,len(lines))):
  f=l.split(b'\t',3);a=int(f[1]);w=r.choice([1,1000,100000,1000000]);out.append((f[0].decode(),max(0,a-w//3),a+w))
 return out
if __name__ == "__main__":
 for file in sorted(root.glob('*.bed')):
  original=file.read_bytes().splitlines(keepends=True)
  for mode in ('sparse','dense'):
   last={};lines=original
   for gen in range(3):
    if gen:
     if mode=='sparse':
      # edit only the transcript label, preserving coordinate order
      idx=set(range(17+gen,len(lines),151))
      nxt=[]
      for i,line in enumerate(lines):
       if i in idx:
        f=line.split(b'\t');f[3]+=('mut%d'%gen).encode();line=b'\t'.join(f)
       nxt.append(line)
      lines=nxt
     else:
      start=len(lines)//4;lines=lines[:start]+lines[start+len(lines)//10:]
    raw=b''.join(lines);queries=query_set(lines);want=expected(lines,queries)
    groups=pages(lines)
    with tempfile.TemporaryDirectory() as tmp:
     d=pathlib.Path(tmp);src=d/'in.bed';src.write_bytes(raw)
     for arm in ('htslib','fixed','page'):
      path=d/(arm+'.bed.gz')
      t0=time.perf_counter()
      if arm=='htslib':pysam.tabix_compress(str(src),str(path),force=True);bb=path.read_bytes()
      else:
       bb=b''.join(stream([raw] if arm=='fixed' else groups));path.write_bytes(bb)
      enc=time.perf_counter()-t0
      assert gzip.decompress(bb)==raw
      ms=members(bb);assert gzip.decompress(ms[-1])==b''
      prev=last.get(arm,set())
      fresh=sum(len(x) for x in ms if sha(x) not in prev)
      unique_fresh=sum(len(x) for _,x in {sha(x):x for x in ms if sha(x) not in prev}.items())
      reused=sum(len(x) for x in ms if sha(x) in prev)
      assert fresh+reused==len(bb)
      t0=time.perf_counter();pysam.tabix_index(str(path),preset='bed',force=True);idx=time.perf_counter()-t0
      index=path.with_suffix(path.suffix+'.tbi').read_bytes()
      with pysam.TabixFile(str(path)) as tf:
       got=[list(tf.fetch(c,b,e)) for c,b,e in queries]
      assert got==want,(file.name,mode,gen,arm,[(queries[i],len(a),len(b)) for i,(a,b) in enumerate(zip(got,want)) if a!=b][:4])
      row={'file':file.name,'source_sha256':sha(file.read_bytes()),'mode':mode,'generation':gen,'arm':arm,'records':len(lines),'raw_sha256':sha(raw),'raw_bytes':len(raw),'page_count':len(groups),'blocks':len(ms),'encoded_bytes':len(bb),'fresh_bytes':fresh,'unique_fresh_bytes':unique_fresh,'reused_bytes':reused,'tbi_bytes':len(index),'tbi_sha256':sha(index),'encode_ms':enc*1000,'index_ms':idx*1000,'queries':len(queries),'verified':True,'pysam':pysam.__version__,'htslib':pysam.__samtools_version__}
      print(json.dumps(row,sort_keys=True),flush=True)
      last[arm]={sha(x) for x in ms}
