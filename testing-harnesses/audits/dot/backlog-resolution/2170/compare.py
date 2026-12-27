"""Actual released sdist/wheel Core Metadata comparison; no package build/execution."""
from pathlib import Path
import json,hashlib,tarfile,zipfile,email,urllib.request
from packaging.metadata import parse_email,Metadata
from packaging.requirements import Requirement
d=Path(__file__).parent
rows=json.loads((d/'manifest.json').read_text()); results=[]
for r in rows:
 s=d/'sdists'/r['file']
 with tarfile.open(s) as t:
  h=next(x for x in t.getmembers() if x.isfile() and len(x.name.split('/'))==2 and x.name.endswith('/PKG-INFO'))
  b=t.extractfile(h).read()
 raw,unparsed=parse_email(b)
 try: Metadata.from_raw(raw,validate=True); valid=True
 except Exception as e: valid=False; print('packaging validation',r['file'],repr(e),flush=True)
 static=r['metadata_version'] in ['2.2','2.3','2.4','2.5'] and not r['dynamic'] and valid and not unparsed
 q=dict(file=r['file'],metadata_version=r['metadata_version'],dynamic=r['dynamic'],eligible=static,packaging_valid=valid,unparsed=list(unparsed),sidecar=len(b),distribution_bytes=r['bytes'])
 # Match public wheel by exact release, not a claim it derives from the captured sdist.
 try:
  with urllib.request.urlopen(f'https://pypi.org/pypi/{r["name"]}/{r["version"]}/json',timeout=15) as f:j=json.load(f)
  wheels=sorted((x for x in j['urls'] if x['packagetype']=='bdist_wheel' and x['size']<4_000_000),key=lambda x: ('none-any' not in x['filename'],x['size']))
  if wheels:
   w=wheels[0];out=d/'wheels';out.mkdir(exist_ok=True);p=out/w['filename']
   if not p.exists():
    with urllib.request.urlopen(w['url'],timeout=20) as f:p.write_bytes(f.read())
   assert hashlib.sha256(p.read_bytes()).hexdigest()==w['digests']['sha256']
   with zipfile.ZipFile(p) as z: m=z.read(next(n for n in z.namelist() if n.endswith('.dist-info/METADATA')))
   wm=email.message_from_bytes(m);sm=email.message_from_bytes(b)
   deps=lambda x: sorted(str(Requirement(v)) for v in x.get_all('Requires-Dist',[]))
   q.update(wheel=w['filename'],wheel_sha256=w['digests']['sha256'],wheel_metadata_sha256=hashlib.sha256(m).hexdigest(),exact_bytes=m==b,dependency_fields_equal=deps(wm)==deps(sm) and wm['Requires-Python']==sm['Requires-Python'],wheel_url=w['url'])
 except Exception as e:q['wheel_error']=repr(e)
 results.append(q);print(json.dumps(q),flush=True)
(d/'results.json').write_text(json.dumps(results,indent=2)+'\n')
