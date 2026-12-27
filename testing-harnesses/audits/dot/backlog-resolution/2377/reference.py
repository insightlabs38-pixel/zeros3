import sys,pathlib,collections,bisect,random,json,hashlib
sys.path.insert(0,str(pathlib.Path(__file__).resolve().parent.parent/'2374'))
from reference import c,dc,vi,uv,lines,groups_for,fmt,blocks,sha
def run(raw,mode,target):
 ls=lines(raw);labels=list(groups_for(ls,mode));cats=sorted(set(labels));cm={x:i for i,x in enumerate(cats)};sym=c(fmt(cats));ar=[];offset=0;store=16+len(sym);full=hashlib.sha256()
 for a in blocks(ls,1048576):
  ids=[cm[x] for x in labels[offset:offset+len(a)]];offset+=len(a);uniq=sorted(set(ids));pres=c(b''.join(vi(x) for x in uniq))
  pp=[];starts=[0];presence=[];ptr=0
  for part in blocks(a,target):
   pp.append(c(b''.join(part)));n=len(part);presence.append(c(b''.join(vi(x) for x in sorted(set(ids[ptr:ptr+n])))));ptr+=n;starts.append(ptr)
  directory=c(b''.join(vi(len(p))+vi(starts[i+1]-starts[i])+vi(len(presence[i])) for i,p in enumerate(pp)))
  assert uv(dc(directory))[::3]==list(map(len,pp));assert uv(dc(directory))[1::3]==[starts[i+1]-starts[i] for i in range(len(pp))];assert uv(dc(directory))[2::3]==list(map(len,presence))
  rec=[x for p in pp for x in lines(dc(p))];assert rec==a;full.update(b''.join(rec));assert ptr==len(a)
  store+=24+len(pres)+len(directory)+sum(map(len,pp))+sum(map(len,presence));ar.append((a,ids,pp,starts,presence,pres,directory))
 assert full.hexdigest()==sha(raw)
 rng=random.Random(2374);cost=collections.Counter();nq=collections.Counter();proof=hashlib.sha256()
 for width in (8,64):
  for _ in range(128):
   start=rng.randrange(max(1,len(ls)-width+1));end=min(len(ls),start+width);cur=0;result=[];read=16+len(sym)
   for a,ids,pp,starts,presence,pres,d in ar:
    lo=max(0,start-cur);hi=min(len(a),end-cur);cur+=len(a)
    if lo>=hi:continue
    read+=24+len(pres)+len(d)
    for j in range(bisect.bisect_right(starts,lo)-1,bisect.bisect_left(starts,hi)):
     p=lines(dc(pp[j]));result.extend(p[max(0,lo-starts[j]):hi-starts[j]]);read+=len(pp[j])
   assert result==ls[start:end];proof.update(b''.join(result));k='window'+str(width);nq[k]+=1;cost[k]+=read
 for cat in rng.sample(range(len(cats)),min(64,len(cats))):
  result=[];read=16+len(sym)
  for a,ids,pp,starts,presence,pres,d in ar:
   read+=24+len(pres)
   if cat not in uv(dc(pres)):continue
   read+=len(d)
   for j,pr in enumerate(presence):
    read+=len(pr)
    if cat not in uv(dc(pr)):continue
    p=lines(dc(pp[j]));assert len(p)==starts[j+1]-starts[j];parsed=[cm[x] for x in groups_for(p,mode)];assert parsed==ids[starts[j]:starts[j+1]];result.extend(x for x,k in zip(p,parsed) if k==cat);read+=len(pp[j])
  assert result==[x for x,j in zip(ls,labels) if cm[j]==cat];proof.update(b''.join(result));nq['category']+=1;cost['category']+=read
 return dict(mode=mode,target=target,source_sha256=sha(raw),records=len(ls),stored=store,mean_read={k:round(v/nq[k],2) for k,v in cost.items()},queries=dict(nq),query_sha256=proof.hexdigest())
w=pathlib.Path(sys.argv[1]);p=pathlib.Path(sys.argv[2]);result=[]
for name,path,modes in [('django',w/'studies/2329/large-events.jsonl',['directory','extension','operation','commit']),('node',p/'e2e-output.txt',['metric']),('node64k',p/'e2e-64k-page-output.txt',['metric'])]:
 for mode in modes:
  for n in (16384,65536,262144):
   r=run(path.read_bytes(),mode,n);r['source']=name;result.append(r)
print(json.dumps(result,sort_keys=True,indent=2))
