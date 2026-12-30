"""Exact real source-value preserving GRIB producer variants, external and independent payload proof."""
import pathlib,sys,json,hashlib,numpy as np,eccodes as e
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest()
s=pathlib.Path('studies/4382/reference.py').read_text()
# Keep the previously independently validated parser, add explicit external bitmap handling.
s=s[s.index('def emit('):s.index('rows=[]\nfor q in')]
s=s.replace('and f[\'bitmapType\']==255','and f[\'bitmapType\'] in (0,255)')
s=s.replace('assert len(expected)==count','assert len(expected)==count')
s=s.replace("assert int((missing!=0).sum())==q['numberOfMissing']","mask=None\n  if f['bitmapType']==0:\n   ss=sec[f['bitmapRef']];mask=np.unpackbits(np.frombuffer(ss[6:],dtype=np.uint8));points=f['points'];assert not np.any(mask[points:]);mask=mask[:points].astype(bool);assert int(mask.sum())==count\n   assert int((missing!=0).sum())+points-count==q['numberOfMissing']\n  else:assert int((missing!=0).sum())==q['numberOfMissing']")
s=s.replace("assert sha(vals.astype('>f8').tobytes())==q['valueSHA'],(q['file'],order,int(np.count_nonzero(vals!=exp)),vals[:4],exp[:4])","full=vals if mask is None else np.full(len(mask),q['missingValue'],dtype=np.float64)\n  if mask is not None:full[mask]=vals\n  assert sha(full.astype('>f8').tobytes())==q['valueSHA'],(q['file'],order)")
s=s.replace("valueSHA=q['valueSHA']","valueSHA=sha(vals.astype('>f8').tobytes()),fullValueSHA=q['valueSHA'],bitmapSHA=sha(mask.astype(np.uint8).tobytes()) if mask is not None else None")
# Independent physical framing and unsigned/signed helpers.
r=pathlib.Path('studies/4375/reference.py').read_text();exec(r[r.index('def u('):r.index('rows=[]\nfor f in')])
def signmag(b):
 n=u(b);s=1<<(8*len(b)-1);return -(n&(s-1)) if n&s else n
import struct,math
exec(compile(s,'<complex reference with explicit bitmap projection>','exec'))
def simple(b,q):
 m=messages(b)[0][0];f=m['fields'][0];sec={a['offset']:b[a['offset']:a['offset']+a['length']] for a in m['sections']};rep=sec[f['representation']];wire=sec[f['data']][5:]
 ref=struct.unpack('>f',rep[11:15])[0];E=signmag(rep[15:17]);D=signmag(rep[17:19]);width=rep[19];count=f['values'];bits=np.unpackbits(np.frombuffer(wire,dtype=np.uint8));unused=len(bits)-count*width;assert 0<=unused<8 and not np.any(bits[count*width:])
 if width:x=bits[:count*width].reshape(count,width).astype(np.uint64)@(np.uint64(1)<<np.arange(width-1,-1,-1,dtype=np.uint64))
 else:x=np.zeros(count,dtype=np.uint64)
 v=np.full(count,ref,dtype=np.float64) if width==0 else (np.ldexp(x.astype(np.float64),E)+ref)*10.0**(-D)
 if f['bitmapType']==0:
  mask=np.unpackbits(np.frombuffer(sec[f['bitmapRef']][6:],dtype=np.uint8));assert not np.any(mask[f['points']:]);mask=mask[:f['points']].astype(bool);assert int(mask.sum())==count;full=np.full(f['points'],q['missingValue'],dtype=np.float64);full[mask]=v
 else:assert f['bitmapType']==255;mask=None;full=v
 assert sha(full.astype('>f8').tobytes())==q['valueSHA']
 assert np.packbits(emit(x,width)).tobytes()==wire
 return dict(file=q['file'],sourceSHA=q['wireSHA'],wireOffset=f['data']+5,wireBytes=len(wire),wireSHA=sha(wire),points=count,codeSHA=sha(x.astype('>u4').tobytes()),valueSHA=sha(v.astype('>f8').tobytes()),fullValueSHA=q['valueSHA'],bitmapSHA=sha(mask.astype(np.uint8).tobytes()) if mask is not None else None,width=width,unused=unused,ref=ref,binary=E,decimal=D,order=0)
rows=[]
for q in json.loads(pathlib.Path('studies/4402/out/result.json').read_text()):
 if q['status']!='exact':continue
 b=(root/q['file']).read_bytes();assert sha(b)==q['wireSHA'];g=e.codes_new_from_message(b)
 try:
  v=e.codes_get_array(g,'values');assert sha(np.asarray(v,dtype='>f8').tobytes())==q['valueSHA']==q['sourceValueSHA'];q['missingValue']=e.codes_get(g,'missingValue');q['numberOfMissing']=e.codes_get(g,'numberOfMissing')
 finally:e.codes_release(g)
 result=simple(b,q) if q['packingType']=='grid_simple' else parse(b,q)
 result.update(source=q['source'],packingType=q['packingType']);rows.append(result);print(q['file'],result['wireBytes'],file=sys.stderr,flush=True)
print(json.dumps({'rows':rows,'fields':len(rows),'points':sum(q['points'] for q in rows),'wireBytes':sum(q['wireBytes'] for q in rows)},separators=(',',':')))
