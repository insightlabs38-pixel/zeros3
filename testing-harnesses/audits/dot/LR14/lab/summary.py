from pathlib import Path
from statistics import median
from collections import defaultdict
import csv,re,sys
phase=sys.argv[1]
files=sys.argv[2:]
wanted={'BODY':[], 'WAVES':[], 'SIGNED':[]}
for name in files:
 text=Path(name).read_text()
 assert '\nPASS\n' in text,name
 for l in text.splitlines():
  m=re.search(r'\b(BODY|WAVES|SIGNED),(.*)$',l)
  if m:
   row=m[2].split(',')
   wanted[m[1]].append(row)
body_fields='family part rows changed status_calls calls plain gzip bitmap coordinates front combined branches hints rows_req verify codec_analysis_ns'.split()
wave_fields='family part rows changed arm old_waves new_waves old_body new_body calls queued quote'.split()
signed_fields='rows changed RTT_ms repeat overlap calls bytes waves quote elapsed_ns'.split()
for kind,header in [('BODY',body_fields),('WAVES',wave_fields),('SIGNED',signed_fields)]:
 with Path(f'{phase}-{kind.lower()}.tsv').open('w') as f:
  w=csv.writer(f,lineterminator='\n',delimiter='\t')
  w.writerow(header)
  for row in wanted[kind]:
   assert len(row)==len(header),(row,header)
   w.writerow(row)

families=defaultdict(list)
for f,p,num,ch,_,_,plain,gz,bitmap,coords,front,combo,*_ in wanted['BODY']:
 plain,gz,bitmap,coords,front,combo=map(int,(plain,gz,bitmap,coords,front,combo))
 if ch=='0':
  assert plain==gz==combo,(f,p,plain,gz,combo)
 else:
  families[f].append((float(combo)/plain-1,float(combo)/gz-1,int(ch),float(bitmap)/plain-1,float(coords)/plain-1,float(front)/plain-1))
print('family\tnonempty_cells\tmedian_combined_vs_plain_pct\tmedian_combined_vs_gzip_pct\tworst_unrelated_pct\tbitmap_vs_plain_pct\tcoords_vs_plain_pct\tfront_vs_plain_pct')
for f,x in sorted(families.items()):
 v=[median(row[k] for row in x)*100 for k in (0,1,3,4,5)]
 unrelated=[row[0]*100 for row in x if row[2]<0]
 print(f,f'{len(x)}',f'{v[0]:.2f}',f'{v[1]:.2f}',f'{max(unrelated):.2f}' if unrelated else 'NA',*[f'{y:.2f}' for y in v[2:]],sep='\t')
sd=defaultdict(dict)
for n,c,d,r,arm,calls,tot,w,quote,t in wanted['SIGNED']:
 sd[(n,c,d)] [int(r),arm]=tuple(map(int,(calls,tot,w,quote,t)))
with Path(f'{phase}-signed-summary.tsv').open('w') as handle:
 w=csv.writer(handle,lineterminator='\n',delimiter='\t')
 w.writerow('rows changes RTT_ms pairs baseline_calls candidate_calls baseline_bytes candidate_bytes baseline_steps candidate_steps median_paired_elapsed_delta_pct'.split())
 for (n,c,d),p in sorted(sd.items()):
  keys={k for (k,v) in p}
  a=[p[k,'false'] for k in sorted(keys)]
  b=[p[k,'true'] for k in sorted(keys)]
  assert len(keys)==(5 if phase=='holdout' else 1)
  w.writerow([n,c,d,len(keys),median(x[0] for x in a),median(x[0] for x in b),median(x[1] for x in a),median(x[1] for x in b),median(x[2] for x in a),median(x[2] for x in b),round(100*median(y[4]/x[4]-1 for x,y in zip(a,b)),2)])
