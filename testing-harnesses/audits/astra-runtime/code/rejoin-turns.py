"""0/3 EP, 1 serial with stream accounting, 2 EX. Charge capacity
from acquisition until return. Exclude idle pools. Observe concurrent
occupancy directly, never add separate maxima."""
from pathlib import Path
import sys
d,src=map(Path,sys.argv[1:])
s=(src/'zeros3.go').read_text()
def sub(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b)
keys='pipeline jobs workerB inlineB switched serialB align suffixB reusedB allShared inflated pageB wireB arenaB active high livePage highPage liveWire highWire liveArena highArena'.split()
sub('type packRunLoan struct {','''var rejoinPolicy atomic.Int32
var fm struct{'''+','.join(keys)+''' atomic.Int64}
func trackRun(now,high *atomic.Int64,n int64){
   v:=now.Add(n)
   for peak:=high.Load();peak<v;peak=high.Load(){if high.CompareAndSwap(peak,v){break}}
}
func sizeRun(pool *sync.Pool,n int64){
    trackRun(&fm.active,&fm.high,n)
    switch pool{
    case &packRunBufs:
        trackRun(&fm.liveWire,&fm.highWire,n)
        if n>0{fm.wireB.Add(n)}
    case &packRunArenas:
        trackRun(&fm.liveArena,&fm.highArena,n)
        if n>0{fm.arenaB.Add(n)}
    default:
        trackRun(&fm.livePage,&fm.highPage,n)
        if n>0{fm.pageB.Add(n)}
    }
}
type packRunLoan struct {''')
sub('func getRunBuf(pool *sync.Pool, size, limit int) []byte {','''func getRunBuf(pool *sync.Pool,size,limit int)(b []byte){
 defer func(){sizeRun(pool,int64(cap(b)))}()''')
sub('func putRunBuf(pool *sync.Pool, b []byte) {','func putRunBuf(pool *sync.Pool,b []byte){sizeRun(pool,-int64(cap(b)))')
sub('serialBuffers.Put(b)','sizeRun(nil,-int64(cap(b)));serialBuffers.Put(b)')
sub('p.buf = new(serialBuffer)\n\t\t\t\t\t}', 'p.buf=new(serialBuffer)};sizeRun(nil,int64(cap(p.buf)))')

sub('if s.pipeStreams.Add(1) <= pipeStreamLimit {','if s.pipeStreams.Add(1)<=pipeStreamLimit && rejoinPolicy.Load()!=1{fm.pipeline.Add(1)')
sub('p.jobs <- t','fm.jobs.Add(1);fm.workerB.Add(t.bytes);p.jobs<-t')
sub('m.prefixOnly = prefix &&','m.prefixOnly=rejoinPolicy.Load()==2 && prefix&&')
sub('return p.cur != nil && p.cur.demand != nil &&','return rejoinPolicy.Load()==2 && p.cur!=nil && p.cur.demand!=nil &&')
sub('p.plan.bad = m.bad','p.plan.bad=m.bad;fm.inlineB.Add(int64(len(b)))')
sub('p.plan.recoverBoundary = true','p.plan.recoverBoundary=true;fm.switched.Add(1)')
sub('data, err := p.plan.next()','''data,err:=p.plan.next()
  if err==nil{fm.serialB.Add(int64(len(data)));if p.plan.suffix{fm.suffixB.Add(int64(len(data)))}}''')
sub('m.suffix = true','m.suffix=true;fm.align.Add(1)')
sub('return r.data, nil','''fm.allShared.Add(int64(len(r.data)))
 if m.suffix{fm.reusedB.Add(int64(len(r.data)))}
 return r.data,nil''')
sub('if r.decoded += int(l.logical);','if l.codec!=packCodecRaw{fm.inflated.Add(int64(l.logical))};if r.decoded+=int(l.logical);')
(d/'zeros3.go').write_text(s)
s=(d/'lab.go').read_text()
sub('for _, spec := range strings.Fields(os.Getenv("CASES")) {','''for _,spec:=range strings.Fields(os.Getenv("CASES")){
 for block,perm:=range []string{"0132","1203","2310","3021","2310","3021","0132","1203"}{
  for turn,mode:=range perm{
   rejoinPolicy.Store(int32(mode-'0'))
   '''+'\n'.join('fm.'+k+'.Store(0)' for k in keys)+'''
   fmt.Printf("block=%d turn=%d mode=%c spec=%s\\n",block,turn,mode,spec)''')
sub('active.Wait()', '''active.Wait()
    if l.s.pipeStreams.Load()!=0 || len(blockDecodeHelpers)!=0 || authLongHeld.Load()!=0{t.Fatal("outstanding loans")}
    for i:=range l.s.runInterest{if l.s.runInterest[i].Load()!=0{t.Fatal("interest leak")}}
    for i:=range l.s.serialRuns{
        if l.s.serialRuns[i].current!=nil||l.s.rangeRuns[i].current!=nil{t.Fatal("directory leak")}
    }
    fmt.Printf("cursor '''+' '.join(k+'=%d' for k in keys)+'\\n",'+','.join('fm.'+k+'.Load()' for k in keys)+''')
    if fm.active.Load()!=0||fm.liveArena.Load()!=0||fm.liveWire.Load()!=0||fm.livePage.Load()!=0{t.Fatal("buffer leak")}''')
(d/'lab.go').write_text(s.rstrip()+'\n}\n}\n')
