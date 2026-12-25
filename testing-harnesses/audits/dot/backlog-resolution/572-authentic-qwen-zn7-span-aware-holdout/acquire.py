"""Pinned provider byte-range acquisition for benign storage benchmarking."""
import urllib.request,struct,json,hashlib,pathlib,re,sys
out=pathlib.Path(sys.argv[1]);out.mkdir(exist_ok=True)
models=[('base','Qwen/Qwen2.5-0.5B','b937cc073b55e980e6f21d5f8b7a77818efcf0eb','88c142557820ccad55bb59756bfcfcf891de9cc6202816bd346445188a0ed342'),('instruct','Qwen/Qwen2.5-0.5B-Instruct','eaa56b503cc0a8a4d15de1dd8bd2a7e95a716be2','fdf756fa7fcbe7404d5c60e26bff1a0c8b8aa1f72ced49e7dd0210fe288fb7fe')]
keys=[f'model.layers.{i}.self_attn.q_proj.weight' for i in (0,11,23)]+['model.layers.11.mlp.down_proj.weight']
def get(url,a,b):
 req=urllib.request.Request(url,headers={'Range':f'bytes={a}-{b}','Accept-Encoding':'identity'})
 with urllib.request.urlopen(req,timeout=25) as r:
  h=r.headers.get('Content-Range','')
  if r.status!=206 or not re.fullmatch(fr'bytes {a}-{b}/\d+',h):raise ValueError(f'unexpected partial response {r.status} {h}')
  d=r.read(b-a+2)
  if len(d)!=b-a+1:raise ValueError('unexpected range length')
  return d,h
manifest=[]
for prefix,repo,rev,digest in models:
 url=f'https://huggingface.co/{repo}/resolve/{rev}/model.safetensors'
 first,_=get(url,0,7);n=struct.unpack('<Q',first)[0];assert 0<n<=1<<20
 header,h=get(url,8,7+n);meta=json.loads(header);(out/f'{prefix}.header.json').write_bytes(header)
 selected={"__metadata__":{"format":"pt"}};parts=[];at=0
 for key in keys:
  v=meta[key];a,b=v['data_offsets'];assert v['dtype']=='BF16' and 0<b-a<=12*1024*1024
  data,h=get(url,8+n+a,7+n+b);assert len(data)==b-a
  selected[key]={'dtype':v['dtype'],'shape':v['shape'],'data_offsets':[at,at+len(data)]};at+=len(data);parts.append(data)
  manifest.append({'repo':repo,'revision':rev,'url':url,'declared_full_sha256_not_verified':digest,'tensor':key,'dtype':v['dtype'],'shape':v['shape'],'original_tensor_offsets':v['data_offsets'],'content_range':h,'sha256':hashlib.sha256(data).hexdigest(),'header_sha256':hashlib.sha256(header).hexdigest()})
  print(prefix,key,len(data),h,manifest[-1]['sha256'],flush=True)
 assert 8*1024*1024<=at<=20*1024*1024
 encoded=json.dumps(selected,separators=(',',':')).encode();encoded+=b' '*((-len(encoded))%8)
 path=out/f'{prefix}-subset.safetensors'
 with path.open('wb') as f:
  f.write(struct.pack('<Q',len(encoded)));f.write(encoded)
  for data in parts:f.write(data)
 with path.open('rb') as f: print(prefix,'subset',path.stat().st_size,hashlib.file_digest(f,'sha256').hexdigest(),flush=True)
 (out/'manifest.json').write_text(json.dumps(manifest,indent=2))
