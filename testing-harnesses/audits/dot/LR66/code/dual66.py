from collections import defaultdict
from pathlib import Path
from statistics import median
import sys
p=Path(sys.argv[1]);xs=defaultdict(list)
for f in sorted(p.glob('*.log')):
 s=f.read_text(); assert '\nPASS\n' in s,(f,s[-600:])
 r=[l.split('dual66',1)[1].replace('\\t','\t').lstrip('\t').split('\t') for l in s.splitlines() if 'dual66' in l]
 assert len(r)==2 and [x[2] for x in r]==['0','1'],f
 a,b=r
 assert a[0]==b[0] and a[3:5]==b[3:5]
 k=b[0],str(int(b[3])//2**20),b[1]
 xs[k].append((int(a[5]),int(b[5]),int(a[6]),int(b[6]),int(b[7])/int(a[7]),int(b[9])/int(a[9])))
print('group\tquota_MiB\tcandidate\trepeats\tstock_hits\tcandidate_hits\tstock_evictions\tcandidate_evictions\tcpu_ratio\tp95_ratio\tcpu_min\tcpu_max\tp95_min\tp95_max')
for k,v in sorted(xs.items()):
 w=list(zip(*v))
 print('\t'.join([*k,str(len(v)),*(str(int(median(a))) for a in w[:4]),f'{median(w[4]):.4f}',f'{median(w[5]):.4f}',f'{min(w[4]):.4f}',f'{max(w[4]):.4f}',f'{min(w[5]):.4f}',f'{max(w[5]):.4f}']))
