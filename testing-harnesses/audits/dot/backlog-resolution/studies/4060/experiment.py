import pathlib,sys,json,math,random,statistics,importlib.util,contextlib,io
base=pathlib.Path(__file__).resolve().parent.parent
spec=importlib.util.spec_from_file_location('compact4058',base/'4058/experiment.py');m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m);j=m.j

def literal_spans(recipe):
 n,p=m.uv(recipe,0);off=0;sp=[]
 for _ in range(n):
  lit,p=m.uv(recipe,p);match,p=m.uv(recipe,p);_,p=m.uv(recipe,p)
  if lit:sp.append((off,off+lit))
  off+=lit+match
 assert p==len(recipe);return sp,off

def merged(spans,gap):
 if not spans:return []
 out=[spans[0]]
 for a,b in spans[1:]:
  x,y=out[-1]
  if a-y<=gap:out[-1]=(x,b)
  else:out.append((a,b))
 return out

def read_cost(blocks,lo,hi,gap):
 consumed=lo;logical=calls=0;selected=0
 for b in blocks:
  off,end,original,plain,recipe,sp=b
  if off>=hi:break
  if end<=lo:continue
  a=max(lo,off);z=min(hi,end)
  if a>consumed:logical+=a-consumed;calls+=1
  if original:
   begin=max(a,off+3)
   if z>begin:logical+=z-begin;calls+=1
   if a<off+3:logical+=min(z,off+3)-a;calls+=1
  else:
   intervals=[(0,len(plain))]if gap is None else merged(sp,gap)
   logical+=len(recipe)+sum(z-a for a,z in intervals);calls+=1+len(intervals);selected+=1
  consumed=z
 if consumed<hi:logical+=hi-consumed;calls+=1
 return logical,calls,selected

def main(root,jar):
 root=pathlib.Path(root);buf=io.StringIO()
 with contextlib.redirect_stdout(buf):m.x.main(root,pathlib.Path(jar),True,True)
 receipt=json.loads(buf.getvalue());assert receipt==json.load(open(base/'4051/out/witness-full.json'));result=[]
 for f in receipt['files']:
  path=root/f['file'];b=path.read_bytes();assert j.m.sha(b)==f['sha'];info=j.inspect(path);blocks=[]
  for st in info['stripes']:
   for k,col,off,n,*_ in st['streams']:
    if k!=1 or col==0 or n==0:continue
    pos=off;end=off+n
    while pos<end:
     h=int.from_bytes(b[pos:pos+3],'little');ln=h>>1;z=pos+3+ln;assert z<=end
     if h&1:plain=b[pos+3:z];recipe=b'';sp=[]
     else:
      plain,_,_=m.cpp.decode(b[pos:z],4,info['compressionBlock']);recipe=m.seq_recipe(b[pos+3:z],plain);assert m.replay_recipe(recipe,plain)==b[pos+3:z];sp,count=literal_spans(recipe);assert count==len(plain)
     blocks.append((pos,z,bool(h&1),plain,recipe,sp));pos=z
  blocks.sort();assert all(a[1]<=c[0]for a,c in zip(blocks,blocks[1:]));rng=random.Random(4060);arms=[]
  for size in (4096,65536):
   size=min(size,len(b));starts=[0,len(b)-size]+[rng.randrange(len(b)-size+1)for _ in range(254)]
   for gap in (0,32,256,4096,None):
    vals=[read_cost(blocks,lo,lo+size,gap)for lo in starts];logical=[v[0]for v in vals];calls=[v[1]for v in vals];arms.append({'requestBytes':size,'gap':gap,'sampleCount':len(vals),'logicalMean':round(statistics.mean(logical),2),'logicalP95':sorted(logical)[int(len(vals)*.95)-1],'callsMean':round(statistics.mean(calls),2),'callsP95':sorted(calls)[int(len(vals)*.95)-1],'compressedBlockVisits':sum(v[2]for v in vals)})
  result.append({'file':path.name,'bytes':len(b),'sourceSHA':f['sha'],'indexedBlocks':len(blocks),'indexGeometryModelBytes':len(blocks)*72,'arms':arms})
 print(json.dumps({'files':result,'note':'logical known-index read model, excludes directory lookup and actual CAS physical I/O; exact encoded block reconstruction independently verified'},sort_keys=True,separators=(',',':')))
if __name__=='__main__':main(sys.argv[1],sys.argv[2])
