import pathlib,sys,json,random,statistics,importlib.util,contextlib,io
base=pathlib.Path(__file__).resolve().parent.parent
spec=importlib.util.spec_from_file_location('ranges4060',base/'4060/experiment.py');x=importlib.util.module_from_spec(spec);spec.loader.exec_module(x);m=x.m;j=x.j

def encoded_segments(recipe,plain):
 n,p=m.uv(recipe,0);q=0;off=3;segments=[]
 for i in range(n):
  lit,p=m.uv(recipe,p);match,p=m.uv(recipe,p);distance,p=m.uv(recipe,p)
  lo=min(match-4,15)if match else distance;prefix=bytes([min(lit,15)<<4|lo])+(m.ext(lit-15)if lit>=15 else b'');segments.append((off,off+len(prefix),'meta',prefix));off+=len(prefix)
  if lit:segments.append((off,off+lit,'plain',q));off+=lit;q+=lit
  if match:
   suffix=distance.to_bytes(2,'little')+(m.ext(match-19)if match>=19 else b'');segments.append((off,off+len(suffix),'meta',suffix));off+=len(suffix);q+=match
 assert p==len(recipe)and q==len(plain);return segments,off

def partial(block,a,z,gap):
 start,end,original,plain,recipe,segments=block;lo=a-start;hi=z-start;out=bytearray();sp=[]
 header=(int((end-start-3)*2)+int(original)).to_bytes(3,'little')
 if lo<3:out.extend(header[lo:min(hi,3)])
 if original:
  l=max(lo,3)-3;r=hi-3
  if r>l:out.extend(plain[l:r]);sp=[(l,r)]
  return bytes(out),len(out),int(bool(sp))+int(lo<3)
 for a0,z0,kind,v in segments:
  a1=max(a0,lo);z1=min(z0,hi)
  if a1>=z1:continue
  if kind=='meta':out.extend(v[a1-a0:z1-a0])
  else:
   l=v+a1-a0;r=v+z1-a0;out.extend(plain[l:r]);sp.append((l,r))
 spans=x.merged(sp,gap);return bytes(out),len(recipe)+sum(r-l for l,r in spans),1+len(spans)

def query(raw,blocks,lo,hi,gap):
 out=bytearray();p=lo;logical=calls=0
 for b in blocks:
  off,end,*_=b
  if off>=hi:break
  if end<=lo:continue
  a=max(lo,off);z=min(hi,end)
  if a>p:out.extend(raw[p:a]);logical+=a-p;calls+=1
  got,nb,nc=partial(b,a,z,gap);assert got==raw[a:z];out.extend(got);logical+=nb;calls+=nc;p=z
 if p<hi:out.extend(raw[p:hi]);logical+=hi-p;calls+=1
 assert bytes(out)==raw[lo:hi];return logical,calls

def main(root,jar):
 root=pathlib.Path(root);buf=io.StringIO()
 with contextlib.redirect_stdout(buf):m.x.main(root,pathlib.Path(jar),True,True)
 receipt=json.loads(buf.getvalue());assert receipt==json.load(open(base/'4051/out/witness-full.json'));out=[]
 for f in receipt['files']:
  path=root/f['file'];raw=path.read_bytes();assert j.m.sha(raw)==f['sha'];info=j.inspect(path);blocks=[]
  for st in info['stripes']:
   for k,c,off,n,*_ in st['streams']:
    if k!=1 or c==0 or n==0:continue
    p=off;end=off+n
    while p<end:
     h=int.from_bytes(raw[p:p+3],'little');ln=h>>1;z=p+3+ln;assert z<=end
     if h&1:plain=raw[p+3:z];recipe=b'';seg=[]
     else:plain,_,_=m.cpp.decode(raw[p:z],4,info['compressionBlock']);recipe=m.seq_recipe(raw[p+3:z],plain);seg,nbytes=encoded_segments(recipe,plain);assert nbytes==z-p and m.replay_recipe(recipe,plain)==raw[p+3:z]
     blocks.append((p,z,bool(h&1),plain,recipe,seg));p=z
  blocks.sort();rng=random.Random(4060);arms=[]
  for size in (4096,65536):
   size=min(size,len(raw));starts=[0,len(raw)-size]+[rng.randrange(len(raw)-size+1)for _ in range(254)]
   for gap in (0,32,256,4096):
    vals=[query(raw,blocks,lo,lo+size,gap)for lo in starts];logical=[v[0]for v in vals];calls=[v[1]for v in vals];arms.append({'requestBytes':size,'gap':gap,'sampleCount':len(vals),'logicalMean':round(statistics.mean(logical),2),'logicalP95':sorted(logical)[int(len(vals)*.95)-1],'callsMean':round(statistics.mean(calls),2),'callsP95':sorted(calls)[int(len(vals)*.95)-1]})
  out.append({'file':path.name,'sourceSHA':f['sha'],'bytes':len(raw),'arms':arms})
 print(json.dumps({'files':out,'note':'exact selected encoded bytes model; immutable recipe plus normalized content trust required, not full-block proof or physical I/O'},sort_keys=True,separators=(',',':')))
if __name__=='__main__':main(sys.argv[1],sys.argv[2])
