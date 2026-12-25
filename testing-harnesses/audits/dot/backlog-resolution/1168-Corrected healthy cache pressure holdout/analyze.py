import sys,re,statistics as s
d={};spaces=[]
for l in open(sys.argv[1]):
 if 'seedspace1168' not in l and 'remoteseed1168 kind=' not in l:continue
 a=dict(re.findall(r'(\w+)=([^ ]+)',l.strip()))
 if 'seedspace1168' in l:spaces.append((int(a['avail'])-int(a['floor']),int(a['total'])));continue
 k=(a['kind'],int(a['limit']),int(a['rot']));d.setdefault(k,{})[int(a['mode'])]={n:int(v) for n,v in a.items() if n!='kind'}
pairs={}
for (kind,lim,rot),a in sorted(d.items()):
 x,y=a[0],a[1]
 ok=all(z['hot_warm_gets']==0 and z['hot_warm_diskhits']>0 and sum(z[k] for k in ['verify_skips','warm_skips','post_skips'])==0 for z in [x,y]) and x['physical']==y['physical']
 total=lambda z:z['verify_bytes']+z['hot_post_bytes']
 pairs.setdefault(lim,[]).append((ok,total(y)/total(x)))
 print(kind,lim,rot,ok,'bytes',total(x),total(y),'ratio',round(total(y)/total(x),3),'warm',[x['hot_warm_diskhits'],y['hot_warm_diskhits']],'post',[x['hot_post_gets'],y['hot_post_gets']],'writes',[x['verify_diskwrites'],y['verify_diskwrites']])
for lim,p in sorted(pairs.items()):
 v=[x[1] for x in p if x[0]]
 print('budget',lim,'valid',len(v),'median/min/max',*[round(x,3) for x in (s.median(v),min(v),max(v))])
print('min actual room above twice floor',min(x[0] for x in spaces),'actual fs totals',sorted({x[1] for x in spaces}))
