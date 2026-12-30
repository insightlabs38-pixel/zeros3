"""Exact independent JPEG2000 single-tile codestream projection, original compressed payload retained."""
import pathlib,sys,json,hashlib,struct,io,subprocess,tempfile,numpy as np
from PIL import Image
roots={4425:pathlib.Path(sys.argv[1]),4426:pathlib.Path(sys.argv[2]),4428:pathlib.Path(sys.argv[3])};sha=lambda b:hashlib.sha256(b).hexdigest();rows=[]
def tile_view(b,stream,tile):
 g=stream['size'];gx,gy=g['grid'];tx=tile%gx;ty=tile//gx;cx=g['tileXOrigin']+tx*g['tileWidth'];cy=g['tileYOrigin']+ty*g['tileHeight'];x=max(cx,g['xOrigin']);y=max(cy,g['yOrigin']);X=min(cx+g['tileWidth'],g['xSize']);Y=min(cy+g['tileHeight'],g['ySize'])
 assert X>x and Y>y
 a=bytearray(b[stream['offset']:stream['parts'][0]['offset']]);s=stream['main'][0];assert s['marker']==0x51
 off=s['offset']-stream['offset']+6 # marker2 + length2 + Rsiz2
 struct.pack_into('>8I',a,off,X,Y,x,y,g['tileWidth'],g['tileHeight'],cx,cy)
 parts=[p for p in stream['parts'] if p['tile']==tile]
 for p in parts:
  t=bytearray(b[p['offset']:p['offset']+p['length']]);assert t[:2]==b'\xff\x90';t[4:6]=bytes(2)
  # Preserve Psot zero only when this is terminal; selected last tile part
  # still ends immediately before the synthetic EOC.
  a.extend(t)
 a.extend(b'\xff\xd9')
 return bytes(a),[x-g['xOrigin'],y-g['yOrigin'],X-x,Y-y],parts
def ffdecode(b,w,h,depth):
 fmt='gray' if depth<=8 else 'gray16le';r=subprocess.run(['ffmpeg','-v','error','-f','j2k_pipe','-i','pipe:0','-frames:v','1','-f','rawvideo','-pix_fmt',fmt,'pipe:1'],input=b,capture_output=True)
 assert r.returncode==0,(r.stderr[:200],w,h);return np.frombuffer(r.stdout,dtype='u1' if depth<=8 else '<u2').reshape(h,w)
docs=json.load(open('studies/4427/out/result.json'))['rows']+json.load(open('studies/4430/out/result.json'))['rows']
for q in docs:
 if q['study'] not in roots:continue
 b=(roots[q['study']]/q['file']).read_bytes();assert sha(b)==q['sourceSHA'];z=q['stream'];raw=b[z['offset']:z['offset']+z['length']];g=z['size'];full=np.asarray(Image.open(io.BytesIO(raw)));assert full.shape[:2]==(g['height'],g['width'])
 outputs=[];tiles=g['grid'][0]*g['grid'][1]
 for t in range(tiles):
  view,(x,y,w,h),parts=tile_view(b,z,t);a=np.asarray(Image.open(io.BytesIO(view)));expected=full[y:y+h,x:x+w];assert a.shape==expected.shape and np.array_equal(a,expected),(q['file'],t,a.shape,expected.shape)
  ff=False
  if t in (0,tiles//2,tiles-1) and q['study'] in (4426,4428):
   depth=g['components'][0]['precision'];want=ffdecode(raw,g['width'],g['height'],depth)[y:y+h,x:x+w];got=ffdecode(view,w,h,depth);assert np.array_equal(got,want);ff=True
  outputs.append(dict(tile=t,rect=[x,y,w,h],wireBytes=len(view),wireSHA=sha(view),samplesSHA=sha(a.astype('>u4').tobytes()),parts=[p['sha'] for p in parts],selectedPartBytes=sum(p['length'] for p in parts),ffmpeg=ff))
 rows.append(dict(file=q['file'],study=q['study'],sourceSHA=q['sourceSHA'],sourceStatus=q['producerStatus'],wholeBytes=q['bytes'],views=outputs));print(q['file'],tiles,file=sys.stderr,flush=True)
print(json.dumps({'rows':rows,'files':len(rows),'views':sum(len(q['views']) for q in rows),'dual':sum(v['ffmpeg'] for q in rows for v in q['views'])},separators=(',',':')))
