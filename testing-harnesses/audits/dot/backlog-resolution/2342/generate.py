from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
i=s.index('func (s *Store) stageRecordsParallel(');j=s.index('\n}',i)+2
original=s[i:j]
f=original.replace('stageRecordsParallel(', 'stagePrefix2342(',1)
a=f.index('\n\tprepare :=');b=f.index('\n\ttype window',a)
prep=f[a:b].replace('prepare := func(lo, hi, workers int) []stagedRecord {\n\t\tout := make([]stagedRecord, hi-lo)','prepare := func(lo, hi, workers int, out []stagedRecord, ready []chan struct{}) {',1)
prep=prep.replace('\t\t\tr := &out[k]','\t\t\tdefer close(ready[k])\n\t\t\tr := &out[k]',1).replace('\n\t\treturn out','')
front=f[:a].replace('pause func(int64) error) error {','pause func(int64) error, observed func(int)) error {\n if pause!=nil{return s.stageRecordsParallel(b,batch,read,skip,tmpl,workers,pause)}',1)
tail='''
 type win struct {lo int; recs []stagedRecord; ready []chan struct{}; done chan struct{}}
 start:=func(lo int)*win{
  hi:=windowEnd(lo);w:=&win{lo:lo,recs:make([]stagedRecord,hi-lo),ready:make([]chan struct{},hi-lo),done:make(chan struct{})}
  for k:=range w.ready{w.ready[k]=make(chan struct{})}
  if tmpl!=nil&&tmpl.fanout!=nil&&tmpl.fanout(workers)==1{prepare(lo,hi,1,w.recs,w.ready);close(w.done);return w}
  go func(){defer close(w.done);prepare(lo,hi,workers,w.recs,w.ready)}()
  return w
 }
 var cur,next *win
 defer func(){if cur!=nil{<-cur.done};if next!=nil{<-next.done}}()
 if len(batch)>0{cur=start(0)}
 for cur!=nil{
  for k:=range cur.recs{
   <-cur.ready[k]
   // If all current workers have finished, overlap the remaining writes
   // with the next ordinary bounded window, exactly as stock does.
   if next==nil{select{case <-cur.done:if at:=cur.lo+len(cur.recs);at<len(batch){next=start(at)};default:}}
   r:=cur.recs[k];c:=batch[cur.lo+k]
   if r.err!=nil{if e:=skip(c,r.err);e!=nil{return e};continue}
   b.addEncoded(c.sum,r.logical,r.payload,r.codec)
   if observed!=nil{observed(cur.lo+k)}
   if b.limitHit{return errMaintStageBudget}
  }
  <-cur.done
  if next==nil {if at:=cur.lo+len(cur.recs);at<len(batch){next=start(at)}}
  cur,next=next,nil
 }
 return nil
}
'''
assert 'return out' not in prep and 'defer close(ready[k])' in prep
stock=original.replace('stageRecordsParallel(', 'stageStock2342(',1).replace('pause func(int64) error) error {','pause func(int64) error, observed func(int)) error {',1)
stock=stock.replace('b.addEncoded(c.sum, r.logical, r.payload, r.codec)','b.addEncoded(c.sum, r.logical, r.payload, r.codec)\n            if observed!=nil{observed(w.lo+k)}',1)
Path(sys.argv[2]).write_text('package main\nimport("bytes")\n'+stock+'\n'+front+prep+tail+'\n')
