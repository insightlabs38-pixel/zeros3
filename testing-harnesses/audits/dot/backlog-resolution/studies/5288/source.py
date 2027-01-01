from pathlib import Path
import json,hashlib,zipfile,sys,urllib.request
root=Path(sys.argv[1]);root.mkdir(exist_ok=False);manifest=[]
srcs=[('b811b52aa4a26b1c205571c9ff08f15621f937ce','f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69',Path('/tmp/zs-owner235-5263.go')),('9df15d5785cf8b538df4eba2d986efd1df62c1fb','0a54d87fa3bde61e7b47e7896390547c151665c425f1c86a0a5781a386ad30b9',Path('owner247/zeros3.go')),('7498f738db0ae013e84d3e32864b54b44660912d','fe52c5a3770d51fdefb808aeb18a7dd10b1547a103d59877e0af5833fbe23ea4',Path('owner251/zeros3.go'))]
def sha(b):return hashlib.sha256(b).hexdigest()
for i,(rev,h,p)in enumerate(srcs):
 b=p.read_bytes()if p.exists()else urllib.request.urlopen('https://raw.githubusercontent.com/insightlabs38-pixel/zeros3/'+rev+'/zeros3.go',timeout=90).read();assert sha(b)==h;q=root/f'owner-r{i}.raw';q.write_bytes(b);manifest.append(dict(path=q.name,bytes=len(b),sha=h))
p=Path('studies/5286/out');m=json.load(open(p/'photo-manifest.json'));assert sha((p/'photo-revisions.zip').read_bytes())==m['archive_sha256']
with zipfile.ZipFile(p/'photo-revisions.zip')as z:
 for i,x in enumerate(m['files']):
  b=z.read(x['label']);assert sha(b)==x['sha256']and len(b)==x['bytes'];q=root/f'photo-r{i}.raw';q.write_bytes(b);manifest.append(dict(path=q.name,bytes=len(b),sha=x['sha256']))
print(json.dumps(manifest,indent=2))
