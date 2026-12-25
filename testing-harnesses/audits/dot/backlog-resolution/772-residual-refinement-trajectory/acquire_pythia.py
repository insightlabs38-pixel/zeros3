"""Acquire selected real public checkpoint bytes, strict HTTP ranges; no model execution."""
import urllib.request,struct,json,hashlib,pathlib,re,sys
out=pathlib.Path(sys.argv[1]);out.mkdir(exist_ok=True)
models=[
 ('early-a','0fa739a8417c3c7d2a98ed3b283cacec67fd61df','09883f904c4a50de85c682cdfa0434aaf34e62392fe883e58410d12d39b1ee88'),
 ('early-b','978373d6e469beb1131434e60a4c3cad051620a2','2797aae83a6f65521e58345929853ff176890161743afee9db3d030b72f7bb90'),
 ('late-a','332bbc7a79c2a63c0b0684b31014a6fde7af076e','2464013f1194b7d86d28753ec7fa0e194ead2ff5c3060c43406970c9024f221c'),
 ('late-b','a33d475131fdd6bb3060e90f9b1602c762e44a2a','7d08168bd1b04f4abb8209bbbfd6865783e49e5cee5a0976bad42dcb8a725305')]
keys=['gpt_neox.layers.0.attention.dense.weight','gpt_neox.layers.0.attention.query_key_value.weight','gpt_neox.layers.0.mlp.dense_h_to_4h.weight']
def get(url,a,b):
 req=urllib.request.Request(url,headers={'Range':f'bytes={a}-{b}','Accept-Encoding':'identity'})
 with urllib.request.urlopen(req,timeout=30) as r:
  h=r.headers.get('Content-Range','')
  if r.status!=206 or not re.fullmatch(fr'bytes {a}-{b}/281715176',h):raise ValueError(f'unexpected partial {r.status} {h}')
  d=r.read(b-a+2)
  if len(d)!=b-a+1:raise ValueError('range length')
  return d,h
manifest=[]
for prefix,rev,digest in models:
 url=f'https://huggingface.co/EleutherAI/pythia-70m/resolve/{rev}/model.safetensors'
 first,_=get(url,0,7);n=struct.unpack('<Q',first)[0];assert 0<n<=1<<20
 hdr,_=get(url,8,7+n);meta=json.loads(hdr);(out/f'{prefix}.header.json').write_bytes(hdr)
 selected={'__metadata__':{'format':'pt'}};parts=[];at=0
 for key in keys:
  v=meta[key];a,b=v['data_offsets'];assert v['dtype']=='F32' and 0<b-a<=8*1024*1024
  data,h=get(url,8+n+a,7+n+b);assert len(data)==b-a
  selected[key]={'dtype':v['dtype'],'shape':v['shape'],'data_offsets':[at,at+len(data)]};at+=len(data);parts.append(data)
  manifest.append({'prefix':prefix,'repo':'EleutherAI/pythia-70m','revision':rev,'url':url,'provider_declared_full_sha256_not_verified':digest,'tensor':key,'dtype':v['dtype'],'shape':v['shape'],'content_range':h,'sha256':hashlib.sha256(data).hexdigest(),'header_sha256':hashlib.sha256(hdr).hexdigest()})
  print(prefix,key,len(data),h,manifest[-1]['sha256'],flush=True)
 enc=json.dumps(selected,separators=(',',':')).encode();enc+=b' '*((-len(enc))%8)
 path=out/f'{prefix}-subset.safetensors'
 with path.open('wb') as f:
  f.write(struct.pack('<Q',len(enc)));f.write(enc)
  for data in parts:f.write(data)
 print(prefix,'subset',path.stat().st_size,hashlib.sha256(path.read_bytes()).hexdigest(),flush=True)
 (out/'manifest.json').write_text(json.dumps(manifest,indent=2))
