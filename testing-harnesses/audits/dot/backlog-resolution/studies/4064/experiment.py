import pathlib,sys,json,random,statistics,bisect,importlib.util,contextlib,io
base=pathlib.Path(__file__).resolve().parent.parent
spec=importlib.util.spec_from_file_location('partial4061',base/'4061/experiment.py');x=importlib.util.module_from_spec(spec);spec.loader.exec_module(x);m=x.m;j=x.j
GAPS=(0,32,256,4096)

def selected(block,start,end):
 off,z,original,plain,recipe,segments,ends=block;lo=start-off;hi=end-off;out=bytearray();sp=[];header=(int((z-off-3)*2)+int(original)).to_bytes(3,'little')
 if lo<3:out.extend(header[lo:min(hi,3)])
 if original:
  l=max(lo,3)-3;r=hi-3
  if r>l:out.extend(plain[l:r]);sp=[(l,r)]
  return bytes(out),[(len(out),int(bool(sp))+int(lo<3))]*4
 for a,b,kind,v in segments[bisect.bisect_right(ends,lo):]:
  if a>=hi:break
  l=max(a,lo);r=min(b,hi)
  if l>=r:continue
  if kind=='meta':out.extend(v[l-a:r-a])
  else:q=v+l-a;s=v+r-a;out.extend(plain[q:s]);sp.append((q,s))
 costs=[]
 for gap in GAPS:
  merged=x.x.merged(sp,gap);costs.append((len(recipe)+sum(b-a for a,b in merged),1+len(merged)))
 return bytes(out),costs

def multi(raw,blocks,ends,lo,hi):
 result=bytearray();pos=lo;logical=[0]*4;calls=[0]*4
 for b in blocks[bisect.bisect_right(ends,lo):]:
  off,z,*_=b
  if off>=hi:break
  a=max(lo,off);e=min(hi,z)
  if a>pos:
   result.extend(raw[pos:a]);logical=[v+a-pos for v in logical];calls=[v+1 for v in calls]
  got,costs=selected(b,a,e);assert got==raw[a:e];result.extend(got)
  for i,(nb,nc)in enumerate(costs):logical[i]+=nb;calls[i]+=nc
  pos=e
 if pos<hi:result.extend(raw[pos:hi]);logical=[v+hi-pos for v in logical];calls=[v+1 for v in calls]
 assert bytes(result)==raw[lo:hi];return tuple(zip(logical,calls))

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
     else:plain,_,_=m.cpp.decode(raw[p:z],4,info['compressionBlock']);recipe=m.seq_recipe(raw[p+3:z],plain);seg,nbytes=x.encoded_segments(recipe,plain);assert nbytes==z-p and m.replay_recipe(recipe,plain)==raw[p+3:z]
     blocks.append((p,z,bool(h&1),plain,recipe,seg,[q[1]for q in seg]));p=z
  blocks.sort();ends=[b[1]for b in blocks];rng=random.Random(4060);arms=[]
  for size in (4096,65536):
   size=min(size,len(raw));starts=[0,len(raw)-size]+[rng.randrange(len(raw)-size+1)for _ in range(254)];vals=[multi(raw,blocks,ends,lo,lo+size)for lo in starts]
   for i,gap in enumerate(GAPS):
    logical=[v[i][0]for v in vals];calls=[v[i][1]for v in vals];arms.append({'requestBytes':size,'gap':gap,'sampleCount':len(vals),'logicalMean':round(statistics.mean(logical),2),'logicalP95':sorted(logical)[int(len(vals)*.95)-1],'callsMean':round(statistics.mean(calls),2),'callsP95':sorted(calls)[int(len(vals)*.95)-1]})
  out.append({'file':path.name,'sourceSHA':f['sha'],'bytes':len(raw),'arms':arms})
 print(json.dumps({'files':out,'note':'exact selected encoded bytes model; immutable recipe plus normalized content trust required, not full-block proof or physical I/O'},sort_keys=True,separators=(',',':')))
if __name__=='__main__':main(sys.argv[1],sys.argv[2])
