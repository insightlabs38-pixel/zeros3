import json,sys,collections,hashlib
x=json.load(open(sys.argv[1]));y=json.load(open(sys.argv[2]))
n=x['roots'];assert n==y['roots']
masks=[int.from_bytes(bytes.fromhex(s),'little') for s in x['classMasks']];freq=x['classFrequency'];assert len(masks)==x['classes'] and sum(freq)==x['names']
versions=[r['version']for r in y['receipts']];assert len(versions)==n
sets=[]
for keep in (1,4,8,16,32,64,n):
 sets.append((f'newest-{keep}',sum(1<<i for i in range(n-keep,n))))
for series in sorted({v.rsplit('.',1)[0] for v in versions}):
 sets.append((f'series-{series}',sum(1<<i for i,v in enumerate(versions) if v.rsplit('.',1)[0]==series)))
for keep in (2,4,8):
 sets.append((f'periodic-{keep}',sum(1<<i for i in range(n) if (n-1-i)%keep==0)))
out=[]
for name,active in sets:
 live=[i for i in range(n) if active>>i&1]
 def rankmask(m):
  return sum(1<<j for j,i in enumerate(live) if m>>i&1)
 compact=collections.Counter();groups=collections.defaultdict(list)
 for i,(m,w) in enumerate(zip(masks,freq)):
  q=rankmask(m)
  compact[q]+=w;groups[q].append((i,w))
 # Keeping an immutable old class code and active-root mask requires no ID rewrites.
 # A compact class ID can retain the dominant predecessor when merging, minimizing old-name reassignments.
 # Dense reindexing of actively referenced classes is separately counted.
 new=sorted(q for q in compact if q)
 ranks={q:i for i,q in enumerate(new)}
 changed_dense=0;changed_survivor=0;merges=0
 for q in new:
  row=groups[q]
  if len(row)>1:merges+=len(row)-1
  keep=max(row,key=lambda t:(t[1],-t[0]))[0]
  changed_survivor+=sum(w for i,w in row if i!=keep)
  changed_dense+=sum(w for i,w in row if i!=ranks[q])
 active_names=sum(compact[q]for q in new);assert active_names+compact[0]==sum(freq)
 # Exact selection for each original class, singleton and full active-set masks.
 # Full original old mask code intersected with active roots equals projected semantics.
 for m in masks:
  q=rankmask(m)
  assert bool(q)==bool(m&active)
  for j,i in enumerate(live):assert bool(q>>j&1)==bool(m>>i&1)
 rb=(len(live)+7)//8;width=max(1,(len(new)-1).bit_length())
 table=len(new)*rb;codes=(active_names*width+7)//8
 out.append({'policy':name,'roots':len(live),'activeNames':active_names,'excludedNames':compact[0],'activeClasses':len(new),'mergedPredecessorClasses':merges,'denseRankChangedActiveNames':changed_dense,'stableSurvivorChangedActiveNames':changed_survivor,'compactTableBytes':table,'compactCodeBytes':codes,'exactClassPositionChecks':len(masks)*len(live)})
print(json.dumps({'roots':n,'names':x['names'],'classes':x['classes'],'policies':out},sort_keys=True,separators=(',',':')))
