from pathlib import Path
import hashlib,json,sys
root=Path(sys.argv[1]);root.mkdir(exist_ok=False);rows=[]
def one(p,expected,size):
 b=p.read_bytes();assert len(b)==size and hashlib.sha256(b).hexdigest()==expected;q=root/p.name;q.write_bytes(b);rows.append(dict(path=q.name,bytes=len(b),sha256=expected))
p=Path('studies/5282/out');m=json.load(open(p/'fixture-manifest.json'))
for x in m['files']:one(p/'representative'/x['path'],x['sha256'],x['bytes'])
p=Path('studies/5284/out')
for x in json.load(open(p/'reference.json')):one(p/x['label'],x['sha256'],x['bytes'])
p=Path('studies/5285/out');x=json.load(open(p/'empty-fixture.json'));one(p/x['path'],x['sha256'],x['bytes'])
print(json.dumps(rows,indent=2,sort_keys=True))
