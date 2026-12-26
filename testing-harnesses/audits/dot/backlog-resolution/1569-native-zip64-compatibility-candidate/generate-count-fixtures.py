import sys,zipfile,hashlib,json
from pathlib import Path
out=Path(sys.argv[1]);rows=[]
for n in (65534,65535,65536):
 p=out/f'count-{n}.zip'
 with zipfile.ZipFile(p,'w',compression=zipfile.ZIP_STORED,allowZip64=True) as z:
  for j in range(n):
   i=zipfile.ZipInfo(f'entries/{j:06d}.txt',date_time=(2026,1,1,0,0,0));z.writestr(i,f'valid stored entry {j}\n'.encode())
 with zipfile.ZipFile(p) as z:
  assert len(z.infolist())==n and z.testzip() is None
 data=p.read_bytes();rows.append(dict(name=p.name,count=n,bytes=len(data),sha256=hashlib.sha256(data).hexdigest()))
(out/'manifest.json').write_text(json.dumps(rows,indent=2)+'\n')
print(rows)
