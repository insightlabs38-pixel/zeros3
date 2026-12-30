"""Independent GRIB1/2 simple packing values and exact original bit payload."""
import pathlib,sys,json,hashlib,struct,math,collections,numpy as np
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest()
P=json.loads(pathlib.Path('studies/4375/out/result.json').read_text())['rows'];E=json.loads(pathlib.Path('studies/4376/out/result.json').read_text())['rows']
def signmag(b):
 n=int.from_bytes(b,'big');s=1<<(8*len(b)-1);return -(n&(s-1)) if n&s else n
def ibm32(b):
 n=int.from_bytes(b,'big');sign=-1 if n>>31 else 1;exp=(n>>24)&127;frac=n&0xffffff
 return math.ldexp(sign*frac,4*(exp-64)-24)
def extract(b,n,width,unused):
 assert 0<=width<=32 and n>=0 and unused>=0 and len(b)*8==n*width+unused
 p=np.unpackbits(np.frombuffer(b,dtype=np.uint8));assert not np.any(p[n*width:])
 if width==0:x=np.zeros(n,dtype=np.uint64)
 else:x=(p[:n*width].reshape(n,width).astype(np.uint64) @ (np.uint64(1)<<np.arange(width-1,-1,-1,dtype=np.uint64)))
 bits=((x[:,None]>>np.arange(width-1,-1,-1,dtype=np.uint64))&1).astype(np.uint8).ravel() if width else np.empty(0,dtype=np.uint8)
 rebuilt=np.packbits(np.concatenate([bits,np.zeros(unused,dtype=np.uint8)])).tobytes();assert rebuilt==b
 return x
def bitmap(raw,skip,points,unused=None):
 p=np.unpackbits(np.frombuffer(raw[skip:],dtype=np.uint8));assert len(p)>=points and not np.any(p[points:])
 if unused is not None:assert len(p)-points==unused
 return p[:points].astype(np.uint8)
rows=[];held=[]
for r,ex in zip(P,E):
 assert r['file']==ex['file'];b=(root/r['file']).read_bytes();assert sha(b)==r['sha'];qs=[]
 for m,w in zip(r['messages'],ex['messages']):
  assert m['offset']==w['offset']
  if w['packingType']!='grid_simple':held.append(dict(file=r['file'],offset=m['offset'],packing=w['packingType']));continue
  f=m['fields'][0];ss={s['offset']:b[s['offset']:s['offset']+s['length']] for s in m['sections']};points=w['numberOfDataPoints'];present=w['presentCount'];mask=None
  if m['edition']==1:
   pds=ss[f['product']];data=ss[f['data']];flags=data[3];assert flags&0xd0==0,(r['file'],m['offset'],flags) # grid-point simple, no additional flags.
   scale=signmag(data[4:6]);dec=signmag(pds[26:28]);ref=ibm32(data[6:10]);width=data[10];unused=flags&15;wire=data[11:]
   if f['bitmap'] is not None:
    bm=ss[f['bitmap']];assert bm[4:6]==b'\0\0';mask=bitmap(bm,6,points,bm[3])
   if width:assert (len(wire)*8-unused)//width==present
  else:
   rep=ss[f['representation']];data=ss[f['data']];assert len(rep)==21 and f['packing']==0
   ref=struct.unpack('>f',rep[11:15])[0];scale=signmag(rep[15:17]);dec=signmag(rep[17:19]);width=rep[19];wire=data[5:];assert f['values']==present;unused=len(wire)*8-present*width;assert 0<=unused<8
   if f['bitmapType']==0:mask=bitmap(ss[f['bitmapRef']],6,points)
   else:assert f['bitmapType']==255
  assert width==w['bitsPerValue'] and scale==w['binaryScaleFactor'] and dec==w['decimalScaleFactor']==0 and ref==w['referenceValue']
  if mask is not None:assert sha(mask.tobytes())==w['bitmapSHA'] and int(mask.sum())==present
  else:assert present==points
  x=extract(wire,present,width,unused);v=np.ldexp(x.astype(np.float64),scale)+ref;presentSHA=sha(v.astype('>f8').tobytes());assert presentSHA==w['presentSHA'],(r['file'],m['offset'],width,scale,ref)
  back=np.ldexp(v-ref,-scale);assert np.all(back==np.floor(back)) and np.array_equal(back.astype(np.uint64),x),(r["file"],m["offset"],"inverse")
  if mask is None:full=v
  else:
   full=np.full(points,w['missingValue'],dtype=np.float64);full[mask.astype(bool)]=v
  assert sha(full.astype('>f8').tobytes())==w['valuesSHA']
  qs.append(dict(offset=m['offset'],edition=m['edition'],width=width,binary=scale,decimal=dec,reference=ref,points=points,present=present,unused=unused,wireOffset=f['data']+(11 if m['edition']==1 else 5),wireBytes=len(wire),wireSHA=sha(wire),integerSHA=sha(x.astype('>u4').tobytes()),presentSHA=presentSHA,valuesSHA=w['valuesSHA'],bitmapSHA=w.get('bitmapSHA')))
 rows.append(dict(file=r['file'],sha=r['sha'],messages=qs))
 print(r['file'],len(qs),file=sys.stderr,flush=True)
print(json.dumps({'rows':rows,'held':held,'messages':sum(len(r['messages']) for r in rows),'values':sum(q['points'] for r in rows for q in r['messages']),'present':sum(q['present'] for r in rows for q in r['messages']),'wireBytes':sum(q['wireBytes'] for r in rows for q in r['messages'])},separators=(',',':')))
