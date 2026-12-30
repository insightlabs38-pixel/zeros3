import pathlib,urllib.request,hashlib,json,sys
root=pathlib.Path(sys.argv[1]);root.mkdir(exist_ok=True)
m=json.load(open('studies/4446/out/source.json'))
for q in m:
 f=root/q['file']
 if not f.exists():f.write_bytes(urllib.request.urlopen(f"https://raw.githubusercontent.com/{q['repo']}/{q['ref']}/{q['path']}",timeout=30).read())
 b=f.read_bytes();assert len(b)==q['size'] and hashlib.sha1(b'blob '+str(len(b)).encode()+b'\0'+b).hexdigest()==q['blob'] and hashlib.sha256(b).hexdigest()==q['sha']
print('verified',len(m))
