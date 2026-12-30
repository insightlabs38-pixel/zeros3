import hashlib,json,pathlib,subprocess,sys
root=pathlib.Path(sys.argv[1]);root.mkdir(exist_ok=True);m=json.loads(pathlib.Path('studies/4263/source.json').read_text());rows=[]
for f in m['files']:
 p=root/pathlib.Path(f['path']).name
 def valid(b):return len(b)==f['size'] and hashlib.sha1(b'blob '+str(len(b)).encode()+b'\0'+b).hexdigest()==f['git']
 if not p.is_file() or not valid(p.read_bytes()):
  tmp=p.with_suffix(p.suffix+'.tmp');subprocess.run(['curl','-fsSL','--retry','2','--max-time','60',f"https://raw.githubusercontent.com/{m['repo']}/{m['revision']}/{f['path']}",'-o',str(tmp)],check=True);assert valid(tmp.read_bytes());tmp.replace(p)
 b=p.read_bytes();assert valid(b);rows.append(dict(file=p.name,git=f['git'],size=len(b),sha=hashlib.sha256(b).hexdigest()))
print(json.dumps(rows,separators=(',',':')))
