"""Pinned public read-only safetensors slices; never download entire checkpoints."""
import urllib.request,struct,json,hashlib,pathlib,re,sys
out=pathlib.Path(sys.argv[1]);out.mkdir(exist_ok=True)
models=[
 ('qwen','liodon-ai/Qwen2.5-0.5B-Instruct-FP8','0a4f09a7b5c0b06f18bd2c9091a722b3187eb0fd'),
 ('nanbeige','Nanbeige/Nanbeige4.3-3B-FP8','e50f616464e7c45b0062ecc9810ed7fa111c8b19'),
 ('smol','JustJaro/SmolLM-135M-FP8-Dynamic-Test','c5d5cbcc1d9b170b825fd43ea79796486f348712')]
def get(url,a,b):
 req=urllib.request.Request(url,headers={'Range':f'bytes={a}-{b}','Accept-Encoding':'identity'})
 with urllib.request.urlopen(req,timeout=20) as r:
  h=r.headers.get('Content-Range','')
  if r.status!=206 or not re.fullmatch(fr'bytes {a}-{b}/\d+',h):
   raise ValueError(f'unexpected partial response {r.status} {h}')
  d=r.read(b-a+2)
  if len(d)!=b-a+1:raise ValueError('unexpected range length')
  return d,h
manifest=[]
for prefix,repo,sha in models:
 url=f'https://huggingface.co/{repo}/resolve/{sha}/model.safetensors'
 try:
  first,h=get(url,0,7);n=struct.unpack('<Q',first)[0]
  if not 0<n<=4*1024*1024:raise ValueError('header outside experiment bound')
  header,h=get(url,8,7+n);meta=json.loads(header);(out/f'{prefix}.header.json').write_bytes(header)
  candidates=[]
  for name,v in meta.items():
   if name=='__metadata__' or v.get('dtype') not in ('F8_E4M3','F8_E5M2','F8_E8M0','F8_E4M3FNUZ','F8_E5M2FNUZ'):continue
   a,b=v['data_offsets'];length=b-a
   if length>=65536:candidates.append((name,v,a,b))
  candidates.sort()
  if len(candidates)<3:raise ValueError('fewer than three real FP8 tensor candidates')
  # Fixed evenly spaced selection across lexicographic weights, first/center/end
  # disjoint 64KiB slices from three tensors when available.
  selected=[candidates[i*(len(candidates)-1)//2] for i in range(3)]
  for i,(name,v,a,b) in enumerate(selected):
   length=b-a;offset=[0,max(0,(length-65536)//2),length-65536][i];start=8+n+a+offset
   d,h=get(url,start,start+65535)
   f=f'{prefix}-{i}.bin';(out/f).write_bytes(d)
   manifest.append(dict(model=repo,revision=sha,url=url,tensor=name,dtype=v['dtype'],shape=v['shape'],tensor_offsets=v['data_offsets'],sample_offset=offset,content_range=h,sha256=hashlib.sha256(d).hexdigest(),file=f,header_sha256=hashlib.sha256(header).hexdigest()))
  print(prefix,'actual samples',len(selected),flush=True)
 except Exception as e:
  print(prefix,'unavailable',type(e).__name__,str(e)[:200],flush=True)
(out/'manifest.json').write_text(json.dumps(manifest,indent=2))
