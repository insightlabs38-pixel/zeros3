import sys,pathlib,json,gzip,hashlib,collections,importlib.util
import numpy as np,zstandard as zstd
base=pathlib.Path(__file__).resolve().parent.parent
spec=importlib.util.spec_from_file_location('fasta4088',base/'4088/producer.py');f=importlib.util.module_from_spec(spec);spec.loader.exec_module(f)
ends={b'':0,b'\n':1,b'\r':2,b'\r\n':3};rev={v:k for k,v in ends.items()}
def sha(b):return hashlib.sha256(b).digest()
def uv(n):return f.uv(n)
def groups(blobs,codec,cap):
 gs=[];loc=[];buf=bytearray()
 for b in blobs:
  if buf and len(buf)+len(b)>cap:gs.append(bytes(buf));buf.clear()
  loc.append((len(gs),len(buf),len(b)));buf.extend(b)
 if buf:gs.append(bytes(buf))
 idx=b''.join(uv(g)+uv(off)+uv(n)for g,off,n in loc)
 z=[codec.compress(b)for b in gs];decoded=[zstd.ZstdDecompressor().decompress(b)for b in z];assert decoded==gs
 for i,(g,off,n)in enumerate(loc):assert decoded[g][off:off+n]==blobs[i]
 return {'groups':len(gs),'compressedPayloadBytes':sum(map(len,z)),'orderedLocatorBytes':len(idx),'compressedLocatorBytes':len(codec.compress(idx))},decoded,loc
def model(raw,name):
 c=zstd.ZstdCompressor(level=3);recs=f.parse(raw)
 cores={};sides={};records={};occ=[];modes=collections.Counter()
 for h,body,lines in recs:
  upper=body.upper();enc=f.stored(upper);cw=sha(enc);cs=sha(upper);original=sha(body)
  cores.setdefault((cw,cs),enc);mode=0;sw=None
  if body!=upper:
   if body==upper.lower():mode=1
   else:
    mode=2;a=np.frombuffer(body,dtype=np.uint8);u=np.frombuffer(upper,dtype=np.uint8);bits=np.packbits(a!=u,bitorder='big').tobytes();sw=sha(bits);sides.setdefault(sw,bits)
  k=(cw,cs,mode,sw,original);records[k]=None;occ.append((h,k,lines));modes[mode]+=1
 coreKeys=sorted(cores);recordKeys=sorted(records,key=lambda k:(k[0],k[1],k[2],k[3]or b'',k[4]));sideKeys=sorted(sides)
 ci={k:i for i,k in enumerate(coreKeys)};ri={k:i for i,k in enumerate(recordKeys)};si={k:i for i,k in enumerate(sideKeys)}
 def manifest(keep):
  b=bytearray(b'FAL3'+bytes([int(keep)])+uv(len(coreKeys)))
  for cw,cs in coreKeys:b.extend(cw+cs)
  b.extend(uv(len(sideKeys)));b.extend(b''.join(sideKeys))
  b.extend(uv(len(recordKeys)))
  for cw,cs,mode,sw,oh in recordKeys:
   b.extend(uv(ci[(cw,cs)])+bytes([mode]))
   if mode==2:b.extend(uv(si[sw]))
   if mode and keep:b.extend(oh)
  b.extend(uv(len(occ)))
  for h,k,runs in occ:
   b.extend(uv(ri[k])+uv(len(h))+h+uv(len(runs)))
   for width,e,count in runs:b.extend(uv(width)+uv(count)+bytes([ends[bytes.fromhex(e)]]))
  return bytes(b)
 coreGroup,coreGroupData,coreLoc=groups([cores[k]for k in coreKeys],c,4<<20)
 sideGroup,sideGroupData,sideLoc=groups([sides[k]for k in sideKeys],c,4<<20)
 def verify(m):
  assert m[:4]==b'FAL3';keep=m[4];p=5;n,p=f.readuv(m,p);decodedCore=[]
  for i in range(n):
   cw,canon=m[p:p+32],m[p+32:p+64];p+=64;g,off,l=coreLoc[i];b=coreGroupData[g][off:off+l];assert sha(b)==cw;v=f.restore(b);assert sha(v)==canon;decodedCore.append(v)
  n,p=f.readuv(m,p);decodedSide=[]
  for i in range(n):h=m[p:p+32];p+=32;g,off,l=sideLoc[i];b=sideGroupData[g][off:off+l];assert sha(b)==h;decodedSide.append(b)
  n,p=f.readuv(m,p);decodedRecords=[]
  for _ in range(n):
   k,p=f.readuv(m,p);mode=m[p];p+=1;v=decodedCore[k]
   if mode==1:v=v.lower()
   elif mode==2:
    k,p=f.readuv(m,p);mask=np.unpackbits(np.frombuffer(decodedSide[k],dtype=np.uint8),bitorder='big')[:len(v)];a=np.frombuffer(v,dtype=np.uint8);v=np.where(mask,a|32,a).astype(np.uint8).tobytes()
   else:assert mode==0
   if mode and keep:assert sha(v)==m[p:p+32];p+=32
   decodedRecords.append(v)
  n,p=f.readuv(m,p);out=bytearray()
  for _ in range(n):
   k,p=f.readuv(m,p);l,p=f.readuv(m,p);h=m[p:p+l];p+=l;out.extend(h);v=decodedRecords[k];r,p=f.readuv(m,p);off=0
   for _ in range(r):
    width,p=f.readuv(m,p);count,p=f.readuv(m,p);e=rev[m[p]];p+=1
    for _ in range(count):out.extend(v[off:off+width]);off+=width;out.extend(e)
   assert off==len(v)
  assert p==len(m) and bytes(out)==raw
 a,b=manifest(True),manifest(False);verify(a);verify(b)
 def total(m):return len(c.compress(m))+coreGroup['compressedPayloadBytes']+coreGroup['compressedLocatorBytes']+sideGroup['compressedPayloadBytes']+sideGroup['compressedLocatorBytes']
 return {'name':name,'rawBytes':len(raw),'rawSHA':sha(raw).hex(),'records':len(recs),'uniqueCore':len(coreKeys),'uniqueRecord':len(recordKeys),'uniqueSide':len(sideKeys),'caseModes':dict(modes),'keepOriginalSHABytes':len(a),'keepOriginalSHAZstd3Bytes':len(c.compress(a)),'derivedOriginalBytes':len(b),'derivedOriginalZstd3Bytes':len(c.compress(b)),'coreGroup':coreGroup,'sideGroup':sideGroup,'totalKeepZstd3Bytes':total(a),'totalDerivedZstd3Bytes':total(b)}
def main(root,masked):
 results=[]
 for p in sorted(root.glob('*.fa.gz')):
  b=gzip.decompress(p.read_bytes());r=model(b,p.name);r['originalGzipBytes']=p.stat().st_size;results.append(r)
 # Independent genuine mixed/partial case holdouts from previous actual source scope.
 p=masked/'dm6.fa.gz';raws=[];buf=bytearray();n=0
 with gzip.open(p,'rb')as stream:
  for line in stream:
   if line.startswith(b'>'):
    if buf:raws.append(bytes(buf))
    if len(raws)==3:break
    buf=bytearray(line);n=0
   elif n<4<<20:buf.extend(line);n+=len(line.rstrip(b'\r\n'))
 assert len(raws)==3
 pinned=json.loads((base/'4094/out/result.json').read_text())['results']
 for i,b in enumerate(raws):assert sha(b).hex()==pinned[i]['actualSourceSHA'];results.append(model(b,'mixed-case-holdout-'+str(i)))
 results.append(model(b'>raw-control\nAcgTNn-\x00\xff\n>no-case\nACGT\n>uniform\nacgt\n','controlled-byte-cases'))
 return results
if __name__=='__main__':print(json.dumps(main(pathlib.Path(sys.argv[1]),pathlib.Path(sys.argv[2])),sort_keys=True,separators=(',',':')))
