"""Experimental exact FP8 lane encoding. No numerical conversion or model execution."""
import hashlib,json,pathlib,random,struct,sys,zlib,time,csv
def pack(vals,width):
 out=bytearray();buf=n=0
 for v in vals:
  assert 0<=v<1<<width
  buf|=v<<n;n+=width
  while n>=8:out.append(buf&255);buf>>=8;n-=8
 if n:out.append(buf)
 return bytes(out)
def unpack(data,width,n):
 out=[];buf=bits=0;it=iter(data)
 for _ in range(n):
  while bits<width:buf|=next(it)<<bits;bits+=8
  out.append(buf&((1<<width)-1));buf>>=width;bits-=width
 return out
def lanes(data,kind,mode):
 if mode==0:return [data]
 if mode==1:
  ex=5 if 'E5M2' in kind else 4; mant=7-ex
  return [pack(((x>>mant)&((1<<ex)-1) for x in data),ex),pack((((x>>7)<<mant)|(x&((1<<mant)-1)) for x in data),8-ex)]
 if mode==2:return [pack(((x>>i)&1 for x in data),1) for i in range(8)]
 raise ValueError
def join(parts,kind,mode,n):
 if mode==0:return parts[0]
 if mode==1:
  ex=5 if 'E5M2' in kind else 4;mant=7-ex
  a=unpack(parts[0],ex,n);b=unpack(parts[1],8-ex,n)
  return bytes((x<<mant)|((y>>mant)<<7)|(y&((1<<mant)-1)) for x,y in zip(a,b))
 return bytes(sum(vals[i]<<i for i in range(8)) for vals in zip(*(unpack(part,1,n) for part in parts)))
def encode(data,kind,mode,level,block):
 # Exact stored reference: fixed header + per-block length + per-lane length and zlib payload.
 # Directory offsets are encoded and counted, not inferred from an uncharged side table.
 parts=[];offs=[0]
 for start in range(0,len(data),block):
  b=data[start:start+block];cs=[zlib.compress(l,level) for l in lanes(b,kind,mode)]
  part=struct.pack('<I',len(b))+b''.join(struct.pack('<I',len(c))+c for c in cs)
  parts.append(part);offs.append(offs[-1]+len(part))
 return b'F8R1'+struct.pack('<BII',mode,block,len(data))+struct.pack('<I',len(parts))+struct.pack('<'+'I'*len(offs),*offs)+b''.join(parts)
def decode(blob,kind,off=0,n=None):
 assert blob[:4]==b'F8R1';mode,block,size,count=struct.unpack_from('<BIII',blob,4)
 if n is None:n=size-off
 assert 0<=off<=size and 0<=n<=size-off
 base=17+4*(count+1);offs=struct.unpack_from('<'+'I'*(count+1),blob,17)
 out=bytearray();decoded=0
 for k in range(off//block,(off+n+block-1)//block):
  a=base+offs[k];end=base+offs[k+1];sz=struct.unpack_from('<I',blob,a)[0];a+=4
  parts=[]
  for _ in range((1,2,8)[mode]):
   length=struct.unpack_from('<I',blob,a)[0];a+=4
   parts.append(zlib.decompress(blob[a:a+length]));a+=length
  assert a==end
  b=join(parts,kind,mode,sz);assert len(b)==sz
  lo=max(0,off-k*block);hi=min(sz,off+n-k*block);out+=b[lo:hi];decoded+=sz
 return bytes(out),decoded
def main(root):
 manifest=json.loads((root/'manifest.json').read_text());rows=[]
 for d in manifest:
  p=root/d['file'];b=p.read_bytes();assert hashlib.sha256(b).hexdigest()==d['sha256'];rows.append((d['file'],d['dtype'],b,'actual_public_weight_slice'))
 rng=random.Random(557)
 for kind in ['F8_E4M3','F8_E5M2','F8_E4M3FNUZ','F8_E5M2FNUZ']:
  allbits=bytes(range(256))*4
  for mode in range(3):
   assert join(lanes(allbits,kind,mode),kind,mode,len(allbits))==allbits
 rows.append(('uniform-random-control','F8_E4M3',rng.randbytes(65536),'synthetic_control'))
 wr=csv.writer(sys.stdout);wr.writerow(['fixture','dtype','source_kind','block','level','mode','source_bytes','encoded_bytes','whole_exact','selected_ranges_exact','mean_decoded_logical','encode_ns'])
 for name,kind,b,source in rows:
  for block in (4096,16384,65536):
   for level in (1,6):
    for mode in range(3):
     if kind=='F8_E8M0' and mode==1:continue
     at=time.perf_counter_ns();blob=encode(b,kind,mode,level,block);elapsed=time.perf_counter_ns()-at
     out,_=decode(blob,kind);assert out==b
     decoded=0
     for trial in range(16):
      off=(trial*4079+97)%(len(b)-1024);want=b[off:off+1024]
      got,work=decode(blob,kind,off,1024);assert got==want;decoded+=work
     wr.writerow([name,kind,source,block,level,mode,len(b),len(blob),1,16,decoded/16,elapsed])
if __name__=='__main__': main(pathlib.Path(sys.argv[1]))
