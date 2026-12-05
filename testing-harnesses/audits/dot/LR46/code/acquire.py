#!/usr/bin/env python3
"""Take bounded public Safetensors slices with checked 206 extent and revision."""
from pathlib import Path
import concurrent.futures,hashlib,json,re,struct,urllib.request,sys

sources = {
 'p1':('EleutherAI/pythia-14m','5b020995bfc7aee2931b0f35bd70cf7ee8b1db62'),
 'p2':('EleutherAI/pythia-14m','55c108a1bc50cc1c118276ac6c592725636531c7'),
 'p3':('EleutherAI/pythia-14m','b60dbd5b25fd86556d353656317f0f9bddd0116a'),
 'smb':('HuggingFaceTB/SmolLM2-135M','93efa2f097d58c2a74874c7e644dbc9b0cee75a2'),
 'smi':('HuggingFaceTB/SmolLM2-135M-Instruct','12fd25f77366fa6b3b4b768ec3050bf629380bac'),
}
names = {
 'p':[
  'gpt_neox.embed_in.weight','gpt_neox.layers.0.attention.query_key_value.weight',
  'gpt_neox.layers.0.mlp.dense_h_to_4h.weight','gpt_neox.layers.3.mlp.dense_4h_to_h.weight',
  'gpt_neox.layers.5.attention.query_key_value.weight','embed_out.weight',
 ],
 's':[
  'model.embed_tokens.weight','model.layers.0.self_attn.q_proj.weight',
  'model.layers.0.mlp.gate_proj.weight','model.layers.8.mlp.down_proj.weight',
  'model.layers.12.self_attn.o_proj.weight','model.layers.24.mlp.up_proj.weight',
 ],
}
widths={'F32':4,'F16':2,'BF16':2}
def h(b):return hashlib.sha256(b).hexdigest()
def run(label,out,header_only=False):
 repo,sha=sources[label]; total=None; budget=0
 def chunk(off, n):
  nonlocal total,budget
  if not 0<n<=512*1024 or off<0:raise ValueError('bad range')
  budget+=n
  if budget>8*1024*1024:raise ValueError('byte budget')
  span=f'{off}-{off+n-1}'
  req=urllib.request.Request(f'https://huggingface.co/{repo}/resolve/{sha}/model.safetensors?download=true&slice={span}',
   headers={'Range':f'bytes={span}','Accept-Encoding':'identity'})
  with urllib.request.urlopen(req, timeout=24) as res:
   m=re.fullmatch(r'bytes (\d+)-(\d+)/(\d+)',res.headers.get('Content-Range',''))
   if res.status!=206 or not m or tuple(map(int,m.groups()[:2]))!=(off,off+n-1):raise ValueError(f'{label} incorrect content range')
   size=int(m.group(3))
   if total is not None and size!=total: raise ValueError('source size changed')
   total=size
   data=res.read(n+1)
  if len(data)!=n:raise ValueError('range length mismatch')
  return data
 raw=chunk(0,8)
 size,=struct.unpack('<Q',raw)
 if not 0<size<=256*1024:raise ValueError('unsupported header size')
 full=chunk(8,size)
 meta=json.loads(full)
 (out/(label+'.header.json')).write_bytes(full)
 data=[]
 for i,key in enumerate(names[label[0]]):
  if key not in meta:
   print(label,key,'unavailable')
   continue
  row=meta[key]; dt=row['dtype']; nr,nc=row['shape']
  width=widths[dt]; pitch=width*nc
  a,b=row['data_offsets']; assert b-a==nr*pitch
  take=min(nr//2,(256*1024)//pitch)
  if not take:continue
  for cohort,start in [('fit',0),('holdout',nr//2)]:
   off=8+size+a+start*pitch
   item=dict(label=label,repository=repo,revision=sha,source_file_bytes=total,header_sha256=h(full),tensor=key,dtype=dt,rows=take,cols=nc,cohort=cohort,start_row=start,off=off,n=take*pitch)
   if not header_only:
    raw=chunk(off,take*pitch)
    f=f'{label}-{i}-{cohort}.bin'; (out/f).write_bytes(raw)
    item.update(sha256=h(raw),file=f)
   data.append(item)
 outpath=out/f'{label}.json'
 outpath.write_text(json.dumps(data,indent=2)+'\n')
 print(label,sha,total,len(data),budget)

if __name__=='__main__':
 out=Path(sys.argv[1]);out.mkdir(parents=True,exist_ok=True)
 with concurrent.futures.ThreadPoolExecutor(max_workers=4) as ex:
  list(ex.map(lambda label: run(label,out,'--headers-only' in sys.argv),sources))
