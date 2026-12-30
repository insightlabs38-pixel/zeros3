import pathlib,sys,json,hashlib,numpy as np,pydicom
from pydicom.pixels import pixel_array
p=pathlib.Path('studies/4297/reference.py').read_text();exec(p[:p.index('result=[]\nfor name in names:')])
base=pathlib.Path(sys.argv[2]);source=json.load(open('studies/4308/out/source.json'));rows=[]
for f in source:
 b=(base/f['file']).read_bytes();assert sha(b)==f['sha'];d=pydicom.dcmread(base/f['file']);a=pixel_array(base/f['file'],raw=True);w=int(d.BitsAllocated)//8;dtype='<i'+str(w) if d.PixelRepresentation else '<u'+str(w);raw=a.astype(dtype).tobytes()
 try:
  q=parse(b);status=q['status'];px=q.get('pixel')
  if px:
   r=d.get_item(Tag(0x7fe00010));assert r.value_tell==px['offset'] and sha(r.value)==px['rawSHA']
 except (ValueError,UnicodeError,struct.error) as e:status='opaque strict layout: '+str(e);px=None
 rows.append(dict(**f,syntax=str(d.file_meta.TransferSyntaxUID),shape=list(a.shape),width=w,bitsStored=int(d.BitsStored),pixelRepresentation=int(d.PixelRepresentation),photometric=str(d.PhotometricInterpretation),canonicalStoredWordSHA=sha(raw),canonicalBytes=len(raw),physicalStatus=status,pixel=px,topLevelCount=len(q.get('elements',[])) if status=='verified physical' else 0,metaCount=len(q.get('meta',[])) if status=='verified physical' else 0,rawPixelEqualsCanonical=(sha(d.PixelData)==sha(raw) if px and px['declared']!=0xffffffff else None)))
print(json.dumps(rows,separators=(',',':')))
