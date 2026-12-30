"""Independent FFmpeg lossless tiled JPEG2000 source-value controls."""
import pathlib,sys,json,hashlib,ctypes as C,subprocess,numpy as np
root=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(exist_ok=True);sha=lambda b:hashlib.sha256(b).hexdigest()
s=pathlib.Path('studies/4408/reference.py').read_text();exec(s[s.index("lib=C.CDLL"):s.index('rows=[]\nfor q in')])
rows=[];version=subprocess.check_output(['ffmpeg','-version'],text=True).splitlines()[0]
for i,q in enumerate(json.load(open('studies/4408/out/result.json'))['rows'][:3]):
 b=(root/q['file']).read_bytes();z=b[q['wireOffset']:q['wireOffset']+q['wireBytes']];samples=1 if q['width']<=8 else 2;raw,_=aec_call(z,q['count']*samples,q['width'],q['block'],q['rsi'],q['flags'],True)
 png=next(q2 for q2 in json.load(open('studies/4418/out/result.json'))['rows'] if q2['file']==q['file'].replace('grid_ccsds','grid_png'));w,h=png['imageWidth'],png['imageHeight'];x=np.frombuffer(raw,dtype='u1' if samples==1 else '>u2').astype('uint8' if samples==1 else '<u2');assert sha(x.astype('>u4').tobytes())==q['codeSHA'];fmt='gray' if samples==1 else 'gray16le'
 for j,(tile,prog,kind) in enumerate([((64,64),'lrcp','j2k'),((48,64),'rpcl','jp2')]):
  file=f'ffmpeg-{i}-{j}.{kind}';p=out/file
  cmd=['ffmpeg','-v','error','-y','-f','rawvideo','-pixel_format',fmt,'-video_size',f'{w}x{h}','-i','pipe:0','-frames:v','1','-c:v','jpeg2000','-pred','dwt53','-tile_width',str(tile[0]),'-tile_height',str(tile[1]),'-sop','1','-eph','1','-prog',prog,'-format',kind,'-f','image2',str(p)]
  r=subprocess.run(cmd,input=x.tobytes(),capture_output=True)
  if r.returncode:rows.append(dict(file=file,source=q['file'],status='producer refused',error=r.stderr.decode()));continue
  b=p.read_bytes();r=subprocess.run(['ffmpeg','-v','error','-i',str(p),'-frames:v','1','-f','rawvideo','-pix_fmt',fmt,'pipe:1'],capture_output=True);assert r.returncode==0
  y=np.frombuffer(r.stdout,dtype=x.dtype);exact=np.array_equal(y,x);rows.append(dict(file=file,source=q['file'],wireSHA=sha(b),bytes=len(b),sourceCodeSHA=q['codeSHA'],decodedCodeSHA=sha(y.astype('>u4').tobytes()),width=w,height=h,depth=samples*8,tile=tile,progression=prog,kind=kind,status='exact' if exact else 'producer disagreement'))
print(json.dumps({'rows':rows,'version':version,'bytes':sum(q.get('bytes',0) for q in rows)},separators=(',',':')))
