import urllib.request as u,pathlib,sys,hashlib,json,re
d=pathlib.Path(sys.argv[1]);d.mkdir(exist_ok=True,parents=True);rows=[]
for model in ['Qwen/Qwen2.5-0.5B-Instruct-GGUF','bartowski/SmolLM2-135M-Instruct-GGUF','LiquidAI/LFM2-350M-GGUF','LiquidAI/LFM2.5-350M-GGUF']:
 try:
  with u.urlopen('https://huggingface.co/api/models/'+model,timeout=30) as r:meta=json.load(r)
  rev=meta['sha']; files=[x['rfilename'] for x in meta['siblings'] if x['rfilename'].lower().endswith('q4_k_m.gguf')]
  if not files: raise RuntimeError('no matching file')
  fn=files[0]; url=f'https://huggingface.co/{model}/resolve/{rev}/{fn}'
  n=12*1024*1024
  with u.urlopen(u.Request(url,headers={'Range':f'bytes=0-{n-1}'}),timeout=60) as r:
   cr=r.headers.get('Content-Range','')
   if r.status!=206 or not re.fullmatch(r'bytes 0-'+str(n-1)+r'/\d+',cr):raise RuntimeError(f'expected 206 exact prefix; HTTP {r.status} {cr}')
   total=int(cr.split('/')[-1]);out=r.read(n+1)
  if len(out)!=n or out[:4]!=b'GGUF':raise RuntimeError('wrong prefix')
  name=model.replace('/','_')+'.head';(d/name).write_bytes(out)
  rows.append(dict(model=model,revision=rev,file=fn,prefix=name,size=total,length=n,prefix_sha256=hashlib.sha256(out).hexdigest(),url=url,range=cr))
  print(rows[-1],flush=True)
 except Exception as e: print(model,type(e).__name__,str(e)[:180],flush=True)
(d/'manifest.json').write_text(json.dumps(rows,indent=2)+'\n')
