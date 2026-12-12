from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (r *authSimilarityRun) lookupNewest(')
b=s.index('func inspectAuthSimilarityRun(',a)
v=s[a:b]
head='func (r *authSimilarityRun) lookupNewest(feature uint64, limit int) ([]uint32, error) {'
assert v.count(head)==1
v=v.replace(head,head+'''
 return r.lookupNewestScratch(feature,limit,nil)
}

type authSimilarityLookupScratch struct {
 bounds [8]byte
 raw [authSimilarityRunScanLimit*authSimilarityMaxEntry]byte
 matches [authSimilarityRunScanLimit]uint32
}

// A caller supplying private scratch must consume the ID slice immediately.
func (r *authSimilarityRun) lookupNewestScratch(feature uint64, limit int, scratch *authSimilarityLookupScratch) ([]uint32,error){
 borrowed:=scratch!=nil
''',1)
# Don't allocate for an operation that cannot reach the byte-reading paths.
# Keep the stock path lazy even when there are no postings.
for a1,b1 in (
 ('var bounds [8]byte','var bounds []byte; if borrowed{bounds=scratch.bounds[:]}else{bounds=make([]byte,8)}'),
 ('var entry [authSimilarityMaxEntry]byte','var entry []byte; if borrowed{entry=scratch.raw[:authSimilarityMaxEntry]}else{entry=make([]byte,authSimilarityMaxEntry)}'),
 ('var raw [authSimilarityRunScanLimit * authSimilarityMaxEntry]byte','var raw []byte; if borrowed{raw=scratch.raw[:]}else{raw=make([]byte,authSimilarityRunScanLimit*authSimilarityMaxEntry)}'),
 ('var matches [authSimilarityRunScanLimit]uint32\n\tids := matches[:0]','var matches [authSimilarityRunScanLimit]uint32; ids:=matches[:0]; if borrowed{ids=scratch.matches[:0]}'),
 ('return slices.Clone(ids[max(0, len(ids)-limit):]), nil','''ids=ids[max(0,len(ids)-limit):]
 if borrowed{return ids,nil}
 return slices.Clone(ids),nil'''),
):
 assert v.count(a1)==1,a1
 v=v.replace(a1,b1,1)
s=s[:a]+v+s[b:]
a=s.index('func (q *authSimilarityQuery) postingWindow(')
b=s.index('// authSoftLimit',a)
v=s[a:b]
head='func (q *authSimilarityQuery) postingWindow(feature uint64, limit int) ([]uint32, error) {'
assert v.count(head)==1
stock=v.replace('postingWindow(','ma1937StockWindow(',1)
v=v.replace('var best []uint32','var best []uint32\n var scratch authSimilarityLookupScratch',1)
v=v.replace('run.lookupNewest(feature, scanLimit)','run.lookupNewestScratch(feature,scanLimit,&scratch)',1)
# Preserve the exact stock ReaderAt allocation behavior in the control.
l=s.index('func (r *authSimilarityRun) lookupNewest(')
r=s.index('func inspectAuthSimilarityRun(',l)
orig=Path(sys.argv[2]).read_text()
oa=orig.index('func (r *authSimilarityRun) lookupNewest(')
ob=orig.index('func inspectAuthSimilarityRun(',oa)
stock=stock.replace('run.lookupNewest(feature, scanLimit)','run.ma1937StockRead(feature,scanLimit)')
s=s[:a]+stock+v+s[b:]
s=s[:r]+orig[oa:ob].replace('lookupNewest(', 'ma1937StockRead(',1)+s[r:]
p.write_text(s)
