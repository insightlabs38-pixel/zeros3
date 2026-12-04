from pathlib import Path
from collections import defaultdict
from statistics import median
import csv,re,sys
phase=sys.argv[1]
heads={
'CORPUS':'family rows portable_json_bytes whole_gzip_bytes native_page_count root_bytes portable_sha',
'READ':'family rows arm rep logical_bytes rounded_B open_keys_bytes query_body_bytes query_reads query_ns full_ns full_body_bytes',
'DISK':'rows arm rep logical_bytes physical_bytes query_body_bytes query_reads query_ns',
'EPOCH':'family scenario rows page_count_a page_count_b shared_pages union_pages logical_native physical_native logical_zip physical_zip logical_packed physical_packed',
'OPEN':'rows arm bytes ns',
'RESTORE':'rows restored portable_sha',
'REUSE':'family local arm rep query_ns body_bytes body_reads resident_cache_B hits'}
rows={k:[] for k in heads}
for file in sys.argv[2:]:
 txt=Path(file).read_text()
 assert '\nPASS\n' in txt,file
 for s in txt.splitlines():
  m=re.search(r'\b(CORPUS|READ|DISK|EPOCH|OPEN|RESTORE|REUSE),(.*)$',s)
  if m:
   r=m[2].split(',')
   idx=m[1]
   assert len(r)==len(heads[idx].split()),(idx,s)
   rows[idx].append(r)
for name,d in rows.items():
 if not d:continue
 with Path(f'{phase}-{name.lower()}.tsv').open('w') as fp:
  w=csv.writer(fp,delimiter='\t',lineterminator='\n')
  w.writerow(heads[name].split())
  w.writerows(d)
def pair_group(kind, prefix, root='native'):
 groups=defaultdict(dict)
 for fields in rows[kind]:
   f=tuple(fields[:prefix])
   arm,rep,*numbers=fields[prefix:]
   groups[f,arm][rep]=list(map(int,numbers))
 return groups
def ratio(n,d):
 return None if d==0 else 100*(n/d-1)
def summarize(kind,prefix, vals):
 data=pair_group(kind,prefix)
 if not data:return
 with Path(f'{phase}-{kind.lower()}-summary.tsv').open('w') as fp:
  w=csv.writer(fp,delimiter='\t',lineterminator='\n')
  w.writerow([*heads[kind].split()[:prefix],'arm','paired_n',*[f'{name}_median' for name,i in vals],*[f'{name}_paired_delta_pct' for name,i in vals]])
  for (key,arm),cases in sorted(data.items()):
   base=data[key,'native' if kind!='REUSE' else 'raw']
   ids=sorted(cases)
   assert set(ids)==set(base)
   assert len(ids)==(3 if phase=='screen' and kind=='READ' else 5)
   out=[median(cases[i][k] for i in ids) for _,k in vals]
   comparison=[[ratio(cases[i][k],base[i][k]) for i in ids] for _,k in vals]
   w.writerow([*key,arm,len(ids),*out,*[round(median(v for v in vs if v is not None),2) if any(v is not None for v in vs) else 'NA' for vs in comparison]])
summarize('READ',2,[('logical_B',0),('rounded_B',1),('query_body_B',3),('query_ns',5),('full_ns',6)])
summarize('DISK',1,[('logical_B',0),('physical_B',1),('query_body_B',2),('query_ns',4)])
summarize('REUSE',2,[('query_ns',0),('read_B',1),('cache_B',3),('hits',4)])
