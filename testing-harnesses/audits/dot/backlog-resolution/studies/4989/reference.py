"""Typed sparse coordinate storage ablation; exact raw geometry, external Zstd3."""
import pathlib,sys,json,hashlib,struct,collections
import numpy as np,scipy.io as sio,zstandard as zstd
import io
def uv(x):
 out=bytearray()
 while x>=128:out.append((x&127)|128);x>>=7
 out.append(x);return bytes(out)
def zz(x):return (x<<1) if x>=0 else ((-x<<1)-1)
def shuffle(b,w):return b''.join(b[i::w] for i in range(w))
def compress(data):return len(zstd.ZstdCompressor(level=3).compress(data))
def frame(coords,n,data,width):
 head=uv(n)+uv(len(coords))+coords
 raw0=b'\0'+head+data
 if width>0:
  raw1=b'\1'+head+shuffle(data,width)
  return len(raw0),min(compress(raw0),compress(raw1))
 return len(raw0),compress(raw0)
for root,manifest,setname in [(pathlib.Path(sys.argv[1]),'studies/4942/out/source.json','small'),(pathlib.Path(sys.argv[2]),'studies/4946/out/source.json','wide')]:
 for a in json.load(open(manifest)):
  if a['mode']!='symmetric':continue
  if setname=='wide' and not (a['name'].startswith('kos-f32') or a['name'].startswith('nips-f64')):continue
  raw=(root/a['file']).read_bytes();assert hashlib.sha256(raw).hexdigest()==a['wireSHA'];m=sio.mmread(io.BytesIO(raw)).tocoo()
  order=np.lexsort((m.col,m.row));r,c=m.row[order],m.col[order];width=a['width'];v=m.data[order].astype('<f'+str(width));bits=v.view('<u'+str(width))
  h=hashlib.sha256(b'ZeroS3 sparse float bits v1\0'+struct.pack('<QQQ',a['rows'],a['dim'],width))
  for rr,cc,b in zip(r,c,bits):h.update(struct.pack('<QQQ',int(rr),int(cc),int(b)))
  assert h.hexdigest()==a['sourceSHA']
  # Complex fixture uses genuine nonzero values as both lanes with a known rotation.
  imag=np.roll(bits,1);integers=(bits.astype('<u8')^(r.astype('<u8')*np.uint64(100000000000003)+c.astype('<u8')*np.uint64(10000000019))).view('<i8')
  for span in (8,64,512):
   groups=collections.defaultdict(list)
   for rr,cc,b,i,k in zip(r,c,bits,imag,integers):groups[int(rr)//span].append((int(rr),int(cc),int(b),int(i),int(k)))
   refs=collections.defaultdict(dict);totals=collections.Counter();wiretot=collections.Counter()
   for group,rs in groups.items():
    by=collections.defaultdict(list)
    for rr,cc,b,i,k in rs:by[rr].append((cc,b,i,k))
    coords=bytearray();d1=bytearray();d2=bytearray();dc=bytearray();di=bytearray();dv=bytearray();delta=bytearray();one=struct.pack('<f',1.0)
    prev=None
    for rr,vals in sorted(by.items()):
     coords+=uv(rr%span+1 if prev is None else rr-prev)+uv(len(vals));prev=rr;last=None;lastv=0
     for cc,b,i,k in vals:
      coords+=uv(cc+1 if last is None else cc-last);last=cc
      x=b.to_bytes(width,'little');y=i.to_bytes(width,'little');d1+=x;d2+=y;dc+=x+y;di+=struct.pack('<q',k);dv+=uv(zz(k));delta+=uv(zz(k-lastv));lastv=k
    modes={
      'pattern-f32-one':frame(coords,len(by),one*len(rs),4),
      'pattern-structural':frame(coords,len(by),b'',0),
      'integer64-raw':frame(coords,len(by),di,8),
      'integer64-zigzag':frame(coords,len(by),dv,0),
      'integer64-row-delta':frame(coords,len(by),delta,0),
      'complex-two-coordinates':tuple(sum(x) for x in zip(frame(coords,len(by),d1,width),frame(coords,len(by),d2,width))),
      'complex-shared-coordinates':frame(coords,len(by),dc,2*width),
      'complex-shared-planar':frame(coords,len(by),d1+d2,width),
    }
    for k,(rr,ww) in modes.items():totals[k]+=rr;wiretot[k]+=ww;refs[k][group]=ww
   chosen={int(i*7919)%a['rows']//span for i in range(32)}
   for k in sorted(totals):
    print(json.dumps(dict(sourceSet=setname,name=a['name'],span=span,mode=k,entries=len(r),groups=len(groups),raw_bytes=totals[k],external_wire_bytes=wiretot[k],sample32_external_bytes=sum(refs[k].get(g,0) for g in chosen),sourceSHA=a['sourceSHA'],exact_source=True),sort_keys=True),flush=True)
