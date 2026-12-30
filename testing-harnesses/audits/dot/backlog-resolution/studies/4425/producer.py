"""Independent actual quantized weather code JPEG2000 controls: tile grids and box wrappers."""
import pathlib,sys,json,hashlib,ctypes as C,numpy as np
from PIL import Image,features
root=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(exist_ok=True);sha=lambda b:hashlib.sha256(b).hexdigest()
s=pathlib.Path('studies/4408/reference.py').read_text();exec(s[s.index("lib=C.CDLL"):s.index('rows=[]\nfor q in')])
rows=[]
for i,q in enumerate(json.load(open('studies/4408/out/result.json'))['rows'][:3]):
 b=(root/q['file']).read_bytes();assert sha(b)==q['sourceSHA'];z=b[q['wireOffset']:q['wireOffset']+q['wireBytes']];samples=1 if q['width']<=8 else 2;raw,_=aec_call(z,q['count']*samples,q['width'],q['block'],q['rsi'],q['flags'],True)
 # Actual raster encounter order: dimensions from original PNG sibling manifest.
 png=next(q2 for q2 in json.load(open('studies/4418/out/result.json'))['rows'] if q2['file']==q['file'].replace('grid_ccsds','grid_png'))
 w,h=png['imageWidth'],png['imageHeight'];x=np.frombuffer(raw,dtype='u1' if samples==1 else '>u2').astype('uint8' if samples==1 else 'uint16').reshape(h,w);assert sha(x.astype('>u4').tobytes())==q['codeSHA']
 for j,(tile,progression,rawcodestream) in enumerate([((64,32),'LRCP',True),((48,64),'RPCL',True),((96,48),'CPRL',False)]):
  file=f'{i}-{j}.j2k' if rawcodestream else f'{i}-{j}.jp2';p=out/file
  Image.fromarray(x).save(p,format='JPEG2000',no_jp2=rawcodestream,tile_size=tile,progression=progression,irreversible=False,num_resolutions=3,codeblock_size=(16,16))
  decoded=np.asarray(Image.open(p));exact=decoded.shape==x.shape and np.array_equal(decoded,x);print(file,exact,"diff",int(np.count_nonzero(decoded!=x)) if decoded.shape==x.shape else None,file=sys.stderr)
  data=p.read_bytes();rows.append(dict(file=file,source=q['file'],sourceCodeSHA=q['codeSHA'],decodedCodeSHA=sha(decoded.astype('>u4').tobytes()),wireSHA=sha(data),bytes=len(data),width=w,height=h,depth=samples*8,tile=tile,progression=progression,kind='raw J2K' if rawcodestream else 'JP2 boxed',status='exact' if exact else 'producer disagreement'))
print(json.dumps({'rows':rows,'version':features.version('jpg_2000'),'bytes':sum(r['bytes'] for r in rows)},separators=(',',':')))
