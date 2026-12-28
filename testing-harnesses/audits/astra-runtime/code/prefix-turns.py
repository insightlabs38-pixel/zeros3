"""Same-image discrimination over CI. Reset only the window cache between
blocks after requests and handlers drain. Real signed warmups, natural age.
0 declines prefix dispatch but retains the same cache contents. 1 uses CI.
2 serializes digest work on checked whole-prefix hits. Never hold the lane
over a fetch, write or any other lock. No change to any proof or size."""
from pathlib import Path
import sys
d, src = map(Path,sys.argv[1:])
s = (src/'zeros3.go').read_text()
def sub(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b)
sub('type packPrefixReader struct {','''var labMode atomic.Int32
var labHits, labWait, labBusy, labHash, labCPU, labPeak, labNow atomic.Int64
var labTurn sync.Mutex
type packPrefixReader struct {''')
sub('if direct && !bg && authErr == nil', 'if direct && labMode.Load()!=0 && !bg && authErr == nil')
sub('r.hash.Write(b[lo:hi])','''lane:=labMode.Load()==2
    start:=time.Now()
    if lane && !labTurn.TryLock(){
        labBusy.Add(1)
        labTurn.Lock()
    }
    acquired:=time.Now()
    n:=labNow.Add(1)
    r.hash.Write(b[lo:hi])
    labNow.Add(-1)
    end:=time.Now()
    if lane {labTurn.Unlock()}
    for peak:=labPeak.Load();peak<n;peak=labPeak.Load(){
        if labPeak.CompareAndSwap(peak,n){break}
    }
    labHits.Add(1)
    labWait.Add(int64(acquired.Sub(start)))
    labCPU.Add(int64(end.Sub(acquired)))
    labHash.Add(hi-lo)''')
(d/'zeros3.go').write_text(s)
s=(d/'lab.go').read_text()
sub('for _, spec := range strings.Fields(os.Getenv("CASES")) {','''for _, target:=range strings.Fields(os.Getenv("CASES")){
    for order,perm:=range []string{"012","120","201","210","102","021"}{
        w:=l.s.win.Load()
        if w.collecting.Load()!=0 {t.Fatal("window still collecting")}
        l.s.win.Store(newWinCache(w.budget))
        for turn,mode:=range "1"+perm {
            spec:=target
            if turn==0 {spec="exe/0/1/4"}
            labMode.Store(int32(mode-'0'))
            for _,a:=range []*atomic.Int64{&labHits,&labWait,&labBusy,&labHash,&labCPU,&labPeak}{a.Store(0)}
            fmt.Printf("order=%d turn=%d mode=%c spec=%s\\n",order,turn,mode,spec)''')
sub('active.Wait()', '''active.Wait()
    if labNow.Load()!=0 || l.s.win.Load().collecting.Load()!=0 || mode=='2' && labPeak.Load()>1 {t.Fatal("work did not settle")}
    fmt.Printf("digest hits=%d contention=%d queuedNS=%d elapsedNS=%d bytes=%d concurrent=%d\\n",labHits.Load(),labBusy.Load(),labWait.Load(),labCPU.Load(),labHash.Load(),labPeak.Load())''')
assert s.rstrip().endswith('}')
(d/'lab.go').write_text(s.rstrip()+'\n}\n}\n')
