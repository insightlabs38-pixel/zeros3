import sys,pathlib,collections,bisect,json,random,hashlib
sys.path.insert(0,str(pathlib.Path(__file__).resolve().parent.parent/'2374'))
from reference import c,dc,vi,uv,lines,groups_for,fmt,blocks,sha
def run(raw,mode,target):
 ls=lines(raw);labels=list(groups_for(ls,mode));cats=sorted(set(labels));cm={x:i for i,x in enumerate(cats)};sym=c(fmt(cats));ar=[];off=0;stored=collections.Counter();big=0;allhash=hashlib.sha256()
 for a in blocks(ls,1048576):
  ids=[cm[x] for x in labels[off:off+len(a)]];off+=len(a);uniq=sorted(set(ids));ix={x:i for i,x in enumerate(uniq)}
  group=[[] for _ in uniq]
  for id,x in zip(ids,a):group[ix[id]].append(x)
  seq=c(b''.join(vi(ix[id]) for id in ids));pres=c(b''.join(vi(id) for id in uniq));counts=c(b''.join(vi(len(g)) for g in group))
  order=[x for g in group for x in g];pg=[c(b''.join(x)) for x in blocks(order,target)];pcount=[len(x) for x in blocks(order,target)]
  directory=c(b''.join(vi(len(z))+vi(n) for z,n in zip(pg,pcount)));base=c(b''.join(a));big=max(big,max(map(len,a)))
  stored.update(dict(mixed=len(seq)+len(pres)+len(counts)+len(directory)+sum(map(len,pg))+24,baseline=len(base)+len(pres)+24,sequence=len(seq),directory=len(counts)+len(directory)))
  d=uv(dc(directory));assert d[::2]==list(map(len,pg));assert d[1::2]==pcount
  gcount=uv(dc(counts));assert sum(gcount)==len(a)
  gstarts=[0]
  for n in gcount:gstarts.append(gstarts[-1]+n)
  pstarts=[0]
  for n in pcount:pstarts.append(pstarts[-1]+n)
  rebuilt=[x for z in pg for x in lines(dc(z))];assert rebuilt==order
  ranks=[]; seen=[0]*len(uniq)
  for i in uv(dc(seq)):ranks.append(gstarts[i]+seen[i]);seen[i]+=1
  orig=[rebuilt[i] for i in ranks];assert orig==a;allhash.update(b''.join(orig))
  ar.append((a,ids,uniq,pg,seq,pres,counts,directory,base,gstarts,pstarts,ranks))
 assert allhash.hexdigest()==sha(raw);assert off==len(ls)
 for k in ('mixed','baseline'):stored[k]+=len(sym)+16
 costs=collections.Counter();nq=collections.Counter();proof=hashlib.sha256()
 r=random.Random(2374)
 def fetch(pg,starts,indices):
  pages={bisect.bisect_right(starts,i)-1 for i in indices}
  ds={j:lines(dc(pg[j])) for j in pages}
  return [ds[(j:=bisect.bisect_right(starts,i)-1)][i-starts[j]] for i in indices],sum(len(pg[j]) for j in pages)
 for wid in (8,64):
  for _ in range(128):
   start=r.randrange(max(1,len(ls)-wid+1));end=min(len(ls),start+wid);cur=0;result=[];basecost=mixedcost=len(sym)+16
   for a,ids,uniq,pg,seq,pres,cnt,d,base,gs,ps,ranks in ar:
    lo=max(0,start-cur);hi=min(len(a),end-cur);cur+=len(a)
    if lo>=hi:continue
    part,read=fetch(pg,ps,ranks[lo:hi]);assert part==lines(dc(base))[lo:hi];result.extend(part)
    basecost+=24+len(pres)+len(base);mixedcost+=24+len(pres)+len(cnt)+len(d)+len(seq)+read
   assert result==ls[start:end];proof.update(b''.join(result));key='window'+str(wid);nq[key]+=1;costs[key+'_mixed']+=mixedcost;costs[key+'_baseline']+=basecost
 for cat in r.sample(range(len(cats)),min(64,len(cats))):
  result=[];basecost=mixedcost=len(sym)+16
  for a,ids,uniq,pg,seq,pres,cnt,d,base,gs,ps,ranks in ar:
   basecost+=24+len(pres);mixedcost+=24+len(pres)
   if cat not in uniq:continue
   i=uniq.index(cat);part,read=fetch(pg,ps,range(gs[i],gs[i+1]));assert part==[x for x,j in zip(lines(dc(base)),ids) if j==cat];result.extend(part);basecost+=len(base);mixedcost+=len(cnt)+len(d)+read
  assert result==[x for x,j in zip(ls,labels) if cm[j]==cat];proof.update(b''.join(result));nq['category']+=1;costs['category_mixed']+=mixedcost;costs['category_baseline']+=basecost
 return dict(mode=mode,target=target,source_sha256=sha(raw),records=len(ls),largest_record=big,stored=dict(stored),mean_read={k:round(v/nq[k.rsplit('_',1)[0]],2) for k,v in costs.items()},queries=dict(nq),query_sha256=proof.hexdigest())
w=pathlib.Path(sys.argv[1]);p=pathlib.Path(sys.argv[2]);result=[]
for name,path,modes in [('django',w/'studies/2329/large-events.jsonl',['directory','extension','operation','commit']),('node',p/'e2e-output.txt',['metric']),('node64k',p/'e2e-64k-page-output.txt',['metric'])]:
 for mode in modes:
  for size in (16384,65536,262144):
   record=run(path.read_bytes(),mode,size);record['source']=name;result.append(record)
print(json.dumps(result,sort_keys=True,indent=2))
