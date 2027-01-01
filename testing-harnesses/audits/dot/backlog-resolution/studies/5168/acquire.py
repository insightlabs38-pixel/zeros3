import concurrent.futures as cf,hashlib,json,math,os,pathlib,struct,sys,urllib.parse,urllib.request
out=pathlib.Path(sys.argv[1]);out.mkdir(parents=True,exist_ok=True)
datasets=[('wolt','Qdrant/wolt-food-clip-ViT-B-32-embeddings','f6c1e183dca61494abae1a83ae1f95576260053d',512),('title','Qdrant/arxiv-titles-instructorxl-embeddings','e68a591508e5b5971fff2c272bbd772cd6f6395b',768),('abstract','Qdrant/arxiv-abstracts-instructorxl-embeddings','194127cfaee10cb89fa869a19591e5c0f6592097',768)]
models=[('smol','HuggingFaceTB/SmolLM2-135M-Instruct','12fd25f77366fa6b3b4b768ec3050bf629380bac'),('minilm','sentence-transformers/all-MiniLM-L6-v2','1110a243fdf4706b3f48f1d95db1a4f5529b4d41')]
def sha(b):return hashlib.sha256(b).hexdigest()
def get(url,lim=4<<20):
 with urllib.request.urlopen(url,timeout=35) as r:
  b=r.read(lim+1);assert len(b)<=lim
 return b
def revision(ds):return json.loads(get('https://huggingface.co/api/datasets/'+ds)).get('sha')
def ds_fetch(p):
 label,ds,pin,dim=p;observed=revision(ds);results=[]
 if observed!=pin:raise RuntimeError('dataset revision changed '+str(observed))
 for off in [0,2000,10000]:
  u='https://datasets-server.huggingface.co/rows?'+urllib.parse.urlencode({'dataset':ds,'config':'default','split':'train','offset':off,'length':24})
  b=get(u);x=json.loads(b);typ=next(f['type'] for f in x['features'] if f['name']=='vector')
  r=[];ids=[]
  for v in x['rows']:
   vec=v['row']['vector'];assert isinstance(vec,list) and len(vec)==dim and all(isinstance(n,(float,int)) and math.isfinite(n) for n in vec)
   r.append(struct.pack('<'+str(dim)+'f',*vec));ids.append(v['row_idx'])
  assert len(r)==24 and ids==list(range(off,off+24))
  raw=b''.join(r);name=label+'-'+str(off)+'.f32';(out/name).write_bytes(raw)
  results.append(dict(kind='embedding',label=label,dataset=ds,revision=observed,url=u,offset=off,rows=len(r),dim=dim,dtype=typ,response_sha=sha(b),data_sha=sha(raw),path=name))
 assert revision(ds)==observed
 return results
def range_get(u,a,b):
 req=urllib.request.Request(u,headers={'Range':f'bytes={a}-{b}'})
 with urllib.request.urlopen(req,timeout=35) as r:
  assert r.status==206 and r.headers.get('Content-Range','').startswith(f'bytes {a}-{b}/'),(r.status,r.headers.get('Content-Range'))
  d=r.read(b-a+2);assert len(d)==b-a+1
 return d
def model_fetch(p):
 label,model,pin=p;u=f'https://huggingface.co/{model}/resolve/{pin}/model.safetensors'
 head=range_get(u,0,7);n=struct.unpack('<Q',head)[0];assert 0<n<1<<20
 hb=range_get(u,8,7+n);h=json.loads(hb);results=[]
 candidates=[(k,v) for k,v in h.items() if k!='__metadata__' and v['dtype'] in ['F32','F16','BF16'] and len(v['shape'])==2 and 64<=v['shape'][-1]<=4096 and v['shape'][0]>=8]
 assert len(candidates)>=2
 # two distinct matrix roles; not a whole model or learned embedding quality claim.
 for j,(key,v) in enumerate([candidates[0],candidates[len(candidates)//2]]):
  dtype=v['dtype'];dim=v['shape'][-1];w=4 if dtype=='F32' else 2;lo=8+n+v['data_offsets'][0];count=8*dim*w
  assert v['data_offsets'][1]-v['data_offsets'][0]==math.prod(v['shape'])*w and count<=v['data_offsets'][1]-v['data_offsets'][0]
  b=range_get(u,lo,lo+count-1)
  if dtype=='F32':raw=b
  elif dtype=='BF16':raw=b''.join(struct.pack('<I',x<<16) for x, in struct.iter_unpack('<H',b))
  else:raw=b''.join(struct.pack('<f',x) for x, in struct.iter_unpack('<e',b))
  assert all(math.isfinite(x) for x, in struct.iter_unpack('<f',raw))
  name=f'{label}-{j}.f32';(out/name).write_bytes(raw)
  results.append(dict(kind='parameter_matrix',label=label,model=model,revision=pin,url=u,tensor=key,dtype=dtype,shape=v['shape'],range=[lo,lo+count-1],rows=8,dim=dim,head_sha=sha(head+hb),original_sha=sha(b),data_sha=sha(raw),path=name))
 return results
def safe(f,x):
 try:return f(x)
 except Exception as e:return [dict(kind='acquisition_failure',label=x[0],type=type(e).__name__,reason=str(e)[:300])]
jobs=[(ds_fetch,p) for p in datasets]+[(model_fetch,p) for p in models]
with cf.ThreadPoolExecutor(max_workers=3) as pool:
 res=list(pool.map(lambda p:safe(*p),jobs))
rows=[r for a in res for r in a];(out/'manifest.json').write_text(json.dumps(rows,indent=2)+'\n')
for r in rows:print(json.dumps(r,sort_keys=True),flush=True)
