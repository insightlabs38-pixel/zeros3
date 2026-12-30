import pathlib,sys,json,urllib.request,hashlib
d=pathlib.Path(sys.argv[1]);d.mkdir(exist_ok=True);m=json.loads((pathlib.Path(__file__).parent/'out/source.json').read_text())
for r in m['items']:
 p=d/r['file']
 if not p.is_file():p.write_bytes(urllib.request.urlopen(f"https://raw.githubusercontent.com/EarthScope/libmseed/{m['ref']}/test/data/{r['file']}",timeout=30).read())
 b=p.read_bytes();assert len(b)==r['size'] and hashlib.sha256(b).hexdigest()==r['sha'] and hashlib.sha1(b'blob '+str(len(b)).encode()+b'\0'+b).hexdigest()==r['blob']
print('verified',len(m['items']),m['ref'])
