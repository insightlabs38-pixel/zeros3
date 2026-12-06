from pathlib import Path
from collections import defaultdict
from statistics import median
import sys
r=defaultdict(list)
fields='budget requests full sampled_peak held entries hits first misses admits evictions compiles compile_ns admit_decodes admit_decode_ns alt p50_ns p95_ns p99_ns late_p95_ns cold_decodes cold_decode_ns prefetch_decodes prefetch_decode_ns waits max_rss_kib request_cpu_us'.split()
for f in sorted(Path(sys.argv[1]).glob('*.log')):
 s=f.read_text()
 assert '\nPASS\n' in s, (f,s[-400:])
 per={}
 for line in s.splitlines():
  if 'served66' not in line:continue
  mode,g,p,*v,h=line.split('served66',1)[1].replace('\\t','\t').lstrip('\t').split('\t')
  assert len(v)==len(fields),(f,v)
  meter=dict(zip(fields,map(int,v)))
  assert mode not in per
  per[mode]=(g,p,meter)
 assert {'stock','aa','packed','flat','direct-lite','guard-direct'}==set(per),f
 base=per['stock'][2]
 for mode,(g,p,m) in per.items():
  x=m.copy()
  for k in ('request_cpu_us','p95_ns','late_p95_ns','compile_ns'):
   x[k+'_ratio']=m[k]/max(1,base[k])
  x['hits_delta']=m['hits']-base['hits']
  x['charged_delta']=m['held']-base['held']
  x['decode_work_ms']=(m['admit_decode_ns']+m['prefetch_decode_ns']+m['cold_decode_ns'])/1e6
  r[g,p,m['budget'],mode].append(x)
cols='requests hits hits_delta evictions compiles compile_ns admit_decodes cold_decodes prefetch_decodes decode_work_ms sampled_peak held charged_delta request_cpu_us p95_ns late_p95_ns request_cpu_us_ratio p95_ns_ratio late_p95_ns_ratio compile_ns_ratio'.split()
print('group\tphase\tbudget\tmode\tn\t'+'\t'.join(cols)+'\tcpu_ratio_min\tcpu_ratio_max\tp95_ratio_min\tp95_ratio_max')
for (g,p,b,m),xs in sorted(r.items()):
 med=lambda k: median([x[k] for x in xs])
 t=[g,p,str(b),m,str(len(xs)),*[f'{med(k):.4f}' if ('ratio' in k or '_ms' in k) else str(int(med(k))) for k in cols]]
 for k in ('request_cpu_us_ratio','p95_ns_ratio'):
  a=[x[k] for x in xs]
  t.extend((f'{min(a):.4f}',f'{max(a):.4f}'))
 print('\t'.join(t))
