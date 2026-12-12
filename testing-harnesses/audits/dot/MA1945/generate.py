from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (r *authSimilarityRun) lookupNewestScratch(')
b=s.index('func inspectAuthSimilarityRun(',a)
v=s[a:b]
old='''ids = ids[max(0, len(ids)-limit):]
	if borrowed {
		return ids, nil
	}
	return slices.Clone(ids), nil'''
assert v.count(old)==1
v=v.replace(old,'''startID:=max(0,len(ids)-limit)
 // Name the borrowed array explicitly. Returning ids here would
 // also make the standalone local array escape on every run.
 if borrowed {return scratch.matches[startID:len(ids)],nil}
 owned:=make([]uint32,len(ids)-startID)
 copy(owned,ids[startID:])
 return owned,nil''',1)
s=s[:a]+v+s[b:]
a=s.index('func (q *authSimilarityQuery) postingWindow(')
b=s.index('// authSoftLimit',a)
v=s[a:b]
head='func (q *authSimilarityQuery) postingWindow(feature uint64, limit int) ([]uint32, error) {'
assert v.count(head)==1
v=v.replace('var scratch authSimilarityLookupScratch','',1).replace('&scratch','scratch')
v=v.replace(head,head+'''
 var scratch authSimilarityLookupScratch
 return q.postingWindowScratch(feature,limit,&scratch)
}

func (q *authSimilarityQuery) postingWindowScratch(feature uint64,limit int,scratch *authSimilarityLookupScratch)([]uint32,error){''',1)
s=s[:a]+v+s[b:]
for name,loop in (('func (m *authMigrator) indexedCandidates(', 'for _, feature := range sk {'),
                  ('func (g *rgGraph) rgIndexedCandidates(', 'for _, feature := range target.sk {')):
 a=s.index(name)
 b=s.index('\n}',a)+2
 v=s[a:b]
 assert v.count(loop)==1 and v.count('q.postingWindow(feature, authSimilarityRunScanLimit)')==1
 v=v.replace(loop,'var lookupScratch authSimilarityLookupScratch\n '+loop,1)
 v=v.replace('q.postingWindow(feature, authSimilarityRunScanLimit)','q.postingWindowScratch(feature,authSimilarityRunScanLimit,&lookupScratch)',1)
 s=s[:a]+v+s[b:]
p.write_text(s)
