"""BU lab. Share identical response handling, vary the gate. AP bypasses,
AXH holds back one processor, full admits one piece per P, BU uses feedback.
The waiting duration includes scheduler delay until a waiter runs."""
from pathlib import Path
import sys
d,src,lab=map(Path,sys.argv[1:])
s=src.read_text()
def sub(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b)
sub('type readGate struct {','''var gateMode=os.Getenv("TURN_POLICY")
var gateGrants,gateQueue,gateNS,gateHints,gateHeld,gateClipped,gateNoLead atomic.Int64
type readGate struct {''')
sub('g.slots = make(chan struct{}, runtime.GOMAXPROCS(0))','''width:=runtime.GOMAXPROCS(0)
 if gateMode=="AXH"{width=max(1,width-1)}
 g.slots=make(chan struct{},width)''')
sub('g.short.Store(true)','gateHints.Add(1); if gateMode=="BU"{g.short.Store(true)}')
sub('g.reserved = true','gateHeld.Add(1);g.reserved = true')
sub('g.waiting.Add(1)','''gateQueue.Add(1)
 t0:=time.Now()
 defer func(){gateNS.Add(time.Since(t0).Nanoseconds())}()
 g.waiting.Add(1)''')
sub('defer g.leave()','gateGrants.Add(1);defer g.leave()')
sub('if rd == nil && rng.end-rng.start+1 > authLongFree && remoteBodyCount.Load() == 0 {','if gateMode!="AP" && rd == nil && rng.end-rng.start+1 > authLongFree && remoteBodyCount.Load() == 0 {')
sub('if p.s.demand.waiting.Load() > 0 && remoteBodyCount.Load() == 0 {','if p.s.demand.waiting.Load() > 0 && remoteBodyCount.Load() == 0 {gateClipped.Add(1)')
sub('if s != nil && s.demand.waiting.Load() != 0 {','if s != nil && s.demand.waiting.Load() != 0 {gateNoLead.Add(1)')
(d/'zeros3.go').write_text(s)
s=lab.read_text()
sub('"net/http/httptest"','"net/http/httptest";"net/http"')
sub('ts := httptest.NewServer(srv)','''var active sync.WaitGroup
 switch gateMode{case "AP","AXH","full","BU":default:t.Fatal("invalid policy")}
 ts:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
 active.Add(1)
 defer active.Done()
 srv.ServeHTTP(w,r)
 }))''')
sub('before := current()', '''g0,q0,ns0,h0,r0,c0,l0:=gateGrants.Load(),gateQueue.Load(),gateNS.Load(),gateHints.Load(),gateHeld.Load(),gateClipped.Load(),gateNoLead.Load()
 before := current()''')
sub('after := current()', '''active.Wait()
 g:=&l.s.demand
 if g.waiting.Load()!=0 || g.reserved || len(g.slots)!=0 || authLongHeld.Load()!=0 || l.s.pipeStreams.Load()!=0 {t.Fatal("not drained")}
 fmt.Printf("turn=%s mode=%s width=%d grants=%d queued=%d durationNS=%d arrivals=%d deferred=%d clipped=%d noLead=%d\\n",spec,gateMode,cap(g.slots),gateGrants.Load()-g0,gateQueue.Load()-q0,gateNS.Load()-ns0,gateHints.Load()-h0,gateHeld.Load()-r0,gateClipped.Load()-c0,gateNoLead.Load()-l0)
 after := current()''')
(d/'zeros3_astra_lab_test.go').write_text(s)
