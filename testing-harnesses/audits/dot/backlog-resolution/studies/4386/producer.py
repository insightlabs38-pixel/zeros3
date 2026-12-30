"""Small standard-grammar secondary-missing controls, external ecCodes verified.
Donor metadata only; deliberately synthetic scientific values, not a source-preserving transform.
"""
import pathlib,sys,json,hashlib,struct,numpy as np,eccodes as e
root=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(exist_ok=True);sha=lambda b:hashlib.sha256(b).hexdigest()
s=pathlib.Path('studies/4375/reference.py').read_text();exec(s[s.index('def u('):s.index('rows=[]\nfor f in')])
donor=(root/'cfrzr_and_cprat.grib').read_bytes();m=messages(donor)[0][0];f=m['fields'][0];count=f['points'];assert count==4050 and f['bitmapType']==255
sec={s['num']:donor[s['offset']:s['offset']+s['length']] for s in m['sections']}
def emit(xs,w):
 bits=''.join(f'{x:0{w}b}' for x in xs) if w else '';assert all(0<=x<1<<w for x in xs)
 return bits
def align(s):return s+'0'*((-len(s))%8)
def asbytes(s):s=align(s);return int(s,2).to_bytes(len(s)//8,'big') if s else b''
def section(no,data):return struct.pack('>IB',5+len(data),no)+data
rows=[]
for mode in (1,2):
 for order in (0,1,2):
  # Distinct constant missing groups and missing residuals, then a large
  # constant group, all encoded with exact known descriptor recipes.
  refs=[15,14 if mode==2 else 3,2,5];widths=[0,0,3,0];lengths=[2,3,4,count-9]
  residual=[0,7,6 if mode==2 else 3,4]
  values=[];missing=[]
  for gr,w,n in zip(refs,widths,lengths):
   if w==0:
    k=1 if gr==15 else 2 if mode==2 and gr==14 else 0
    values.extend([0 if k else gr]*n);missing.extend([k]*n)
   else:
    for x in residual:k=1 if x==7 else 2 if mode==2 and x==6 else 0;values.append(0 if k else gr+x);missing.append(k)
  stored=np.asarray(values,dtype=np.int64);mask=np.asarray(missing,dtype=np.uint8)
  # In spatial controls, the group payload holds differences, not arbitrary
  # source values. Use two positive initial codes and minimum zero, then
  # integrate all nonmissing residuals exactly. Dummy residuals are retained.
  first=[1,2][:order];extra=2 if order else 0;minimum=0
  if order:
   idx=np.flatnonzero(mask==0);codes=stored.copy()
   for i in range(order):codes[idx[i]]=first[i]
   for j in range(order,len(idx)):
    a=idx[j];p=idx[j-1];codes[a]=stored[a]+codes[p] if order==1 else stored[a]+2*codes[p]-codes[idx[j-2]]
   # For order2, growth is still within uint32 for this bounded field.
   assert np.all(codes>=0) and np.all(codes<=0xffffffff)
  else:codes=stored
  prefix=b''.join(x.to_bytes(extra,'big') for x in first+[minimum]) if order else b''
  refBits=4;widthBits=2;lengthBits=12;lr=1;inc=1
  bits=align(emit(refs,refBits))+align(emit(widths,widthBits))+align(emit([x-lr for x in lengths],lengthBits))+emit(residual,3)
  wire=prefix+asbytes(bits);template=3 if order else 2
  p5=struct.pack('>IHfhhBBBBIIIBBIBIB',count,template,0.0,0,0,refBits,0,1,mode,struct.unpack('>I',struct.pack('>f',9999.0))[0],struct.unpack('>I',struct.pack('>f',8888.0))[0],len(refs),0,widthBits,lr,inc,lengths[-1],lengthBits)
  if order:p5+=bytes((order,extra))
  body=sec[1]+sec.get(2,b'')+sec[3]+sec[4]+section(5,p5)+sec[6]+section(7,wire)+b'7777'
  b=donor[:8]+struct.pack('>Q',16+len(body))+body
  g=e.codes_new_from_message(b)
  try:
   v=np.asarray(e.codes_get_array(g,'values'),dtype='>f8');mv=e.codes_get(g,'missingValue');expected=codes.astype(np.float64);expected[mask!=0]=mv
   assert len(v)==count and np.array_equal(v,expected),(mode,order, v[:15],expected[:15])
   assert e.codes_get(g,'numberOfMissing')==int((mask!=0).sum())
   name=f'grib-missing-mode{mode}-order{order}.grib';(out/name).write_bytes(b)
   rows.append(dict(file=name,wireSHA=sha(b),valueSHA=sha(v.tobytes()),codeSHA=sha(codes.astype('>u4').tobytes()),maskSHA=sha(mask.tobytes()),packingType=e.codes_get(g,'packingType'),numberOfMissing=int((mask!=0).sum()),missingValue=mv,mode=mode,order=order,primary=int((mask==1).sum()),secondary=int((mask==2).sum()),points=count,bytes=len(b)))
  finally:e.codes_release(g)
print(json.dumps(rows,separators=(',',':')))
