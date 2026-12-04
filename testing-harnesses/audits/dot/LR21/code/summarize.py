#!/usr/bin/env python3
"""Extract exact storage ledgers or paired native planning timings."""
from pathlib import Path
import re,sys
from statistics import median
VAR=('stock','full','overlap','balanced')
root=Path('raw')
def rows(file,kind):
 out={}
 for raw in file.read_text().splitlines():
  if (marker:=f'LR21{kind} ') not in raw:continue
  tail=raw.split(marker,1)[1]
  key=tail.split()[0] if '=' not in tail.split()[0] else 'meta'
  kvs=dict((k,int(v)) for k,v in re.findall(r'([a-zA-Z_][a-zA-Z_0-9]*)=(\d+)(?=\s|$)',tail))
  out[key]=kvs
 return out
if sys.argv[1]=='timing':
 series={}
 for f in sorted(root.glob('time-*.log')):
  if (m:=re.fullmatch(r'time-([a-z]+)-(\d+)-(stock|full|overlap|balanced).log',f.name)):
   a,i,v=m.groups()
   q=rows(f,'META'); series.setdefault(a,{}).setdefault(v,{})[i]=q['meta']['sumBuildNs']
 print('lane\tvariant\tpairs\tstock_median_put_ns\tcandidate_median_put_ns\tpaired_pct\tfaster_pairs')
 for a,variants in sorted(series.items()):
  if 'stock' not in variants:continue
  x=variants['stock']
  for v,y in sorted(variants.items()):
   js=sorted(x.keys()&y.keys())
   if v=='stock' or not js:continue
   print(a,v,len(js),median(x[j] for j in js),median(y[j] for j in js),round((median(y[j]/x[j] for j in js)-1)*100,2),sum(y[j]<x[j] for j in js),sep='\t')
else:
 mode=sys.argv[1]
 result=[]
 def get(x,k):return x[k] if k in x else '-'
 for variant in VAR:
  rp=root/f'{mode}-{variant}.log'
  if not rp.exists():continue
  sets,physical,meta=map(lambda k: rows(rp,k),('UNION','PHYS','META'))
  if not meta:continue
  for k,q in sets.items():
   a=physical.get(k,{});m=meta['meta']
   result.append((mode,variant,k,get(m,'revisions'),get(m,'rollovers'),get(m,'sumBuildNs'),get(m,'writtenUnionSectionB'),q['secB'],q['live_nodeB'],q.get('stale_targetB','-'),q['closureB'],q['rootMetaB'],get(a,'repChunkB'),get(a,'repMetaB'),get(a,'storeFileB'),get(a,'allocatedB')))
 print('lane\tvariant\tkeep\trevisions\trollovers\tput_ns\tobserved_unique_written_sectionB\tretained_sectionB\tlive_nodeB\tstale_targetB\tlogical_closureB\troot_metaB\tactual_rep_reach_chunkB\tactual_rep_metaB\tactual_total_fileB\tactual_allocatedB')
 for q in result:print(*q,sep='\t')
