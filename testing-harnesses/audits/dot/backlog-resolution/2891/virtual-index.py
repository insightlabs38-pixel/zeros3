import pathlib,struct,zlib,gzip,hashlib,json,sys,bisect
root=pathlib.Path(sys.argv[1]);out=[];geometry=[]
def fields(b,n,fmt,at):
 size=struct.calcsize(fmt)
 assert at+size*n<=len(b)
 return struct.unpack_from('<'+fmt[1:]*n,b,at) if fmt.startswith('<') else struct.unpack_from(fmt*n,b,at),at+size*n
def unpack(b,fmt,at):
 n=struct.calcsize(fmt);assert at+n<=len(b);return struct.unpack_from(fmt,b,at),at+n
def bg(raw):
 c=u=0;blocks={};plain=bytearray()
 while c<len(raw):
  z=zlib.decompressobj(31);p=z.decompress(raw[c:])+z.flush();assert z.eof
  n=len(raw)-c-len(z.unused_data);assert 0<n<=65536 and len(p)<=65536
  blocks[c]=(u,len(p),n);u+=len(p);c+=n;plain.extend(p)
 assert c==len(raw)
 return blocks,bytes(plain)
def records(b):
 assert b[:4]==b'BAM\x01';(n,),at=unpack(b,'<I',4);at+=n
 (nr,),at=unpack(b,'<I',at)
 for _ in range(nr):
  (n,),at=unpack(b,'<I',at);at+=n
  (_,),at=unpack(b,'<I',at)
 starts=set()
 while at<len(b):
  starts.add(at);(n,),at=unpack(b,'<I',at);assert n>=32 and n<=len(b)-at;at+=n
 assert at==len(b)
 starts.add(at);return starts,nr
def index(b):
 assert b[:4]==b'BAI\x01';(nr,),at=unpack(b,'<I',4);entries=[]
 for ref in range(nr):
  (nb,),at=unpack(b,'<I',at);assert nb<=37451
  for _ in range(nb):
   (bin,n),at=unpack(b,'<II',at);assert n<=(len(b)-at)//16
   for j in range(n):
    (a,e),at=unpack(b,'<QQ',at)
    if bin==37450 and j>0:continue # metadata counts, not virtual offsets
    entries.extend([('chunk-start',a),('chunk-end',e)])
  (n,),at=unpack(b,'<I',at);assert n<=(len(b)-at)//8
  for _ in range(n):
   (x,),at=unpack(b,'<Q',at)
   if x:entries.append(('linear',x))
 assert len(b)-at in (0,8)
 return entries,nr
for path in sorted(root.glob('*.bam')):
 raw=path.read_bytes();idx=pathlib.Path(str(path)+'.bai').read_bytes();blocks,plain=bg(raw)
 assert plain==gzip.decompress(raw)
 starts,nr=records(plain);offsets,nri=index(idx);assert nr==nri
 mapped=[];missing=[];invalid=[];nonrecords=[];boundary=physical_end=empty=0
 keys=sorted(blocks)
 for kind,v in offsets:
  c,u=v>>16,v&65535
  if c==len(raw) and u==0:
   physical_end+=1;pos=len(plain)
  elif c not in blocks:missing.append((kind,v));continue
  else:
   a,n,_=blocks[c]
   if u>n:invalid.append((kind,v,n));continue
   pos=a+u
   boundary+=int(u==n and n>0);empty+=int(n==0)
  if pos not in starts:nonrecords.append((kind,v,pos))
  mapped.append((kind,v,pos));geometry.append((path.name,v,pos))
 # Record original producer position mismatches without treating them as valid.
 # No assumption that all valid offsets point to record starts until observed.
 out.append(dict(source=path.name,raw_bytes=len(raw),raw_sha256=hashlib.sha256(raw).hexdigest(),decoded_bytes=len(plain),blocks=len(blocks),records=len(starts)-1,refs=nr,index_sha256=hashlib.sha256(idx).hexdigest(),offset_occurrences=len(mapped),unique_offsets=len(set(v for _,v,_ in mapped)),end_inside_last_byte=boundary,terminal_physical_alias=physical_end,empty_block_positions=empty,non_record_boundaries=nonrecords[:8],non_record_count=len(nonrecords),missing_block_offsets=missing[:16],missing_count=len(missing),invalid_within_block=invalid[:16],invalid_count=len(invalid)))

 if missing:
  geometry.extend((path.name,v,-1) for _,v in missing)
 if invalid:
  geometry.extend((path.name,v,-1) for _,v,_ in invalid)
if len(sys.argv)>2:
 pathlib.Path(sys.argv[2]).write_text(''.join(f'{name}\t{v}\t{pos}\n' for name,v,pos in sorted(set(geometry))))
print(json.dumps(out,indent=2))
