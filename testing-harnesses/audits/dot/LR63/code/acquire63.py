"""Pass the receipts TSV and a destination. Read DLLs as inert bytes only."""
from csv import DictReader
from hashlib import sha256
from io import BytesIO
from pathlib import Path
from sys import argv
from urllib.request import urlopen
from zipfile import ZipFile
dst=Path(argv[2]);dst.mkdir(parents=True,exist_ok=True)
with open(argv[1]) as f:
 for r in DictReader(f,delimiter='\t'):
  assert r['url'].startswith('https://api.nuget.org/v3-flatcontainer/')
  with urlopen(r['url'],timeout=40) as s:
   pkg=s.read(16<<20)
  assert sha256(pkg).hexdigest()==r['package_sha256']
  with ZipFile(BytesIO(pkg)) as z:
   assert z.getinfo(r['member']).file_size==int(r['bytes'])
   dll=z.read(r['member'])
  assert sha256(dll).hexdigest()==r['member_sha256']
  name=Path(r['member']).stem+'-'+r['version']+'.dll'
  (dst/name).write_bytes(dll)
