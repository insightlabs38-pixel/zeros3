import pathlib,json,subprocess,struct,hashlib,re
d=pathlib.Path(__file__).parent
sources=[
 ('TitanML/tiny-mixtral','40b934a7efa1bf6732ba19ed7a97956c201fd775'),
 ('katuni4ka/tiny-random-qwen3moe','9681751b81b74730686fbb71076b054f76d86210'),
 ('tiny-random/deepseek-v3.1','0cf9bd470b172f88a1f8fbb4fac99b7e938cf3b2'),
 ('tiny-random/qwen3-moe','10a349dcb488b10c27aa4a3c1dbefb74c41565c3'),
 ('trl-internal-testing/tiny-Qwen3MoeForCausalLM','c3314bf03b67c8e547516e9c5fda87c08a88d480'),
 ('yujiepan/deepseek-v3-tiny-random','cc35c93ec8328de7650c3d86a2a316d1d58cde02'),
]
for repo,rev in sources:
 label=repo.replace('/','_');url=f'https://huggingface.co/{repo}/resolve/{rev}/model.safetensors' 
 try:
  def get(a,b,out):
   head=out.with_suffix(out.suffix+'.headers')
   subprocess.run(['curl','-fsSL','--range',f'{a}-{b}','--max-filesize',str(b-a+1),'--max-time','30','-D',str(head),'-o',str(out),url],check=True,stdout=subprocess.DEVNULL)
   raw=out.read_bytes();matches=re.findall(r'(?im)^content-range:\s*bytes\s+(\d+)-(\d+)/(\d+)\s*$',head.read_text())
   assert len(raw)==b-a+1 and matches and tuple(map(int,matches[-1][:2]))==(a,b),'not exact range'
   return raw,int(matches[-1][2])
  raw,total=get(0,7,d/(label+'.prefix'));n=struct.unpack('<Q',raw)[0]
  if n>2*1024*1024:raise ValueError('header size')
  header,total2=get(8,7+n,d/(label+'.header.json'));assert total==total2
  tensors={k:v for k,v in json.loads(header).items() if k!='__metadata__'}
  counts={}
  for t in tensors.values():counts[t['dtype']]=counts.get(t['dtype'],0)+1
  print(json.dumps(dict(repo=repo,revision=rev,bytes=total,header=n,header_sha256=hashlib.sha256(header).hexdigest(),tensors=len(tensors),dtypes=counts,url=url)),flush=True)
 except Exception as e:print(json.dumps(dict(repo=repo,revision=rev,error=str(e))),flush=True)
