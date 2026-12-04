#!/usr/bin/env python3
import csv,pathlib,statistics
p=pathlib.Path('raw')
def read(n):
 return list(csv.DictReader((p/(n+'.tsv')).open(),delimiter='\t'))
def val(x,k):return float(x[k])
def fmt(n):return f'{n:.3f}'
def ratio(x,y,k):return 100*(val(x,k)/val(y,k)-1)
paired=read('paired')
if paired:
 d={}
 for x in paired:
  _,n,a=x['arm'].split('-')
  d.setdefault(x['case'],{}).setdefault(n,{})[a]=x
 with (p/'paired-gates.tsv').open('w') as out:
  print('case\tpairs\tmedian_paired_ns_delta_pct\tmedian_paired_B_delta_pct\tstock_ns\tcandidate_ns\tstock_B\tcandidate_B',file=out)
  for k,reps in sorted(d.items()):
   pairs=[(v['candidate'],v['stock']) for v in reps.values() if {'stock','candidate'}<=v.keys()]
   if not pairs:continue
   vals=[fmt(statistics.median(ratio(a,b,m) for a,b in pairs)) for m in ('median_ns','median_B')]
   vals += [fmt(statistics.median(val(t[i],m) for t in pairs)) for m in ('median_ns','median_B') for i in (1,0)]
   print(k,len(pairs),*vals,sep='\t',file=out)
native={x['case']:x for x in read('native')}
pub={x['case']:x for x in read('publish')}
if pub:
 with (p/'publication-economics.tsv').open('w') as out:
  print('group_churn\tnew_from_prior_rows\tpublish_ns\tns_saved_per_later_open\tmodeled_restarts_break_even\tnew_v4_bytes',file=out)
  for k,x in sorted(pub.items()):
   stem,prior=k.split('/',1)[1].rsplit('/',1)
   old=int(prior.split('-')[-1])
   base=native[f'BenchmarkLR16Open/{stem}/covered-{old or 2048}/v4-'+('true' if old else 'false')]
   end=native[f'BenchmarkLR16Open/{stem}/covered-2048/v4-true']
   save=val(base,'median_ns')-val(end,'median_ns')
   print(stem,old,fmt(val(x,'median_ns')),fmt(save),fmt(val(x,'median_ns')/save) if save>0 else 'no-break-even-in-sample',x['v4_bytes'],sep='\t',file=out)
