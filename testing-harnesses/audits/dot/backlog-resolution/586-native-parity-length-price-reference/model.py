"""Native DF159 local/domain set geometry cost reference on rounded published actual pack distribution."""
import re,sys,pathlib,math
PAGE=4096;SLICE=16384;COLUMN=524288;BASE=64;TAIL=12
def up(v,unit=PAGE):return (v+unit-1)//unit*unit
def geom(size,m,k,local):
 col=up((size+k-1)//k)
 data=[max(0,min(col,size-i*col)) for i in range(k)]
 cols=data+[data[0]]*m
 slices=[(v+SLICE-1)//SLICE for v in cols]
 def length(first,count,all):
  n=sum(slices) if all else sum(slices[first:first+count])
  meta=BASE+32*(k+m+n+1)
  return 2*meta+sum(cols[first:first+count])+TAIL
 return up(length(k,m,True)) if local else sum(up(length(j,1,False)) for j,v in enumerate(cols) if v)
def best(size,m,local=True,domains=6):
 limit=min(16,max(m,size//COLUMN)) if local else min(16,domains-m)
 return min((geom(size,m,k,local),k) for k in range(1,limit+1))
def total(sizes,m,local=True,delta=0):
 return sum(s+delta+best(s+delta,m,local)[0] if local else best(s+delta,m,local)[0] for s in sizes)
f=pathlib.Path(sys.argv[1]).read_text().split('## d10')[0]
rows={}
for line in f.splitlines():
 match=re.match(r'^(.+?)\s*(base|new)\s+(.+)$',line)
 if not match:continue
 family,mode,rest=match.groups();fields=rest.split()
 if len(fields)<10:continue
 sizes=[int(v.rstrip('r'))*1024 for v in fields[9:]]
 if not sizes:continue
 rows.setdefault(family.strip(),{})[mode]=(sizes,int(fields[1])*1024)
print("local set model: nominal KiB rounded observed pack sizes, default k<=16 and m2 base. Includes actual primary size plus parity set allocation.")
for family,arms in rows.items():
 if len(arms)!=2:continue
 base,bset=arms['base'];new,nset=arms['new'];b=total(base,2)
 vals=[total(new,m) for m in (2,3,4)]
 # Report nominal values and ±1KiB endpoint sensitivity separately, not strict guaranteed bounds.
 print(f"{family:17} base_m2={b:9} new_m2={vals[0]:9} new_m3={vals[1]:9} new_m4={vals[2]:9} m3_ratio={vals[1]/b:.4f} m4_ratio={vals[2]/b:.4f} published_base_set={bset} model_base_set={sum(best(s,2)[0] for s in base)} published_new_set={nset} model_new_set={sum(best(s,2)[0] for s in new)}")
 print("  endpoint_sensitivity m3,m4:", [(round(total(new,m,delta=d)/total(base,2,delta=d),4)) for m in (3,4) for d in (-1024,1024)])
print("counterfactual six domains, same rounded local-test packs, protection class m2/3/4 with corresponding K=4/3/2; domain primary copy only, no availability inference.")
for family,arms in rows.items():
 if len(arms)!=2:continue
 base=arms['base'][0];new=arms['new'][0];b=total(base,2,False)
 print(f"{family:17} new_m2={total(new,2,False)/b:.4f} new_m3={total(new,3,False)/b:.4f} new_m4={total(new,4,False)/b:.4f}")
