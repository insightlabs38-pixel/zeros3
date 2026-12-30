"""Exact rectangular tile-grid subset JPEG2000 codestream projection."""
import pathlib,sys,json,hashlib,struct,io,subprocess,numpy as np
from PIL import Image
roots={4425:pathlib.Path(sys.argv[1]),4426:pathlib.Path(sys.argv[2]),4428:pathlib.Path(sys.argv[3])};sha=lambda b:hashlib.sha256(b).hexdigest()
s=pathlib.Path('studies/4431/reference.py').read_text();exec(s[s.index('def ffdecode('):s.index('docs=json.load')])
def grid_view(b,s,lo,hi):
 g=s['size'];gx,gy=g['grid'];tx,ty=lo;TX,TY=hi;assert 0<=tx<TX<=gx and 0<=ty<TY<=gy
 cx=g['tileXOrigin']+tx*g['tileWidth'];cy=g['tileYOrigin']+ty*g['tileHeight'];x=max(cx,g['xOrigin']);y=max(cy,g['yOrigin']);X=min(g['tileXOrigin']+TX*g['tileWidth'],g['xSize']);Y=min(g['tileYOrigin']+TY*g['tileHeight'],g['ySize'])
 a=bytearray(b[s['offset']:s['parts'][0]['offset']]);off=s['main'][0]['offset']-s['offset']+6;struct.pack_into('>8I',a,off,X,Y,x,y,g['tileWidth'],g['tileHeight'],cx,cy)
 parts=[]
 for p in s['parts']:
  ix,iy=p['tile']%gx,p['tile']//gx
  if tx<=ix<TX and ty<=iy<TY:
   t=bytearray(b[p['offset']:p['offset']+p['length']]);struct.pack_into('>H',t,4,(iy-ty)*(TX-tx)+ix-tx);a.extend(t);parts.append(p)
 a.extend(b'\xff\xd9');return bytes(a),[x-g['xOrigin'],y-g['yOrigin'],X-x,Y-y],parts
docs=json.load(open('studies/4427/out/result.json'))['rows']+json.load(open('studies/4430/out/result.json'))['rows'];rows=[]
for q in docs:
 if q['study'] not in roots:continue
 b=(roots[q['study']]/q['file']).read_bytes();assert sha(b)==q['sourceSHA'];s=q['stream'];g=s['size'];gx,gy=g['grid'];full=np.asarray(Image.open(io.BytesIO(b[s['offset']:s['offset']+s['length']])))
 selectors=[((0,0),(gx,gy)),((0,0),(min(2,gx),min(2,gy))),((max(0,gx-2),max(0,gy-2)),(gx,gy)),((0,0),(gx,1)),((0,0),(1,gy)),((0,1),(gx,gy)),((1,0),(gx,gy)),((gx//3,gy//3),(min(gx,gx//3+2),min(gy,gy//3+2)))]
 out=[]
 for lo,hi in sorted(set(selectors)):
  if not (lo[0]<hi[0] and lo[1]<hi[1]):continue
  view,(x,y,w,h),parts=grid_view(b,s,lo,hi);a=np.asarray(Image.open(io.BytesIO(view)));assert np.array_equal(a,full[y:y+h,x:x+w]),(q['file'],lo,hi)
  dual=False
  if q['study'] in (4426,4428) and lo==(0,0) and hi==(min(2,gx),min(2,gy)):
   depth=g['components'][0]['precision'];want=ffdecode(b[s['offset']:s['offset']+s['length']],g['width'],g['height'],depth)[y:y+h,x:x+w];got=ffdecode(view,w,h,depth);assert np.array_equal(got,want);dual=True
  out.append(dict(lo=lo,hi=hi,rect=[x,y,w,h],wireBytes=len(view),wireSHA=sha(view),parts=[p['sha'] for p in parts],selectedPartBytes=sum(p['length'] for p in parts),dual=dual))
 rows.append(dict(file=q['file'],study=q['study'],sourceSHA=q['sourceSHA'],sourceStatus=q['producerStatus'],wholeBytes=q['bytes'],grid=[gx,gy],views=out));print(q['file'],len(out),file=sys.stderr,flush=True)
print(json.dumps({'rows':rows,'views':sum(len(r['views']) for r in rows),'dual':sum(q['dual'] for r in rows for q in r['views'])},separators=(',',':')))
