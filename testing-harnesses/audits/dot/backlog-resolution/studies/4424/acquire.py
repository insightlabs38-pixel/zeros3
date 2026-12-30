"""Extract exact complete J2K codestreams from independently pinned producer/DICOM sources."""
import pathlib,sys,json,hashlib,pydicom
from pydicom.encaps import generate_frames
grib=pathlib.Path(sys.argv[1]);dicom=pathlib.Path(sys.argv[2]);out=pathlib.Path(sys.argv[3]);out.mkdir(exist_ok=True);sha=lambda b:hashlib.sha256(b).hexdigest()
s=pathlib.Path('studies/4375/reference.py').read_text();exec(s[s.index('def u('):s.index('rows=[]\nfor f in')])
rows=[]
for q in json.load(open('studies/4407/out/result.json')):
 if q['status']!='exact' or q['packingType']!='grid_jpeg':continue
 b=(grib/q['file']).read_bytes();assert sha(b)==q['wireSHA'];m=messages(b)[0][0];f=m['fields'][0];sec=next(x for x in m['sections'] if x['num']==7);z=b[sec['offset']+5:sec['offset']+sec['length']];assert z[:2]==b'\xff\x4f' and z[-2:]==b'\xff\xd9'
 name=q['file']+'.j2k';(out/name).write_bytes(z);rows.append(dict(file=name,source=q['file'],sourceSHA=sha(b),wireSHA=sha(z),bytes=len(z),kind='GRIB actual source-equivalent'))
for name in ('MR_small_jp2klossless.dcm','JPEG2000.dcm','JPEG2000-embedded-sequence-delimiter.dcm'):
 p=dicom/name;b=p.read_bytes();d=pydicom.dcmread(p);frames=list(generate_frames(d.PixelData,number_of_frames=int(getattr(d,'NumberOfFrames',1))))
 for j,z in enumerate(frames):
  padding=b''
  if z.endswith(b'\xff\xd9\0'):z,padding=z[:-1],z[-1:]
  if z[:2]!=b'\xff\x4f' or z[-2:]!=b'\xff\xd9':
   rows.append(dict(source=name,sourceSHA=sha(b),frame=j,status='opaque encapsulated frame',bytes=len(z),wireSHA=sha(z)));continue
  file=f'{name}-{j}.j2k';(out/file).write_bytes(z);rows.append(dict(file=file,source=name,sourceSHA=sha(b),wireSHA=sha(z),bytes=len(z),kind='DICOM public original encoded frame',frame=j,containerPad=len(padding)))
print(json.dumps(rows,separators=(',',':')))
