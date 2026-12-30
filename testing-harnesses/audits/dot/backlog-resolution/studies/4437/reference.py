"""Exact reduced-resolution JPEG2000 tile derivative from declared physical packets."""
import pathlib,sys,json,hashlib,struct,io,collections,subprocess,numpy as np
from PIL import Image
roots={4426:pathlib.Path(sys.argv[1]),4428:pathlib.Path(sys.argv[2])};sha=lambda b:hashlib.sha256(b).hexdigest();u=lambda b:int.from_bytes(b,'big')
s=pathlib.Path('studies/4431/reference.py').read_text();exec(s[s.index('def tile_view('):s.index('def ffdecode(')])
docs={q['file']:q for q in json.load(open('studies/4427/out/result.json'))['rows']+json.load(open('studies/4430/out/result.json'))['rows']}
rows=[];held=[]
for r in json.load(open('studies/4435/out/result.json'))['rows']:
 b=(roots[r['study']]/r['file']).read_bytes();assert sha(b)==r['sourceSHA'];s=docs[r['file']]['stream'];g=s['size'];cod=s['coding'];assert len(g['components'])==1 and g['components'][0]['xSub']==g['components'][0]['ySub']==1 and cod['layers']==1 and cod['style']&1==0 and cod['progression'] in (0,2);D=cod['decomposition']
 tiled=[]
 # Every tile across two diverse sources plus representative edges elsewhere.
 for t in r['tiles']:
  if not (r['file'].startswith('ffmpeg-0-') or t['tile'] in (0,len(r['tiles'])//2,len(r['tiles'])-1)):continue
  tile=t['tile'];orig,rect,parts=tile_view(b,s,tile);assert len(parts)==1;part=parts[0];gx,gy=g['grid'];tx,ty=tile%gx,tile//gx;cx=g['tileXOrigin']+tx*g['tileWidth'];cy=g['tileYOrigin']+ty*g['tileHeight'];x,y=max(cx,g['xOrigin']),max(cy,g['yOrigin']);X,Y=min(cx+g['tileWidth'],g['xSize']),min(cy+g['tileHeight'],g['ySize'])
  ceil=lambda x,k:(x+k-1)//k
  resolutions=[]
  for level in range(D+1):
   d=1<<(D-level);x0,x1=ceil(x,d),ceil(X,d);y0,y1=ceil(y,d),ceil(Y,d)
   if x1>x0 and y1>y0:
    # Default precinct exponents15, exactly one precinct per nonempty resolution.
    assert (x1-1)//32768-x0//32768==0 and (y1-1)//32768-y0//32768==0
    resolutions.append(level)
  packets=t['packets'];assert len(resolutions)==len(packets),(r['file'],tile,resolutions,len(packets))
  # External low-resolution wrappers refuse nonzero tile origin. A translation
  # by a full decomposition period preserves all wavelet grid phases; do not
  # claim verification for unaligned origins.
  period=1<<D
  if x%period or y%period:
   held.append(dict(file=r['file'],tile=tile,reason='external reduced decoder cannot handle unaligned image origin'));continue
  def normalized(data):
   a=bytearray(data);assert a[:4]==b'\xff\x4f\xff\x51'
   struct.pack_into('>8I',a,8,X-x,Y-y,0,0,g['tileWidth'],g['tileHeight'],cx-x,cy-y)
   return bytes(a)
  assert np.array_equal(np.asarray(Image.open(io.BytesIO(orig))),np.asarray(Image.open(io.BytesIO(normalized(orig)))))

  mainBytes=s['parts'][0]['offset']-s['offset'];header=orig[:mainBytes+part['headerBytes']];views=[]
  for reduce in (1,2,3):
   last=D-reduce;body=bytearray();keep=0;data=0
   for level,p in zip(resolutions,packets):
    if level<=last:body.extend(b[p['offset']:p['offset']+p['length']]);keep+=1;data+=p['length']
    else:body.extend(b[p['offset']:p['offset']+6]);body.extend(b'\0\xff\x92')
   a=bytearray(header);struct.pack_into('>I',a,mainBytes+6,part['headerBytes']+len(body));a.extend(body);a.extend(b'\xff\xd9')
   fmt='gray' if g['components'][0]['precision']<=8 else 'gray16le'
   def lowres(data):
    proc=subprocess.run(['ffmpeg','-v','error','-lowres',str(reduce),'-f','j2k_pipe','-i','pipe:0','-frames:v','1','-f','rawvideo','-pix_fmt',fmt,'pipe:1'],input=data,capture_output=True)
    assert proc.returncode==0,(r['file'],tile,reduce,proc.stderr[:200]);return proc.stdout
   x0=lowres(normalized(orig));x1=lowres(normalized(bytes(a)));assert x0==x1,(r['file'],tile,reduce,len(x0),len(x1))
   views.append(dict(reduce=reduce,retained=keep,packetBytes=data,wireBytes=len(a),wireSHA=sha(a),normalizedWireSHA=sha(normalized(bytes(a))),outputSHA=sha(x1),outputBytes=len(x1)))

  tiled.append(dict(tile=tile,resolutions=resolutions,fullBytes=len(orig),views=views))
 rows.append(dict(file=r['file'],study=r['study'],sourceSHA=r['sourceSHA'],tiles=tiled));print(r['file'],len(tiled),file=sys.stderr,flush=True)
print(json.dumps({'rows':rows,'held':held,'views':sum(len(t['views']) for r in rows for t in r['tiles'])},separators=(',',':')))
