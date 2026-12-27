"""Recover the exact pinned public producer fixtures, locally only."""
from pathlib import Path
from urllib.request import urlopen
from urllib.parse import quote
import json,hashlib
root=Path(__file__).parent
manifest=json.loads((root/'manifest.json').read_text())
pin=manifest['commit'];assert pin=='21d1d7e3938638e87cda24a67f916169d0d8f4ae'
base=f'https://raw.githubusercontent.com/jchelly/hdfstream-python/{pin}/'
for row in manifest['files']:
 path=row['path'];dest=root/'external'/path;dest.parent.mkdir(parents=True,exist_ok=True)
 if dest.exists():data=dest.read_bytes()
 else:
  with urlopen(base+quote(path,safe='/'),timeout=20) as f:data=f.read(1<<20)
 assert len(data)==row['bytes']
 assert hashlib.sha1(b'blob '+str(len(data)).encode()+b'\0'+data).hexdigest()==row['git_blob']
 assert hashlib.sha256(data).hexdigest()==row['sha256']
 dest.write_bytes(data)
print('Verified',len(manifest['files']),'exact public Git blobs')
