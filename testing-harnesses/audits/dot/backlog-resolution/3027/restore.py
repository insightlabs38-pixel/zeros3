import base64,hashlib,io,json,pathlib,sys,tarfile
here=pathlib.Path(__file__).resolve().parent/'fixtures';target=pathlib.Path(sys.argv[1])
for p in sorted(here.glob('*.json')):
 m=json.loads(p.read_text());b=b''
 for x in m['parts']:
  part=base64.b64decode((here/x['file']).read_text(),validate=False)
  assert hashlib.sha256(part).hexdigest()==x['sha256']
  b+=part
 assert len(b)==m['bytes'] and hashlib.sha256(b).hexdigest()==m['sha256']
 destination=target/m['name']
 if destination.exists():
  print('preserve existing',destination);continue
 with tarfile.open(fileobj=io.BytesIO(b),mode='r:gz') as t:
  for member in t.getmembers():
   assert pathlib.PurePosixPath(member.name).parts[0]==m['name']
  t.extractall(target,filter='data')
 print(m['name'],m['sha256'])
