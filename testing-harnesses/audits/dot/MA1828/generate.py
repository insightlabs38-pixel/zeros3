from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
old='checkpoint func() error, bodyHash *[32]byte) (string, []packEntry, error) {'
assert s.count(old)==1
s=s.replace(old,'checkpoint func() error, bodyHash *[32]byte, borrow ...func([32]byte,[]byte)([]byte,error)) (string, []packEntry, error) {')
old='s.stageRecordsParallel(b, batch, read, skip, comp, workers, pause)'
assert s.count(old)==1
s=s.replace(old,'s.stageRecordsParallel(b, batch, read, skip, comp, workers, pause,borrow...)')
a=s.index('func (s *Store) stageRecordsParallel(');b=s.index('\nfunc ',a+1)
# stageRecordsParallel has no top-level function before its close.
x=s[a:b]
def sub(o,n):
 global x
 assert x.count(o)==1,o
 x=x.replace(o,n)
sub('workers int, pause func(int64) error) error {','workers int, pause func(int64) error, borrow ...func([32]byte,[]byte)([]byte,error)) error {')
sub('prepare := func(lo, hi int) []stagedRecord {\n\t\tout := make([]stagedRecord, hi-lo)','''var slabs [2][]byte
 prepare:=func(lo,hi,slot int)[]stagedRecord{
  out:=make([]stagedRecord,hi-lo)
  var offsets [stageWindowRecords+1]int
  use:=len(borrow)>0&&borrow[0]!=nil&&tmpl==nil
  if use{
   for i:=lo;i<hi;i++{
    if batch[i].size<=0||batch[i].size>stageWindowBytes{use=false;break}
    k:=i-lo
    offsets[k+1]=offsets[k]+int(batch[i].size)+packRecordHeaderSize
   }
  }
  if use{
   n:=offsets[hi-lo]
   if cap(slabs[slot])<n{slabs[slot]=make([]byte,n);ma1828Bytes.Add(int64(n))}
   slabs[slot]=slabs[slot][:n]
  }''')
sub('r.data, r.err = read(batch[lo+k].sum)','''if use{
    buf:=slabs[slot][offsets[k]:offsets[k+1]:offsets[k+1]]
    r.data,r.err=borrow[0](batch[lo+k].sum,buf)
   }else{r.data,r.err=read(batch[lo+k].sum)}''')
sub('''lo   int
		recs []stagedRecord''','''lo int
  slot int
  recs []stagedRecord''')
sub('start := func(lo int) <-chan window {','start:=func(lo,slot int)<-chan window{')
sub('ch <- window{lo, prepare(lo, hi)}','ch<-window{lo,slot,prepare(lo,hi,slot)}')
sub('pending = start(0)','pending=start(0,0)')
sub('pending = start(next)','pending=start(next,1-w.slot)')
s=s[:a]+x+s[b:]
a=s.index('func (s *Store) carryLivePacksOnce');b=s.index('func repackStore(',a)
x=s[a:b]
sub('read := func(sum [32]byte) ([]byte, error) { return s.casReadExcluding(sum, nil) }','''read := func(sum [32]byte) ([]byte, error) { return s.casReadExcluding(sum, nil) }
 var stageBorrow func([32]byte,[]byte)([]byte,error)''')
sub('''defer local.close()
			read =''','''defer local.close()
   if ma1828Mode {
    stageBorrow=func(sum [32]byte, buf []byte)([]byte,error){
     h:=packHandles{fds:local,verifyScratch:&buf}
     defer h.close()
     return s.casReadH(sum,nil,&h)
    }
   }
			read =''')
sub('s.stagePackWithin(pl.t, batch, read, abort, comp, stageRemaining, enc.checkpoint, &hash)','s.stagePackWithin(pl.t,batch,read,abort,comp,stageRemaining,enc.checkpoint,&hash,stageBorrow)')
s=s[:a]+x+s[b:]
s+='\nvar ma1828Mode bool\nvar ma1828Bytes atomic.Int64\n'
p.write_text(s)
