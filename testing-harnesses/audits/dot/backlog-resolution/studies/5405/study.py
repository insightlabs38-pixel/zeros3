import collections,hashlib,json,pathlib,struct,numpy as np,zstandard as zstd
P=pathlib.Path(__file__).resolve().parents[2];m=json.load(open(P/'studies/5383/out/manifest.json'));data=pathlib.Path('/tmp/zs-frontier5383/pages.bin').read_bytes();assert hashlib.sha256(data).hexdigest()==m['payload_sha']
c=zstd.ZstdCompressor(level=3,write_checksum=True);d=zstd.ZstdDecompressor()
def diff(a,l):
 r=a.copy()
 if l<len(a):r[l:]=a[l:]-a[:-l]
 return r
def undiff(r,l):
 a=r.copy()
 for k in range(min(l,len(a))):a[k::l]=np.cumsum(r[k::l],dtype=r.dtype)
 return a
def encode(a,ls):
 for l in ls:a=diff(a,l)
 return a
def decode(r,ls):
 for l in ls[::-1]:r=undiff(r,l)
 return r
def zz(a):
 s=a.view(np.dtype('<i'+str(a.dtype.itemsize)));return (a<<1)^((s>>(a.dtype.itemsize*8-1)).view(a.dtype))
def unzz(a):return (a>>1)^(-(a&1))
def plane(a):return np.ascontiguousarray(a.view('u1').reshape(-1,a.dtype.itemsize).T).tobytes()
def unplane(b,t,n):return np.frombuffer(np.frombuffer(b,'u1').reshape(t.itemsize,n).T.copy().tobytes(),t)
def pack(a,group):
 widths=[];body=bytearray()
 for i in range(0,len(a),group):
  x=a[i:i+group];w=int(x.max()).bit_length();widths.append(w)
  if w:
   bits=((x[:,None]>>np.arange(w,dtype=x.dtype))&1).astype(np.uint8).ravel();body+=np.packbits(bits,bitorder='little').tobytes()
 return bytes(widths),bytes(body)
def unpack(widths,body,typ,n,group):
 out=np.empty(n,dtype=typ);at=0
 for j,w in enumerate(widths):
  i=j*group;k=min(group,n-i);nb=(k*w+7)//8
  if w:
   bits=np.unpackbits(np.frombuffer(body[at:at+nb],'u1'),bitorder='little')[:k*w].reshape(k,w)
   out[i:i+k]=(bits.astype(typ)<<np.arange(w,dtype=typ)).sum(axis=1,dtype=typ)
  else:out[i:i+k]=0
  at+=nb
 assert at==len(body)
 return out
r=[]
for p in m['rows']:
 raw=data[p['offset']:p['offset']+p['size']];assert hashlib.sha256(raw).hexdigest()==p['sha256'];typ=np.dtype('<u'+str(p['width']));a=np.frombuffer(raw,typ)
 opts={'weather-air':[(),(1,1325),(1,53),(1,53,1325),(1,1,1325),(53,1325),(1325,1325),(1,53,1325,1325)],'weather-time':[(),(1,),(1,1)],'sift':[(),(1,),(128,),(1,128),(1,1,128)],'mnist':[(),(1,),(1,28),(28,784),(1,28,784)]}[p['family']]
 vals=[];rawz=len(c.compress(raw))+1
 for ls in opts:
  z=zz(encode(a,ls));z0=unplane(d.decompress(c.compress(plane(z))),typ,len(a));assert decode(unzz(z0),ls).tobytes()==raw
  vals.append((f'plane-{ls}',len(c.compress(plane(z)))+2+2*len(ls)))
  for group in (32,64,128,256):
   widths,body=pack(z,group);w=c.compress(widths);q=c.compress(body);p0=unpack(d.decompress(w),d.decompress(q),typ,len(a),group);assert decode(unzz(p0),ls).tobytes()==raw
   vals.append((f'width{group}-{ls}',len(w)+len(q)+12+2*len(ls)))
 best=min(vals,key=lambda x:x[1]);r.append(dict(family=p['family'],page=p['page'],sha=p['sha256'],raw=len(raw),openzl=p['openzl'],rawz=rawz,best=best,modes=dict(vals)))
out=dict(source_sha256=m['payload_sha'],results=r)
(P/'studies/5405/out/reference.json').write_text(json.dumps(out,indent=2)+'\n')
for n in sorted({x['family']for x in r}):
 x=[v for v in r if v['family']==n];print(n,len(x),sum(v['raw']for v in x),sum(v['rawz']for v in x),sum(min(v['rawz'],v['best'][1])for v in x),sum(v['openzl']for v in x),collections.Counter(v['best'][0]for v in x))
