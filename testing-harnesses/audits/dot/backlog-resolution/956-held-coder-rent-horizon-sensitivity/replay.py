"""Illustrative one-rewrite economics, not the full native scheduler."""
from pathlib import Path
from collections import defaultdict
import re, statistics as S
p=Path(__file__).resolve().parent
def sec(v):
 for k,m in [('ms',1e-3),('µs',1e-6),('ns',1e-9),('s',1)]:
  if v.endswith(k):return float(v[:-len(k)])*m
a=defaultdict(list);b={}
for l in (p/'947-native-panel.txt').read_text().splitlines():
 if 'price947 family=' in l:
  x=dict(re.findall(r'(\w+)=([^ ]+)',l));a[x['family'],int(x['live']),int(x['mode'])].append(x)
for l in (p/'952-native-panel.txt').read_text().splitlines():
 if 'recode952 family=' in l:
  x=dict(re.findall(r'(\w+)=([^ ]+)',l));b[x['family'],int(x['live'])]=x
def klass(f):return 'relative' if f=='CLDR' else 'raw' if f=='LAZ' else 'selfcoded'
rows=[]
for (f,lv),v in sorted(b.items()):
 t,r=a[f,lv,0],a[f,lv,1]
 tb,rb=(S.median(int(x['staged']) for x in q) for q in [t,r])
 tc,rc=(S.median(sec(x['stageCPU'])+sec(x['proofCPU']) for x in q) for q in [t,r])
 assert tb==int(v['native_trim_est']) and t[0]['logical']==v['logical'] and t[0]['source']==v['source']
 logical=int(v['logical']);extra=max(0,rc-tc)*1000
 rows.append(dict(f=f,lv=lv,c=klass(f),tb=tb,rb=rb,extra=extra,logical=logical,pred=float(v['predicted']),immediate=v['immediate']=='true',eligible=v['renteligible']=='true',price=float(v['price'])))
# Calibrate only 25/50 percent. 75 percent is held out even for raw/relative single-family strata.
train=defaultdict(list)
for x in rows:
 if x['lv']<75:train[x['c']].append(x['extra']/(x['logical']/1e6))
rates={c:(S.median(v),max(v)) for c,v in train.items()}
print('classes: development median and maximum incremental stage+proof CPU ms per live logical MB')
for c,(mid,high) in sorted(rates.items()):print(c,round(mid,2),round(high,2))
print('\nHeld-out 75% actual vs estimated additional CPU, and illustrative due days (predicted gain only)')
for x in rows:
 if x['lv']!=75:continue
 mid,high=rates[x['c']];obs=x['extra'];predmid=mid*x['logical']/1e6;predhigh=high*x['logical']/1e6
 due=lambda price:price/x['pred'] if x['pred']>0 and x['eligible'] else None
 print(x['f'],'actual_ms',round(obs,2),'mid_ms',round(predmid,2),'max_ms',round(predhigh,2),'stock_due',0 if x['immediate'] else due(x['price']),'candidate_due',due(max(x['price'],predhigh*15000)))
# For heldout material cases, price actual physical storage reduction with illustrative owner CPU calibration.
# Hold fixed data survival horizon, no repeated decisions/changes; ignore common trim cost.
print('\nIllustrative holdout, incremental relative to trimming: fixed survival horizons; benefit minus actual CPU-priced work in byte-days.')
print('days stock_actions stock_net candidate_actions candidate_net no_recode_net')
for life in [7,30,90,180,365,730,2190]:
 net=[0.,0.];count=[0,0]
 for x in rows:
  if x['lv']!=75 or not x['eligible'] or not x['pred']:continue
  high=rates[x['c']][1]*x['logical']/1e6
  delays=[0 if x['immediate'] else x['price']/x['pred'],max(x['price'],high*15000)/x['pred']]
  for i,delay in enumerate(delays):
   if delay<life:
    count[i]+=1;net[i]+=(x['tb']-x['rb'])*(life-delay)-x['extra']*15000
 print(life,count[0],round(net[0]),count[1],round(net[1]),0)
