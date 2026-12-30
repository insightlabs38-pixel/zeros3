"""Independent decimal GRIB2 simple output controls, exact float identity and wire."""
import pathlib,sys,json,hashlib,struct,math,numpy as np,eccodes as e
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest()
s=pathlib.Path('studies/4375/reference.py').read_text();exec(s[s.index('def u('):s.index('rows=[]\nfor f in')])
s=pathlib.Path('studies/4378/reference.py').read_text();exec(s[s.index('def signmag('):s.index('rows=[];held=[]')])
rows=[]
for q in json.loads(pathlib.Path(sys.argv[2] if len(sys.argv)>2 else 'studies/4381/out/result.json').read_text()):
 if q.get('packingType')!='grid_simple':continue
 b=(root/q['file']).read_bytes();assert sha(b)==q['wireSHA'];m=messages(b)[0][0];f=m['fields'][0];ss={x['offset']:b[x['offset']:x['offset']+x['length']] for x in m['sections']}
 rep=ss[f['representation']];data=ss[f['data']];assert len(rep)==21 and f['packing']==0 and f['bitmapType']==255
 ref=struct.unpack('>f',rep[11:15])[0];E=signmag(rep[15:17]);D=signmag(rep[17:19]);width=rep[19];count=f['values'];wire=data[5:];unused=len(wire)*8-count*width;assert 0<=unused<8
 x=extract(wire,count,width,unused);v=np.full(count,ref,dtype=np.float64) if width==0 else (np.ldexp(x.astype(np.float64),E)+ref)*10.0**(-D);expected=q['valueSHA']
 g=e.codes_new_from_message(b)
 try:
  ext=np.asarray(e.codes_get_array(g,'values'),dtype='>f8');assert sha(ext.tobytes())==expected
  same=sha(v.astype('>f8').tobytes())==expected
  if not same:
   # Explicitly retain external divergences, not permissive equality.
   mask=v.astype('>f8').view('>u8')!=ext.view('>u8');print(q['file'],'external differs',int(mask.sum()),'first',v[mask][:3],ext[mask][:3],file=sys.stderr)
  back=np.zeros(count,dtype=np.float64) if width==0 else np.ldexp(ext.astype(np.float64)/10.0**(-D)-ref,-E);nearest=np.rint(back).astype(np.uint64);roundingExact=np.array_equal(nearest,x)
  vals=np.ldexp(nearest.astype(np.float64),E)+ref
  inverseExact=roundingExact and sha((np.full(count,ref,dtype=np.float64) if width==0 else vals*10.0**(-D)).astype('>f8').tobytes())==expected
  rows.append(dict(file=q['file'],sourceSHA=q['wireSHA'],wireOffset=f['data']+5,wireBytes=len(wire),wireSHA=sha(wire),points=count,present=count,width=width,binary=E,decimal=D,unused=unused,reference=ref,integerSHA=sha(x.astype('>u4').tobytes()),presentSHA=expected,exactExternal=same,inverseExact=inverseExact,nearestCodeExact=roundingExact))
 finally:e.codes_release(g)
print(json.dumps({'rows':rows,'points':sum(r['points'] for r in rows),'bytes':sum(r['wireBytes'] for r in rows),'exactExternal':sum(r['exactExternal'] for r in rows),'inverseExact':sum(r['inverseExact'] for r in rows)},separators=(',',':')))
