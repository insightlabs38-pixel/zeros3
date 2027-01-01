from pathlib import Path
import itertools,math,struct,hashlib,json,sys
import numpy as np
def req(x,msg):
 if not x:raise ValueError(msg)
def query(root,lo,hi,gap):
 m=json.loads((root/'attributes.json').read_text());shape=m['dimensions'];block=m['blockSize'];rank=len(shape);out=np.zeros(tuple(z-a for a,z in zip(lo,hi)),dtype=np.uint8);encoded=reads=baseline=present=0;proxy=[0]*3;whole_proxy=[0]*3
 req(m['compression']['type']=='raw'and m['dataType']=='uint8','raw uint8')
 for g in itertools.product(*(range(lo[i]//block[i],(hi[i]-1)//block[i]+1)for i in range(rank))):
  p=root.joinpath(*map(str,g));start=[g[i]*block[i]for i in range(rank)];clip=[min(block[i],shape[i]-start[i])for i in range(rank)];a=[max(lo[i],start[i])-start[i]for i in range(rank)];z=[min(hi[i],start[i]+clip[i])-start[i]for i in range(rank)]
  if not p.exists():continue
  present+=1
  with p.open('rb',buffering=0)as f:
   size=p.stat().st_size;baseline+=size;head=f.read(4+4*rank);encoded+=len(head);reads+=1;req(struct.unpack_from('>HH',head)==(0,rank),'mode0');dims=struct.unpack_from('>'+('I'*rank),head,4);req(all(clip[i]<=dims[i]<=block[i]for i in range(rank)),'physical geometry');req(size==len(head)+math.prod(dims),'exact physical length')
   strides=[math.prod(dims[:i])for i in range(rank)];spans=[]
   for tail in itertools.product(*(range(a[i],z[i])for i in range(1,rank))):
    offset=len(head)+a[0]+sum(tail[i-1]*strides[i]for i in range(1,rank));end=offset+z[0]-a[0];spans.append((offset,end,tail))
   spans.sort();groups=[]
   for o,e,tail in spans:
    if groups and o-groups[-1][1]<=gap:groups[-1][1]=e;groups[-1][2].append((o,e,tail))
    else:groups.append([o,e,[(o,e,tail)]])
   coverage=[(0,len(head))]
   for o,e,sub in groups:
    f.seek(o);wire=f.read(e-o);req(len(wire)==e-o,'range');reads+=1;encoded+=len(wire);coverage.append((o,e))
    for ao,az,tail in sub:
     sl=(slice(start[0]+a[0]-lo[0],start[0]+z[0]-lo[0]),)+tuple(start[i]+tail[i-1]-lo[i]for i in range(1,rank));out[sl]=np.frombuffer(wire[ao-o:az-o],dtype=np.uint8)
   for i,unit in enumerate((4096,16384,65536)):
    touched=set(k for o,e in coverage for k in range(o//unit,(e-1)//unit+1));proxy[i]+=sum(min(unit,size-k*unit)for k in touched);whole_proxy[i]+=size
 return hashlib.sha256(out.tobytes()).hexdigest(),dict(bytes=encoded,reads=reads,baseline=baseline,whole_reads=present,unit_proxy=proxy,whole_proxy=whole_proxy)
def main():
 records=[];rows=json.load(open('studies/5261/out/producer.json'))
 for x in rows:
  root=Path('/tmp/zs-n5-images5261-restored')/x['label'];h,b=query(root,[0]*3,x['shape'],4096);req(h==x['whole_sha'],'whole identity');row=dict(label=x['label'],full=b,queries=[])
  for k,q in enumerate(x['queries']):
   arms=[]
   for gap in (0,16,64,256,1024,4096):
    h,r=query(root,q['lo'],q['hi'],gap);req(h==q['sha256'],'selected identity');arms.append(dict(gap=gap,**r))
   row['queries'].append(dict(profile=k%4,lo=q['lo'],hi=q['hi'],arms=arms))
  records.append(row)
 print(json.dumps(records,indent=2,sort_keys=True))
if __name__=='__main__':main()
