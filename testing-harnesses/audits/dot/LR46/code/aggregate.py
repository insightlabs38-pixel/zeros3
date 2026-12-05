#!/usr/bin/env python3
import json,sys
from collections import defaultdict
from pathlib import Path
root=Path(sys.argv[1] if len(sys.argv)>1 else 'raw')
print("mode\tcohort\tdtype\twindow_B\tblocks\tbytes\tbest_native_B\tglobal_hybrid_delta_B\tgroup_hybrid_delta_B\tglobal_used\tgroup_used\tglobal_bank_B\tgroup_bank_B\tglobal_net_B\tgroup_net_B")
for m in ['dense','sparse']:
 f=root/f'bank-{m}.txt'
 if not f.exists():continue
 meta={}; acc=defaultdict(lambda:[0]*8)
 for line in f.read_text().splitlines():
  if '{' not in line:continue
  v=json.loads(line[line.index('{'):])
  if v.get('type')=='bank':meta[v['window_B']]=v;continue
  k=(v['Cohort'],v['Dtype'],v['Width'])
  a=acc[k]
  for i,field in enumerate(['Windows','Total','EngineOracle','HybridGlobal','HybridGroup','SharedWinGlobal','SharedWinGroup','StockNRC']):a[i]+=v[field]
 for (cohort,dtype,w),a in sorted(acc.items()):
  row=meta[w]
  gb,hb=row[f'global_{dtype}_B'],row[f'group_{dtype}_B']
  x,y=a[3]-a[2],a[4]-a[2]
  print(m,cohort,dtype,w,a[0],a[1],a[2],x,y,a[5],a[6],gb,hb,x+(gb if a[5] else 0),y+(hb if a[6] else 0),sep='\t')
