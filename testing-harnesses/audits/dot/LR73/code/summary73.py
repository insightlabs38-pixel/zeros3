#!/usr/bin/env python3
import csv,sys,statistics,math
rows={}
for f in sys.argv[1:]:
    t=[l.split('\t')[1:] for l in open(f).read().splitlines() if l.startswith('TPL73\t')]
    if not t:continue
    for v in t[1:]:
        d=dict(zip(t[0],v)); rows[d['family'],d['policy']]=d
out=csv.writer(sys.stdout,delimiter='\t',lineterminator='\n')
out.writerow(("family","policy","history_pct","latest_pct","latest_without_prior_pct","pack_allocated_delta","cold_bytes_ratio","cold_requests_ratio","warm_bytes_ratio","blob_cold_bytes_ratio","blob_cold_requests_ratio","selected_units","offered_units","proposed_component_overhead_B","elide_stock_B"))
for (f,m),r in sorted(rows.items()):
    b=rows.get((f,'stock'))
    if not b:continue
    pct=lambda a,k:(int(r[a])/int(b[k])-1)*100
    rat=lambda k:int(r[k])/max(1,int(b[k])) if k in r and k in b else None
    out.writerow((f,m,*(f'{x:.6f}' for x in (pct('pack_B','pack_B'),pct('latest_B','latest_B'),pct('latest_retrainfree_B','latest_B'))),int(r['allocated_B'])-int(b['allocated_B']),*((f'{rat(k):.6f}' if rat(k) is not None else '') for k in ('cold95_B','cold95_requests','warm95_B','blob_cold95_B','blob_cold95_requests')),*(r[k] for k in ('selected_signatures','proposed_signatures','proposal_delta_B')),b.get('oracle_B','')))
