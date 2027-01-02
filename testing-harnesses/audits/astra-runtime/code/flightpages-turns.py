"""0/3 CF bypasses, 1 flight-private, 2 published. Charge capacity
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
keys='flights seats plans direct detached workers serial suffixB flightB allShared inflated pageB wireB arenaB active high livePage highPage liveWire highWire liveArena highArena'.split()
sub('type packRunLoan struct {','''var flightPolicy atomic.Int32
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
sub('a.installPages(r)','''fm.flights.Add(1);fm.seats.Add(a.refs.Load())
 if mode:=flightPolicy.Load();mode==1||mode==2{a.installPages(r)}''')
sub('m.joinSerial()\n\tif m.group == nil {','''fm.plans.Add(1)
 if flightPolicy.Load()==2{m.joinSerial()}
 if m.group==nil{
 fm.detached.Add(1)''')
sub('if m.flight {','if m.flight {fm.direct.Add(1)')
sub('r.decodeFlight(a, sums, locs, out, errs)','fm.workers.Add(1);r.decodeFlight(a,sums,locs,out,errs)')
sub('m.group = a.pages.group\n\t\treturn','m.group=a.pages.group;fm.serial.Add(1);return')
sub('rest = r.scratch(n)','fm.suffixB.Add(int64(n));rest=r.scratch(n)')
sub('return r.data, nil, true','''fm.allShared.Add(int64(len(r.data)))
 if a:=m.pr.loan;a!=nil&&a.pages!=nil{fm.flightB.Add(int64(len(r.data)))}
 return r.data,nil,true''')
sub('if r.decoded += int(l.logical);','if l.codec!=packCodecRaw{fm.inflated.Add(int64(l.logical))};if r.decoded+=int(l.logical);')
(d/'zeros3.go').write_text(s)
s=(d/'lab.go').read_text()
sub('for _, spec := range strings.Fields(os.Getenv("CASES")) {','''for _,spec:=range strings.Fields(os.Getenv("CASES")){
 for block,perm:=range []string{"0132","1203","2310","3021","2310","3021","0132","1203"}{
  for turn,mode:=range perm{
   flightPolicy.Store(int32(mode-'0'))
   '''+'\n'.join('fm.'+k+'.Store(0)' for k in keys)+'''
   fmt.Printf("block=%d turn=%d mode=%c spec=%s\\n",block,turn,mode,spec)''')
sub('active.Wait()', '''active.Wait()
    for i:=range l.s.serialRuns{
        if l.s.serialRuns[i].current!=nil||l.s.rangeRuns[i].current!=nil{t.Fatal("directory leak")}
    }
    fmt.Printf("flight '''+' '.join(k+'=%d' for k in keys)+'\\n",'+','.join('fm.'+k+'.Load()' for k in keys)+''')
    if fm.active.Load()!=0||fm.liveArena.Load()!=0||fm.liveWire.Load()!=0||fm.livePage.Load()!=0{t.Fatal("buffer leak")}''')
(d/'lab.go').write_text(s.rstrip()+'\n}\n}\n')
