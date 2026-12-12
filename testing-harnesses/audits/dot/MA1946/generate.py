from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (r *authSimilarityRun) lookupNewestScratch(')
b=s.index('func (r *authSimilarityRun) ma1937StockRead(',a)
v=s[a:b]
head='func (r *authSimilarityRun) lookupNewestScratch('
v=v.replace(head,'var ma1946Mode int // native test experiment only\n\n'+head,1)
old='''limit = min(limit, authSimilarityRunScanLimit)
	if end-start > authSimilarityRunScanLimit {'''
assert v.count(old)==1
v=v.replace(old,'''limit = min(limit, authSimilarityRunScanLimit)
 prefetched, excludeLast := false, false
 if borrowed && ma1946Mode!=0 && end-start>authSimilarityRunScanLimit{
  n:=uint32(1)
  if ma1946Mode==2 {n=uint32(limit)}
  on:=end-n
  gotBytes:=scratch.raw[:int(n)*r.entry]
  if _,err:=r.src.ReadAt(gotBytes,r.base+int64(on)*int64(r.entry));err!=nil{return nil,err}
  last,_,valid:=r.posting(gotBytes[len(gotBytes)-r.entry:])
  if !valid{return nil,fmt.Errorf("%w: feature changed during lookup",errAuthSimilarityRun)}
  if last<=want {
   start=end-uint32(limit)
   prefetched=ma1946Mode==2
  }else{excludeLast=true}
 }
 if end-start > authSimilarityRunScanLimit {''',1)
old='lo, hi := start, end'
assert v.count(old)==1
v=v.replace(old,old+'\n if excludeLast{hi--}',1)
old='''if _, err := r.src.ReadAt(raw[:n*r.entry], r.base+int64(start)*int64(r.entry)); err != nil {
		return nil, err
	}'''
assert v.count(old)==1
v=v.replace(old,'''if !prefetched {
  if _,err:=r.src.ReadAt(raw[:n*r.entry],r.base+int64(start)*int64(r.entry));err!=nil{return nil,err}
 }''',1)
s=s[:a]+v+s[b:]
p.write_text(s)
