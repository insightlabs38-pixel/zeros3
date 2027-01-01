from pathlib import Path
import itertools,math,struct,json
from collections import defaultdict
def merge(spans,gap):
 out=[]
 for a,b in sorted(spans):
  if out and a-out[-1][1]<=gap:out[-1][1]=max(out[-1][1],b)
  else:out.append([a,b])
 return out
def metrics(spans,size):
 return (sum(b-a for a,b in spans),len(spans),*[sum(min(unit,size-k*unit)for k in {k for a,b in spans for k in range(a//unit,(b-1)//unit+1)})for unit in (4096,16384,65536)])
def blocks(root,lo,hi):
 m=json.loads((root/'attributes.json').read_text());shape=m['dimensions'];block=m['blockSize'];rank=len(shape)
 for g in itertools.product(*(range(lo[i]//block[i],(hi[i]-1)//block[i]+1)for i in range(rank))):
  path=root.joinpath(*map(str,g));start=[g[i]*block[i]for i in range(rank)];clip=[min(block[i],shape[i]-start[i])for i in range(rank)];a=[max(lo[i],start[i])-start[i]for i in range(rank)];z=[min(hi[i],start[i]+clip[i])-start[i]for i in range(rank)]
  if not path.exists():continue
  h=4+4*rank
  with path.open('rb')as f:head=f.read(h)
  assert struct.unpack_from('>HH',head)==(0,rank);dims=struct.unpack_from('>'+('I'*rank),head,4);size=path.stat().st_size;assert size==h+math.prod(dims)
  strides=[math.prod(dims[:i])for i in range(rank)];nom=[math.prod(block[:i])for i in range(rank)]
  stockspan=1+sum((z[i]-a[i]-1)*nom[i]for i in range(rank))
  spans=[]
  for tail in itertools.product(*(range(a[i],z[i])for i in range(1,rank))):
   off=h+a[0]+sum(tail[i-1]*strides[i]for i in range(1,rank));spans.append((off,off+z[0]-a[0]))
  bound=(min(x[0]for x in spans),max(x[1]for x in spans));stock=[(0,h),bound]if math.prod(block)>=65536 and stockspan<=math.prod(block)//4 else [(0,size)]
  yield size,stock,spans
def main():
 rows=json.load(open('studies/5261/out/producer.json'));groups=defaultdict(lambda:defaultdict(lambda:[0]*5));counts=defaultdict(lambda:defaultdict(int))
 for v in rows:
  root=Path('/tmp/zs-n5-images5261-restored')/v['label'];geom=int(v['label'].split('-')[-1])
  for q in v['queries']:
   for size,stock,spans in blocks(root,q['lo'],q['hi']):
    baseline=metrics(stock,size);arms={'stock':baseline}
    for gap in (0,16,64,256,1024,4096,16384):
     ranges=[(0,16)]+merge(spans,gap);arms[f'gap{gap}']=metrics(ranges,size)
    for penalty in (256,1024,4096,16384):
     choices=[(k,m)for k,m in arms.items()if k=='stock'or m[1]<=8]
     key,chosen=min(choices,key=lambda z:z[1][0]+penalty*z[1][1]);arms[f'auto{penalty}']=chosen;counts[geom][f'auto{penalty}:{key}']+=1
    for k,x in arms.items():
     total=groups[geom][k]
     for i,n in enumerate(x):total[i]+=n
 print(json.dumps(dict(metrics=groups,choices=counts),indent=2,sort_keys=True))
if __name__=='__main__':main()
