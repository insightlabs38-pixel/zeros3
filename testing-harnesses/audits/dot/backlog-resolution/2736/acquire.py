import concurrent.futures,hashlib,json,pathlib,re,struct,subprocess,sys
manifest=json.loads(pathlib.Path(sys.argv[1]).read_text())
root=pathlib.Path(sys.argv[2]);root.mkdir(parents=True,exist_ok=True)
def dig(p):return hashlib.sha256(p.read_bytes()).hexdigest()
def acquire(item):
 n=item['prefix']+'-'+item['tensor'].split('.')[-2]
 path=root/(n+'.bin');header=root/(n+'.headers')
 requested=item['content_range'].split()[1].split('/')[0]
 if not path.exists() or dig(path)!=item['sha256']:
  subprocess.run(['curl','-fLsS','--max-time','120','--retry','2','--range',requested,'-D',str(header),item['url'],'-o',str(path)],check=True)
  # Retain only exact range/status proof, not redirect credentials.
  lines=header.read_text(errors='replace').splitlines()
  actual=[x.split(':',1)[1].strip() for x in lines if x.lower().startswith('content-range:')]
  if not actual or actual[-1]!=item['content_range']:raise RuntimeError((n,actual))
  header.unlink()
 lo,hi=map(int,requested.split('-'))
 if path.stat().st_size!=hi-lo+1 or dig(path)!=item['sha256']:raise RuntimeError(n)
 return item,path
with concurrent.futures.ThreadPoolExecutor(max_workers=3) as ex:items=list(ex.map(acquire,manifest))
receipts=[]
for prefix in sorted({x['prefix'] for x in manifest}):
 part=[(x,p) for x,p in items if x['prefix']==prefix]
 for rev in [False,True]:
  header={};offset=0;payloads=[]
  for x,p in (list(reversed(part)) if rev else part):
   body=p.read_bytes();header[x['tensor']]={'dtype':x['dtype'],'shape':x['shape'],'data_offsets':[offset,offset+len(body)]};offset+=len(body);payloads.append(body)
  h=json.dumps(header,separators=(',',':')).encode();h+=b' '*((-len(h))%8)
  dst=root/(prefix+('-reverse' if rev else '')+'.safetensors')
  with dst.open('wb') as f:
   f.write(struct.pack('<Q',len(h)));f.write(h)
   for b in payloads:f.write(b)
  receipts.append({'file':dst.name,'sha256':dig(dst),'bytes':dst.stat().st_size,'reordered':rev,'tensor_sha256':{x['tensor']:x['sha256'] for x,p in part}})
(root/'receipts.json').write_text(json.dumps(receipts,indent=2)+'\n')
