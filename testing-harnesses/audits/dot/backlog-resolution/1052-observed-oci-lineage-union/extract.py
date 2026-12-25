# Reproduce normalized receipts from exact upstream Git blob bytes.
# Usage: python extract.py descriptor-receipts.json directory-with-commit-md > rebuilt.json
import hashlib,json,pathlib,re,sys
receipts=json.load(open(sys.argv[1]));root=pathlib.Path(sys.argv[2]);out=[]
for r in receipts:
 data=(root/(r['commit']+'.md')).read_bytes()
 blob=hashlib.sha1(f'blob {len(data)}\0'.encode()+data).hexdigest()
 assert blob==r['blob'],(r['commit'],blob,r['blob'])
 s=data.decode();images=[]
 for b in re.split(r'^### ',s,flags=re.M)[1:]:
  platform=b.splitlines()[0].split(' - ',1)[1]
  manifest=re.search(r'\$ docker pull \S+@(sha256:[0-9a-f]{64})',b)[1]
  body=re.split(r'-\s*Layers:\s*\n',b,maxsplit=1)[1]
  parts=re.split(r'\n?\t-\t`(sha256:[0-9a-f]{64})`\s*\n',body)
  layers=[]
  for i in range(1,len(parts),2):
   n=re.search(r'Size:\s+.*?\((\d+) bytes\)',parts[i+1]) or re.search(r'Size:\s+(\d+(?:\.\d+)?) B\b',parts[i+1])
   size=float(n[1]);assert size.is_integer()
   mime=re.search(r'MIME:\s+([^\s]+)',parts[i+1])[1]
   layers.append(dict(id=parts[i],n=int(size),mime=mime))
  assert layers
  images.append(dict(platform=platform,manifest=manifest,layers=layers))
 index=re.search(r'\$ docker pull \S+@(sha256:[0-9a-f]{64})',s)[1]
 assert index==r['index'] and images==r['images']
 out.append({**r,'images':images})
print(json.dumps(out,separators=(',',':')))
