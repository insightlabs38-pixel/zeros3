import hashlib,struct,json,pathlib,math,sys
from collections import Counter
def sha(b):return hashlib.sha256(b).hexdigest()
def coalesce(ranges,gap=0,maxspan=1<<60):
 out=[]
 for a,b in sorted(set(ranges)):
  if out and a<=out[-1][1]+gap and max(b,out[-1][1])-out[-1][0]<=maxspan:
   out[-1]=(out[-1][0],max(b,out[-1][1]))
  elif out and a<out[-1][1]:
   # Exact overlapping intervals are never requested twice just due to size cap.
   last=out[-1][1];out.append((last,b)) if b>last else None
  else:out.append((a,b))
 return out
def amount(r):return sum(b-a for a,b in r)
def available(blob,fetched,request):
 a,b=request;parts=[];at=a
 for x,y in fetched:
  if y<=at:continue
  if x>at:break
  end=min(b,y);parts.append(blob[at:end]);at=end
  if at==b:break
 return at==b and sha(b''.join(parts))==sha(blob[a:b])
def delay(req,n,bw,rtt,parallel):
 return max(n/bw,math.ceil(req/parallel)*rtt)
for p in sorted(pathlib.Path(sys.argv[1]).glob('*.safetensors')):
 raw=p.read_bytes();h=struct.unpack('<Q',raw[:8])[0];header=json.loads(raw[8:8+h]);start=8+h
 ts=[(k,v) for k,v in header.items() if k!='__metadata__']
 print(p.name,'bytes',len(raw),'tensors',len(ts),'header',start,'sha',sha(raw))
 assert max(v['data_offsets'][1] for _,v in ts)==len(raw)-start
 for tp in (4,8,16):
  rank=[[(0,start)] for _ in range(tp)]
  shared=0
  for k,v in ts:
   a,b=v['data_offsets'];a+=start;b+=start
   shape=v['shape'];span=b-a
   if shape and shape[0]%tp==0 and span>=65536 and span%tp==0:
    step=span//tp
    for i in range(tp):rank[i].append((a+i*step,a+(i+1)*step))
   else:
    shared+=span
    for rr in rank:rr.append((a,b))
  for dp in (1,4):
   naive_req=sum(map(len,rank))*dp;naive_n=sum(map(amount,rank))*dp
   global_exact=coalesce([r for x in rank for r in x],0,1<<60)
   assert amount(global_exact)==len(raw) # model evaluation requests all actual weights.
   for gap in (0,8192,65536):
    per=[coalesce(r,gap,1<<20) for r in rank]
    merged_req=sum(map(len,per))*dp;merged_n=sum(map(amount,per))*dp
    assert all(available(raw,f,q) for f,rr in zip(per,rank) for q in rr)
    # shared prefetch may use bounded 1MiB network ranges and a model-local verified cache
    shared_fetch=[]
    for a,b in global_exact:
     for off in range(a,b,1<<20):shared_fetch.append((off,min(off+(1<<20),b)))
    assert all(available(raw,shared_fetch,q) for rr in rank for q in rr)
    bound=[]
    for rtt in (.001,.010,.040):
     for bw in (100e6,1e9):
      x=delay(naive_req,naive_n,bw,rtt,16)
      y=delay(merged_req,merged_n,bw,rtt,16)
      z=delay(len(shared_fetch),amount(shared_fetch),bw,rtt,16)
      bound.append((rtt,bw,round(x,4),round(y,4),round(z,4),round(max(0,z-1),4)))
    print('tp',tp,'dp',dp,'gap',gap,'shared_per_rank',shared,'naive',naive_req,naive_n,'merged',merged_req,merged_n,'prefetch',len(shared_fetch),amount(shared_fetch),'modeled RTT/bw/naive/merged/shared/slack1',bound)
