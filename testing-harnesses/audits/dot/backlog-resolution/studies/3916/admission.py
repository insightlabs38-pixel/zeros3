"""Semantic admission of a signed-int32 predicate index from independent guarded bytes."""
import sys,pathlib,json
sys.path.insert(0,str(pathlib.Path(__file__).resolve().parent.parent/'3915'))
from experiment import *
def admission(guard,size,groups):
 foot=footer(guard,size);m=cencoding.ThriftObject.from_buffer(foot,'FileMetaData')
 summaries=[]
 for g in range(groups):
  b,ci=indexes(guard,m,g,1,True)
  actual=read_runs(guard,foot,g,1,b,range(len(b)-1))
  assert len(actual)==b[-1]
  for i,(a,z)in enumerate(zip(b,b[1:])):
   vals=[actual[j]for j in range(a,z)];nonnull=[v for v in vals if v is not None]
   assert ci.null_counts[i]==len(vals)-len(nonnull) and ci.null_pages[i]==(not nonnull)
   if nonnull:assert signed(ci.min_values[i])==min(nonnull) and signed(ci.max_values[i])==max(nonnull)
   summaries.append(dict(group=g,page=i,row_start=a,row_end=z,values_sha=sha(json.dumps(vals,separators=(',',':')).encode()),nulls=ci.null_counts[i]))
 return summaries
def plan(directory):
 prior=json.load(open('/tmp/zs-resume/studies/3915/out/result.json'))
 produced=run(directory)
 assert produced==prior
 cases=[]
 for p in prior['files']:
  raw=(directory/p['file']).read_bytes();assert sha(raw)==p['sha']
  guard=Guard(raw=raw);result=admission(guard,len(raw),4)
  parts=[(a,b,raw[a:b])for a,b in union(guard.trace)]
  r=Guard(parts=parts);assert admission(r,len(raw),4)==result and r.trace==guard.trace
  cases.append(dict(file=p['file'],kind='admission',size=len(raw),value_sha=sha(json.dumps(result,sort_keys=True,separators=(',',':')).encode()),ranges=[dict(offset=x,length=y-x,sha=sha(v))for x,y,v in parts]))
 for c in prior['results']:
  p=next(p for p in prior['files']if p['file']==c['file'])
  cases.append(dict(file=c['file'],kind='query',label=c['label'],size=p['size'],value_sha=c['value_sha'],ranges=c['source_ranges']))
 cases.append(dict(cases[-1],kind='different-root'))
 return dict(files=prior['files'],cases=cases)
if __name__=='__main__':print(json.dumps(plan(pathlib.Path(sys.argv[1])),sort_keys=True,separators=(',',':')))
