"""Exact raw-code/time/grid independent meteorological catalog index comparison."""
import pathlib,json,collections,bisect,random,hashlib
src=json.loads(pathlib.Path('studies/4393/out/result.json').read_text());rows=[]
for file in src['rows']:
 for q in file['fields']:
  q=dict(q);q['source']=file['file'];q['ordinal']=len(rows);rows.append(q)
def family(q):
 if q['edition']==1:return (1,q['centre'],q['subCentre'],q['table'],q['parameter'])
 return (2,q['centre'],q['subCentre'],q['table'],q['localTable'],q['discipline'],q['category'],q['parameter'])
def date(q):return tuple(q['reference'])
by=collections.defaultdict(list);grid=collections.defaultdict(list)
for q in rows:by[family(q)].append((date(q),q['ordinal']));grid[q['gridSHA']].append(q['ordinal'])
for a in by.values():a.sort()
rng=random.Random(4395);queries=[]
for k,a in sorted(by.items()):
 low,high=a[0][0],a[-1][0]
 days=sorted(set(d for d,i in a));middle=days[len(days)//2]
 for lo,hi in ((low,high),(low,middle),(middle,high),(middle,middle)):
  queries.append((k,lo,hi,None,None))
 for d,i in a[::max(1,len(a)//3)]:
  q=rows[i];queries.append((k,d,d,q['gridSHA'],q.get('levelType',q.get('surfaces',[{}])[0].get('type'))))
# Distinct source raw metadata family keys and date boundaries, no inferred duration.
out=[];lin=idx=0
for k,lo,hi,g,l in queries:
 def accept(q):return family(q)==k and lo<=date(q)<=hi and (g is None or q['gridSHA']==g) and (l is None or q.get('levelType',q.get('surfaces',[{}])[0].get('type'))==l)
 expected=[q['ordinal'] for q in rows if accept(q)];lin+=len(rows)
 a=by[k];left=bisect.bisect_left(a,(lo,-1));right=bisect.bisect_right(a,(hi,len(rows)));cand=a[left:right];idx+=len(cand)
 got=sorted(i for d,i in cand if accept(rows[i]));assert got==expected
 out.append(dict(family=k,lo=lo,hi=hi,grid=g,levelType=l,ordinals=got,candidates=len(cand)))
print(json.dumps({'rows':len(rows),'families':len(by),'grids':len(grid),'queries':out,'linear':lin,'indexedCandidates':idx,'outputs':sum(len(x['ordinals']) for x in out)},separators=(',',':')))
