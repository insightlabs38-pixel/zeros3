"""Independent valid PNG/GRIB2 grammar controls: all scalar depths and raw RGB(A)."""
import pathlib,sys,json,hashlib,struct,zlib,io,subprocess,numpy as np,eccodes as e
from PIL import Image
root=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(exist_ok=True);sha=lambda b:hashlib.sha256(b).hexdigest()
s=pathlib.Path('studies/4375/reference.py').read_text();exec(s[s.index('def u('):s.index('rows=[]\nfor f in')]);s=pathlib.Path('studies/4418/reference.py').read_text();exec(s[s.index('def paeth('):s.index('def unpack_png(')])
raw=(root/'cfrzr_and_cprat.grib').read_bytes();m=messages(raw)[0][0];f=m['fields'][0];sec={s['num']:raw[s['offset']:s['offset']+s['length']] for s in m['sections']};count=f['points'];assert f['bitmapType']==255
g=e.codes_new_from_message(raw[:m['length']])
try:w,h=e.codes_get(g,'Ni'),e.codes_get(g,'Nj')
finally:e.codes_release(g)
assert w*h==count
def section(n,data):return struct.pack('>IB',len(data)+5,n)+data
rows=[]
for width in (1,2,4,8,16,24,32):
 depth=width if width<=16 else 8;color=0 if width<=16 else 2 if width==24 else 6;channels=1 if color==0 else 3 if color==2 else 4
 vals=((np.arange(count,dtype=np.uint64)*31337+np.arange(count,dtype=np.uint64)**2*17)^(np.arange(count,dtype=np.uint64)<<13))&((1<<width)-1)
 if width in (24,32):vals[::15]=(1<<width)-1
 rb=(w*channels*depth+7)//8;bpp=max(1,(channels*depth+7)//8);prev=bytes(rb);filtered=bytearray()
 for y in range(h):
  v=vals[y*w:(y+1)*w]
  if width<8:row=np.packbits(((v[:,None]>>np.arange(width-1,-1,-1,dtype=np.uint64))&1).astype(np.uint8).ravel()).tobytes()
  else:row=b''.join(int(x).to_bytes(channels*depth//8,'big') for x in v)
  assert len(row)==rb;k=y%5;filtered.append(k)
  for j,x in enumerate(row):a=row[j-bpp] if j>=bpp else 0;b=prev[j];c=prev[j-bpp] if j>=bpp else 0;filtered.append((x-filterval(k,a,b,c))&255)
  prev=row
 z=zlib.compress(filtered,6);png=b'\x89PNG\r\n\x1a\n'+makechunk(b'IHDR',struct.pack('>IIBBBBB',w,h,depth,color,0,0,0))+makechunk(b'tEXt',b'control\0raw samples')+b''.join(makechunk(b'IDAT',z[i:i+257]) for i in range(0,len(z),257))+makechunk(b'IEND',b'')
 rep=struct.pack('>IHfhhBB',count,41,0.0,0,0,width,0);body=sec[1]+sec.get(2,b'')+sec[3]+sec[4]+section(5,rep)+sec[6]+section(7,png)+b'7777';b=raw[:8]+struct.pack('>Q',16+len(body))+body
 # Independent PNG implementation checks the known code array even if an
 # external GRIB wrapper declines a standard image depth.
 img=np.asarray(Image.open(io.BytesIO(png)))
 if color==0:
  px=img.astype(np.uint64).ravel()
  if width==1:assert np.all(px<=1)
  elif width in (2,4):assert np.all(px%(255//((1<<width)-1))==0);px=px//(255//((1<<width)-1))
 else:
  px=np.zeros(count,dtype=np.uint64)
  for j in range(channels):px=(px<<8)|img.reshape(count,channels)[:,j].astype(np.uint64)
 assert np.array_equal(px,vals)
 name=f'png-raw-w{width}.grib';(out/name).write_bytes(b)
 # Isolate external program validity checks, never let one refused codec
 # terminate the entire reproducible qualification panel.
 child="""import sys,resource,hashlib,json,numpy as np,eccodes as e
resource.setrlimit(resource.RLIMIT_CORE,(0,0))
g=e.codes_new_from_message(open(sys.argv[1],'rb').read())
try:
 v=np.asarray(e.codes_get_array(g,'values'),dtype='>f8');print(json.dumps({'sha':hashlib.sha256(v.tobytes()).hexdigest(),'count':len(v)}))
finally:e.codes_release(g)
"""
 proc=subprocess.run([sys.executable,'-c',child,str(out/name)],capture_output=True,text=True,timeout=15)
 expected=sha(vals.astype('>f8').tobytes())
 if proc.returncode==0:
  got=json.loads(proc.stdout);status='exact' if got['sha']==expected and got['count']==count else 'external disagreement'
 else:status='external refused';got={'returnCode':proc.returncode,'diagnostic':proc.stderr.strip().splitlines()[0] if proc.stderr.strip() else ''}
 rows.append(dict(file=name,width=width,status=status,packingType='grid_png',wireSHA=sha(b),valueSHA=expected,knownCodeSHA=sha(vals.astype('>u4').tobytes()),knownValueSHA=expected,points=count,bytes=len(b),pngExternal='Pillow exact raw samples',gribExternal=got))
print(json.dumps(rows,separators=(',',':')))
