from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
o='func planPackBatches(cands []compactCandidate, target, min int64) (batches [][]compactCandidate, deferred []compactCandidate) {'
assert s.count(o)==1
s=s.replace(o,o+'''
 if ma1813Views{return ma1813PlanViews(cands,target,min)}''')
a=s.index('// compactStore opens')
s=s[:a]+'''var ma1813Views bool

// Keep capped views of the ordered input instead of copying every candidate.
// All stock callers finish any candidate sorting before this point.
func ma1813PlanViews(cands []compactCandidate,target,min int64)(batches [][]compactCandidate,deferred []compactCandidate){
 var bytes int64
 start:=0
 for i,c:=range cands{
  bytes+=c.size+packRecordHeaderSize
  if bytes>=target{
   end:=i+1
   batches=append(batches,cands[start:end:end])
   start,bytes=end,0
  }
 }
 if start==len(cands){return batches,nil}
 if bytes>=min{return append(batches,cands[start:len(cands):len(cands)]),nil}
 if len(batches)==0{return nil,cands[start:len(cands):len(cands)]}
 i:=len(batches)-1
 batches[i]=cands[start-len(batches[i]):len(cands):len(cands)]
 return batches,nil
}

'''+s[a:]
p.write_text(s)
