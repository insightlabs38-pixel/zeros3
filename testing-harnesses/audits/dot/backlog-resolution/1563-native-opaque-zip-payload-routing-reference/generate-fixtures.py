import sys,zipfile,hashlib,io,json
from pathlib import Path
out=Path(sys.argv[1]);tool=Path(sys.argv[2])
# Genuine opaque member payload shared across archive versions, plus differing real owner source.
opaque=(tool/'bin/go').read_bytes()[:4<<20]
meta=[]
for method in (zipfile.ZIP_BZIP2,zipfile.ZIP_LZMA):
 for v in (191,195):
  p=out/f'method-{method}-{v}.zip';src=Path(f'/tmp/zs-base{v}/zeros3.go').read_bytes()
  with zipfile.ZipFile(p,'w') as z:
   for name,data,m in [('tool-opaque.bin',opaque,method),('source.go',src,zipfile.ZIP_DEFLATED)]:
    i=zipfile.ZipInfo(name,date_time=(2026,1,1,0,0,0));i.compress_type=m;z.writestr(i,data)
  with zipfile.ZipFile(p) as z:
   assert z.read('tool-opaque.bin')==opaque and z.read('source.go')==src
   o=z.getinfo('tool-opaque.bin');s=z.getinfo('source.go')
  b=p.read_bytes();meta.append(dict(name=p.name,bytes=len(b),sha=hashlib.sha256(b).hexdigest(),opaque_stored=o.compress_size,opaque_original=o.file_size,source_stored=s.compress_size,source_original=s.file_size,method=method))
 Path(out/'fixture-manifest.json').write_text(json.dumps(meta,indent=2)+'\n')
print(meta)
