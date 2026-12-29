import json,sys,collections,hashlib
x=json.load(open(sys.argv[1]));n=x['roots'];masks=[int.from_bytes(bytes.fromhex(s),'little') for s in x['classMasks']];weights=x['classFrequency'];assert len(masks)==len(weights)==x['classes'] and sum(weights)==x['names']
def class_counts(p):
 im=(1<<p)-1;d=collections.Counter()
 for m,w in zip(masks,weights):
  c=m&im
  if c:d[c]+=w
 return d
stable={};next_id=0;last_rank={};last_width=0;rows=[]
for p in range(1,n+1):
 old=class_counts(p-1);new=class_counts(p);oldim=(1<<(p-1))-1;rank={m:i for i,m in enumerate(sorted(new))}
 split=0;existing_changed=0;rank_changed=0;added=0;retained=0;newstable={}
 for m in sorted(old):
  children=[(m,new[m]),(m|(1<<(p-1)),new[m|(1<<(p-1))])]
  children=[(c,w) for c,w in children if w]
  assert sum(w for c,w in children)==old[m]
  if len(children)==2:split+=1
  # Retain predecessor identity for the larger exact child, deterministic absent tie.
  keep=max(children,key=lambda t:(t[1],-t[0]))[0]
  newstable[keep]=stable[m]
  for c,w in children:
   if c!=keep:newstable[c]=next_id;next_id+=1;existing_changed+=w
   else:retained+=w
   if rank[c]!=last_rank[m]:rank_changed+=w
 a=1<<(p-1)
 if a in new:
  added=new[a];newstable[a]=next_id;next_id+=1
 assert set(newstable)==set(new) and len(set(newstable.values()))==len(newstable) and all(0<=i<next_id for i in newstable.values())
 assert sum(new.values())==sum(old.values())+added and retained+existing_changed==sum(old.values())
 width=max(1,(next_id-1).bit_length())
 rows.append({'prefixRoots':p,'names':sum(new.values()),'classes':len(new),'splitClasses':split,'newNames':added,'stableChangedExisting':existing_changed,'canonicalRankChangedExisting':rank_changed,'stableWidth':width,'widthGrowth':width>last_width})
 # Verify all actual final class contributions decode to exact prefix after stable ID assignment.
 inv={i:m for m,i in newstable.items()}
 for m,w in zip(masks,weights):
  q=m&((1<<p)-1)
  if q:assert inv[newstable[q]]==q
 stable,last_rank,last_width=newstable,rank,width
out={'roots':n,'finalClasses':len(stable),'finalNames':x['names'],'totalSplitClasses':sum(r['splitClasses']for r in rows),'stableChangedExistingTotal':sum(r['stableChangedExisting']for r in rows),'canonicalRankChangedExistingTotal':sum(r['canonicalRankChangedExisting']for r in rows),'widthGrowths':sum(r['widthGrowth']for r in rows),'rows':rows}
print(json.dumps(out,sort_keys=True,separators=(',',':')))
