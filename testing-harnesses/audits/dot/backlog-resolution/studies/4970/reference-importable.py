"""Independent relocatable TBI fragment producer over exact source-derived BGZF pages.
HTSlib reads the produced TBI; no production ZeroS3 endpoint or native claim.
"""
import sys,pathlib,hashlib,struct,gzip,bisect,collections,time,json,random,tempfile,importlib.util
base=pathlib.Path(__file__).resolve().parent.parent
spec=importlib.util.spec_from_file_location('bgzf4969',base/'4969/reference-importable.py')
bg=importlib.util.module_from_spec(spec);spec.loader.exec_module(bg)
pysam=bg.pysam
def reg2bin(b,e):
 e=max(e,b+1)-1
 assert 0<=b<=e<1<<29
 for shift,off in ((14,4681),(17,585),(20,73),(23,9),(26,1)):
  if b>>shift==e>>shift:return off+(b>>shift)
 return 0
def local(page):
 members=bg.stream([page])[:-1]
 offs=[0]
 for m in members:offs.append(offs[-1]+len(m))
 def vo(o):
  i,u=divmod(o,61440)
  if o==len(page):return offs[-1]<<16
  return offs[i]<<16|u
 bins=collections.defaultdict(list);linear={};at=0;name=None
 for line in page.splitlines(keepends=True):
  f=line.split(b'\t',3);c=f[0];b,e=map(int,f[1:3])
  if name is None:name=c
  assert name==c
  v,w=vo(at),vo(at+len(line));at+=len(line)
  bins[reg2bin(b,e)].append((v,w))
  for i in range(b>>14,((max(b+1,e)-1)>>14)+1):
   if i not in linear:linear[i]=v
 assert at==len(page)
 return name,bins,linear,members
def emit(fragments):
 names=[];by={};pos=0;raw=[];segments=0
 for name,bins,linear,members in fragments:
  if name not in by:names.append(name);by[name]=(collections.defaultdict(list),{})
  b,l=by[name]
  delta=pos<<16
  for k,chunks in bins.items():
   for a,z in chunks:
    a+=delta;z+=delta
    bs=b[k]
    if bs and a<=bs[-1][1]:bs[-1]=(bs[-1][0],max(bs[-1][1],z))
    else:bs.append((a,z))
    segments+=1
  for k,v in linear.items():
   v+=delta
   if k not in l or v<l[k]:l[k]=v
  pos+=sum(map(len,members));raw.extend(members)
 text=b''.join(n+b'\0' for n in names)
 # generic BED, sequence/start/end columns 1/2/3, comments '#', zero skip.
 ix=b'TBI\1'+struct.pack('<8i',len(names),0x10000,1,2,3,35,0,len(text))+text
 nbin=nchunks=nlin=0
 for name in names:
  bins,linear=by[name]
  ix+=struct.pack('<i',len(bins));nbin+=len(bins)
  for k,chunks in sorted(bins.items()):
   ix+=struct.pack('<Ii',k,len(chunks));nchunks+=len(chunks)
   ix+=b''.join(struct.pack('<QQ',a,z) for a,z in chunks)
  n=max(linear,default=-1)+1;nlin+=n
  ix+=struct.pack('<i',n)
  # Zero is a conservative fallback when a window has no covered records.
  ix+=b''.join(struct.pack('<Q',linear.get(i,0)) for i in range(n))
 ix+=struct.pack('<Q',0)
 return b''.join(raw)+bg.EOF,b''.join(bg.stream([ix])),(nbin,nchunks,nlin,segments)
if __name__ == "__main__":
 for f in sorted(pathlib.Path(sys.argv[1]).glob('*.bed')):
  original=f.read_bytes().splitlines(keepends=True)
  for mode in ('sparse','dense'):
   cache={};lines=original
   for gen in range(3):
    if gen:
     if mode=='sparse':
      nxt=[];ids=set(range(17+gen,len(lines),151))
      for i,line in enumerate(lines):
       if i in ids:
        z=line.split(b'\t');z[3]+=('mut%d'%gen).encode();line=b'\t'.join(z)
       nxt.append(line)
      lines=nxt
     else:
      at=len(lines)//4;lines=lines[:at]+lines[at+len(lines)//10:]
    groups=bg.pages(lines);current={};ordered=[];built=0;fresh_bytes=0
    t0=time.perf_counter()
    for p in groups:
     key=bg.sha(p)
     if key in cache:x=cache[key]
     else:x=local(p);built+=1;fresh_bytes+=len(p)
     current[key]=x;ordered.append(x)
    receipt=time.perf_counter()-t0
    t0=time.perf_counter();data,idx,counts=emit(ordered);merging=time.perf_counter()-t0
    raw=b''.join(lines);assert gzip.decompress(data)==raw
    query=bg.query_set(lines)
    # Broad across contigs, exact boundaries, and absent intervals.
    for line in random.Random(4970).sample(lines,min(160,len(lines))):
     c,b,e=line.split(b'\t',3)[:3];c=c.decode();b=int(b);e=int(e)
     query.extend([(c,max(0,b-1),b+1),(c,max(0,e-1),e+1)])
    query.extend([(c.decode(),0,1<<29) for c in sorted(set(l.split(b'\t',1)[0] for l in lines))[:24]])
    want=bg.expected(lines,query)
    with tempfile.TemporaryDirectory() as td:
     p=pathlib.Path(td)/'page.bed.gz';p.write_bytes(data)
     i=pathlib.Path(str(p)+'.tbi');i.write_bytes(idx)
     with pysam.TabixFile(str(p)) as tf:
      got=[list(tf.fetch(c,b,e)) for c,b,e in query]
     assert got==want,(f.name,mode,gen,[(query[i],len(a),len(z)) for i,(a,z) in enumerate(zip(got,want)) if a!=z][:4])
     pysam.tabix_index(str(p),preset='bed',force=True)
     ref=i.read_bytes()
     with pysam.TabixFile(str(p)) as tf:
      actual=[list(tf.fetch(c,b,e)) for c,b,e in query]
     assert actual==got
    print(json.dumps(dict(file=f.name,source_sha256=bg.sha(f.read_bytes()),mode=mode,generation=gen,raw_sha256=bg.sha(raw),records=len(lines),pages=len(groups),reused=len(groups)-built,new_pages=built,new_raw_bytes=fresh_bytes,encoded_bytes=len(data),independent_tbi_bytes=len(idx),htslib_tbi_bytes=len(ref),bins=counts[0],chunks=counts[1],linear=counts[2],input_fragment_segments=counts[3],queries=len(query),fragment_ms=receipt*1000,merge_ms=merging*1000,htslib=pysam.__samtools_version__,exact=True),sort_keys=True),flush=True)
    cache=current
