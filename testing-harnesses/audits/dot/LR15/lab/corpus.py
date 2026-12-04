from pathlib import Path
import json, tarfile, sys, hashlib
src,out=sys.argv[1:]
by={}
mime={'.go':'text/x-go','.py':'text/x-python','.c':'text/x-c','.h':'text/x-c','.md':'text/markdown','.rst':'text/plain','.txt':'text/plain','.json':'application/json','.yaml':'application/yaml','.yml':'application/yaml','.xml':'application/xml','.sh':'text/x-shellscript','.js':'application/javascript','.ts':'text/typescript','.css':'text/css','.html':'text/html','.png':'image/png','.jpg':'image/jpeg','.svg':'image/svg+xml'}
with tarfile.open(src,'r|gz') as archive:
 for item in archive:
  if not item.isfile() or '/' not in item.name:continue
  k=item.name.split('/',1)[1]
  if not k or '\x00' in k:continue
  f=archive.extractfile(item)
  md=hashlib.md5(); h=hashlib.sha256()
  while True:
   x=f.read(1<<17)
   if not x:break
   md.update(x);h.update(x)
  identity=hashlib.sha256(b"lr15/proxy-native-manifest/v1\x00"+h.digest()+k.encode()).hexdigest()
  raw=hashlib.sha256(b"lr15/proxy-uuid/v1\x00"+k.encode()).hexdigest()[:32]
  uuid=raw[:8]+'-'+raw[8:12]+'-'+raw[12:16]+'-'+raw[16:20]+'-'+raw[20:32]
  by[k]={'key':k,'manifest_uuid':uuid,'manifest_sha256':identity,'size':item.size,'etag':md.hexdigest(),'content_type':mime.get(Path(k).suffix.lower(),'application/octet-stream')}
with Path(out).open('w') as f:
 for k in sorted(by):
  f.write(json.dumps(by[k],separators=(',',':'),ensure_ascii=True)+'\n')
print(out,len(by))
