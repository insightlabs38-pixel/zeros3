from pathlib import Path
import itertools,math,struct,hashlib,json,sys
import numpy as np
def require(v,msg):
 if not v:raise ValueError(msg)
def query(root,lo,hi,gap):
 m=json.loads((root/'attributes.json').read_text());shape=m['dimensions'];block=m['blockSize'];rank=len(shape);out=np.zeros(tuple(z-a for a,z in zip(lo,hi)),dtype='<u2');encoded=reads=present=0
 require(m['compression']['type']=='raw'and m['dataType']=='uint16','raw uint16')
 for g in itertools.product(*(range(lo[i]//block[i],(hi[i]-1)//block[i]+1)for i in range(rank))):
  p=root.joinpath(*map(str,g));start=[g[i]*block[i]for i in range(rank)];clip=[min(block[i],shape[i]-start[i])for i in range(rank)];a=[max(lo[i],start[i])-start[i]for i in range(rank)];z=[min(hi[i],start[i]+clip[i])-start[i]for i in range(rank)]
  if not p.exists():continue
  present+=1
  with p.open('rb',buffering=0)as f:
   head=f.read(4+4*rank);encoded+=len(head);reads+=1;require(struct.unpack_from('>HH',head)==(0,rank),'mode0');dims=struct.unpack_from('>'+('I'*rank),head,4);require(all(clip[i]<=dims[i]<=block[i]for i in range(rank)),'physical geometry');require(p.stat().st_size==len(head)+math.prod(dims)*2,'exact physical length')
   strides=[math.prod(dims[:i])for i in range(rank)];spans=[]
   for tail in itertools.product(*(range(a[i],z[i])for i in range(1,rank))):
    offset=len(head)+2*(a[0]+sum(tail[i-1]*strides[i]for i in range(1,rank)));end=offset+2*(z[0]-a[0]);spans.append((offset,end,tail))
   spans.sort();groups=[]
   for o,e,tail in spans:
    if groups and o-groups[-1][1]<=gap:groups[-1][1]=e;groups[-1][2].append((o,e,tail))
    else:groups.append([o,e,[(o,e,tail)]])
   for o,e,sub in groups:
    f.seek(o);wire=f.read(e-o);require(len(wire)==e-o,'range');reads+=1;encoded+=len(wire)
    for ao,az,tail in sub:
     sl=(slice(start[0]+a[0]-lo[0],start[0]+z[0]-lo[0]),)+tuple(start[i]+tail[i-1]-lo[i]for i in range(1,rank));out[sl]=np.frombuffer(wire[ao-o:az-o],dtype='>u2')
 return hashlib.sha256(out.tobytes()).hexdigest(),encoded,reads,present
def main():
 records=[];tes=json.load(open('studies/5254/out/reference.json'));java=json.load(open('studies/5255/out/reference.json'))
 cases=[(x,Path('/tmp/zs-n5-5254-restored')/x['label'],False)for x in tes if x['label'].startswith('raw')]+[(x,Path('/tmp/zs-n5java5255-restored')/x['kind']/'data',True)for x in java if x['kind']=='raw']
 for x,root,j in cases:
  label=x.get('label','java/raw');row=dict(label=label,queries=[]);m=json.loads((root/'attributes.json').read_text());whole=x.get('whole_sha',x.get('logical_sha'))
  h,b,r,p=query(root,[0]*len(m['dimensions']),m['dimensions'],4096);require(h==whole,'full identity')
  for q in x['queries']:
   baseline=q['bytes']if j else q['logical_chunk_bytes']; arms=[]
   for gap in (0,16,64,256,1024,4096):
    h,b,r,p=query(root,q['lo'],q['hi'],gap);require(h==q['sha256'],'selected identity');arms.append(dict(gap=gap,bytes=b,reads=r,present=p))
   row['queries'].append(dict(lo=q['lo'],hi=q['hi'],baseline=baseline,arms=arms))
  records.append(row)
 print(json.dumps(records,indent=2,sort_keys=True))
if __name__=='__main__':main()
