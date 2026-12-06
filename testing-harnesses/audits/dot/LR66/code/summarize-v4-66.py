from collections import defaultdict
from pathlib import Path
from statistics import median
import re,sys
raw=Path(sys.argv[1]); rows=defaultdict(list); hashsets=defaultdict(dict)
fields='budget requests full sampled_peak held entries hits first misses admits evictions compiles compile_ns decodes decode_ns alt p50_ns p95_ns p99_ns late_p95_ns cold_decodes cold_decode_ns prefetch_decodes prefetch_decode_ns waits max_rss_kib'.split()
for f in sorted(raw.glob('*.log')):
 s=f.read_text(); assert '\nPASS\n' in s, (f,s[-600:])
 ll=[l.split('served66',1)[1].replace('\\t','\t').lstrip('\t').split('\t') for l in s.splitlines() if 'served66' in l]
 assert len(ll)==1,(f,len(ll))
 mode,grp,phase,*n,hash=ll[0]
 if '-aa-' in f.name:mode='aa'
 assert len(n)==len(fields),(f,n,fields)
 val=dict(zip(fields, map(int,n)))
 key=grp,phase,val['budget']
 rows[key,mode].append(val)
 hashsets[key][mode]=hash
print('group\tphase\tvariant\tn\t'+'\t'.join(fields)+'\tp95_v_stock\tlate_v_stock\tcompile_ratio\tframe_hits_delta\tbasis_receipt_sha256')
for (key,mode),ops in sorted(rows.items()):
 stock=rows[key,'stock']
 med=lambda op,k: int(median([d[k] for d in op]))
 compare=lambda k: med(ops,k)/max(1,med(stock,k))
 print('\t'.join([key[0],key[1],mode,str(len(ops)),*[str(med(ops,x)) for x in fields],f'{compare("p95_ns"):.4f}',f'{compare("late_p95_ns"):.4f}',f'{compare("compile_ns"):.4f}',str(med(ops,'hits')-med(stock,'hits')),hashsets[key][mode]]))
