import sys,re,statistics as s
d={};fs={}
for name in sys.argv[1:]:
 for l in open(name):
  if 'seedspace1169' not in l and 'remoteseed1169 kind=' not in l:continue
  r=dict(re.findall(r'(\w+)=([^ ]+)',l.strip()))
  key=(r['kind'],int(r['limit']),int(r['rot']));v=r['variant']
  if 'seedspace1169' in l:
   fs.setdefault((key,v),[]).append((int(r['avail'])-int(r['floor']),int(r['total'])));continue
  d.setdefault(key,{})[v]={k:int(x) for k,x in r.items() if k not in ('kind','variant')}
pairs={}
for k,a in sorted(d.items()):
 if set(a)!={'stock','candidate'}:print("missing arm",k,list(a));continue
 x,y=a['stock'],a['candidate']
 ok=x['physical']==y['physical'] and x['hot_warm_diskhits']==y['hot_warm_diskhits'] and all(z['hot_warm_gets']==0 and z['hot_warm_diskhits']>0 and sum(z[f] for f in ('verify_skips','warm_skips','post_skips','follow_skips'))==0 for z in (x,y)) and all(v in fs and len(fs[v])==3 and min(i[0] for i in fs[v])>0 for v in ((k,'stock'),(k,'candidate')))
 tot=lambda z:z['verify_bytes']+z['hot_post_bytes']+z['follow_bytes']
 demand=lambda z:z['hot_post_bytes']+z['follow_bytes']
 gets=lambda z:z['verify_gets']+z['hot_post_gets']+z['follow_gets']
 ratios=(tot(y)/tot(x),gets(y)/max(1,gets(x)))
 pairs.setdefault(k[1],[]).append((ok,*ratios))
 print(k,'valid',ok,'traffic',tot(x),tot(y),'get',gets(x),gets(y),'traffic/get ratio',*[round(i,3) for i in ratios],'post+follow',demand(x),demand(y),'writes',x['verify_diskwrites'],y['verify_diskwrites'],'warm',x['hot_warm_diskhits'],y['hot_warm_diskhits'])
for cap,p in sorted(pairs.items()):
 v=[a[1:] for a in p if a[0]]
 if v:print('budget',cap,'valid',len(v),'traffic med/min/max',*[round(f(a[0] for a in v),3) for f in (s.median,min,max)],'GET median',round(s.median(a[1] for a in v),3))
print('phase minima',min((v[0] for rs in fs.values() for v in rs),default=0),'fs totals',sorted({v[1] for rs in fs.values() for v in rs}))
