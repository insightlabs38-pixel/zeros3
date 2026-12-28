import bisect,gzip,hashlib,json,pathlib,random,struct,sys,zlib
src=pathlib.Path(sys.argv[1]);large=pathlib.Path(sys.argv[2])
def sha(b):return hashlib.sha256(b).hexdigest()
def decode_blocks(raw):
 c=u=0; blocks=[]
 while c<len(raw):
  x=zlib.decompressobj(31);p=x.decompress(raw[c:])+x.flush()
  assert x.eof
  n=len(raw)-c-len(x.unused_data)
  h=raw[c:c+12];assert h[:3]==b'\x1f\x8b\x08' and h[3]&4
  xl=struct.unpack_from('<H',h,10)[0];extra=raw[c+12:c+12+xl];at=0;bsize=None
  while at<len(extra):
   sub,sl=struct.unpack_from('<2sH',extra,at);assert at+4+sl<=len(extra)
   if sub==b'BC':
    assert sl==2 and bsize is None;bsize=struct.unpack_from('<H',extra,at+4)[0]+1
   at+=4+sl
  assert bsize==n and 0<n<=65536 and len(p)<=65536
  blocks.append((c,u,n,len(p)));c+=n;u+=len(p)
 assert c==len(raw)
 return blocks,u
rows=[]
for path in (src/'bgziptest.txt.gz',large):
 raw=path.read_bytes();oracle=gzip.decompress(raw);bs,total=decode_blocks(raw);assert total==len(oracle)
 idx=struct.pack('<Q',len(bs)-1)+b''.join(struct.pack('<QQ',c,u) for c,u,_,_ in bs[1:])
 if path.parent==src:
  assert idx==src.joinpath('bgziptest.txt.gz.gzi').read_bytes()
  assert oracle==src.joinpath('bgziptest.txt').read_bytes()
  # External GZI specifically includes the terminal empty member.
  assert len(bs)==6 and bs[-1]==(153,15,28,0)
 # independent binary-search selector; last empty entry has no logical bytes
 ends=[u+nn for _,u,_,nn in bs];rng=random.Random(2889)
 qs=[(max(0,min(total,u+d)),4096) for _,u,_,nn in bs for d in (-1,0,1)]
 qs.extend((rng.randrange(total+1),rng.randrange(1,8193)) for _ in range(512))
 selected=[];outn=0
 for off,n in qs:
  end=min(total,off+n);i=bisect.bisect_right(ends,off);out=bytearray();read=0
  for c,u,nn,un in bs[i:]:
   if u>=end:break
   if not un:continue
   p=zlib.decompress(raw[c:c+nn],31);assert len(p)==un
   out.extend(p[max(off-u,0):min(end-u,un)]);read+=nn
  assert out==oracle[off:end]
  selected.append(read);outn+=len(out)
 selected.sort()
 rows.append(dict(source=path.name,raw_bytes=len(raw),raw_sha256=sha(raw),decoded_bytes=total,decoded_sha256=sha(oracle),blocks=len(bs),gzi_bytes=len(idx),gzi_sha256=sha(idx),last=bs[-1],queries=len(qs),requested_decoded=outn,median_compressed=selected[len(selected)//2],max_compressed=selected[-1],total_compressed_requests=sum(selected),external_index=(path.parent==src)))
print(json.dumps(rows,indent=2))
