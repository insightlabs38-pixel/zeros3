#!/usr/bin/env python3
"""Summarize matched records; portfolio rows are not independent samples."""
import collections as C
from pathlib import Path
import sys
raw=Path(sys.argv[1] if len(sys.argv)>1 else 'raw/primary.txt')
price={}; pack=[]
for ln in raw.read_text().splitlines():
    if 'price\t' in ln:
        name,family,dt,cohort,w,rec,mode,src,txn,enc,count,rawct,h=ln.split('price\t',1)[1].split('\t')
        # Native pack overhead from closed DF40: 16 header + 64 footer,
        # 44 header and 52 index bytes per record.
        k=(name,family,dt,cohort,int(w),int(rec))
        row=price.setdefault(k,{})
        value=int(enc)+96*int(count)+80
        row[mode]=(value,int(src),int(txn),int(count),h)
    if 'pack\t' in ln:
        pack.append(ln.split('pack\t',1)[1])
results=C.defaultdict(lambda:C.Counter())
for k,v in price.items():
    if 'bytes' not in v:continue
    h={row[-1] for row in v.values()}
    assert len(h)==1, (k,h)
    _,f,dt,holdout,w,rec=k
    for mode,(packed,src,txn,count,_) in v.items():
        a=results[(f,dt,holdout,rec,mode)]
        a.update(rows=1,source=src,transformed=txn,bytes=packed,reference=v['bytes'][0],gain=v['bytes'][0]-packed,wins=int(packed<v['bytes'][0]),ties=int(packed==v['bytes'][0]))
print('family\tdtype\tcohort\trecord_cap\tmode\trows\tbytes\treference\tgain\twins\tties\tpercent')
for (f,d,c,r,m),s in sorted(results.items()):
    print(f,d,c,r,m,s['rows'],s['bytes'],s['reference'],s['gain'],s['wins'],s['ties'],f"{100*s['gain']/s['reference']:.3f}",sep='\t')
if pack: Path('raw/packed-summary.tsv').write_text('tensor\tdtype\tmode\tsource\twire\tallocated\treads\n'+'\n'.join(pack)+'\n')
