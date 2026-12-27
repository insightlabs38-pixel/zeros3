"""Lab-only mix of AXG service and BR. BJ skips splice, BR enables it
and AXG also takes a slot at piece demand. Handler plumbing is common."""
from pathlib import Path
import sys
p=Path(sys.argv[1])
s=(p/'zeros3.go').read_text()
def sub(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b)
a='type readGate struct {'
sub(a,'''var turnPolicy atomic.Value
func init(){turnPolicy.Store("AXG")}
var turnWait,turnNs,turnGranted,turnPlan atomic.Int64
'''+a)
a='if rd == nil && rng.end-rng.start+1 > authLongFree && remoteBodyCount.Load() == 0 {'
sub(a,'if turnPolicy.Load()=="AXG" && '+a[3:])
a='g.waiting.Add(1)'
sub(a,a+'''
 turnWait.Add(1)
 start:=time.Now()
 defer func(){turnNs.Add(time.Since(start).Nanoseconds())}()''')
sub('defer g.leave()','turnGranted.Add(1);defer g.leave()')
a='if exts, plan = route.splice(exts, i, at, size); plan.copies != nil {'
sub(a,'''if turnPolicy.Load()!="BJ"{exts,plan=route.splice(exts,i,at,size)}
if plan.copies!=nil{
 turnPlan.Add(size)''')
(p/'zeros3.go').write_text(s)
s=Path(sys.argv[2]).read_text()
sub('"net/http/httptest"','"net/http/httptest";"net/http"')
sub('ts := httptest.NewServer(srv)','''var active sync.WaitGroup
 ts:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
 active.Add(1)
 defer active.Done()
 srv.ServeHTTP(w,r)
 }))''')
a='for _, spec := range strings.Fields(os.Getenv("CASES")) {'
sub(a,'''ticks:=func()(total,steal int64){
  q,e:=os.ReadFile("/proc/stat")
  if e!=nil{t.Fatal(e)}
  f:=strings.Fields(strings.SplitN(string(q),"\\n",2)[0])
  for i:=1;i<=8;i++{
    v,e:=strconv.ParseInt(f[i],10,64)
    if e!=nil{t.Fatal(e)}
    total+=v
    if i==8{steal=v}
  }
  return
}
for i, arg:=range strings.Fields(os.Getenv("CASES")){
  mode,spec,ok:=strings.Cut(arg,":")
  if !ok || (mode!="BJ"&&mode!="BR"&&mode!="AXG"){t.Fatal(arg)}
  turnPolicy.Store(mode)
  fmt.Printf("block=%d position=%d arm=%s\\n",i/3,i%3,mode)
  w0,tw0,g0,p0:=turnWait.Load(),turnNs.Load(),turnGranted.Load(),turnPlan.Load()
  n0,s0:=ticks()''')
a='after := current()'
sub(a,'''active.Wait()
 if authLongHeld.Load()!=0 || authLongBusy.Load()!=0 || l.s.demand.waiting.Load()!=0 || len(l.s.demand.slots)!=0 || l.s.pipeStreams.Load()!=0 {t.Fatal("resources held")}
 n1,s1:=ticks()
 fmt.Printf("ticks=%d steal=%d\\n",n1-n0,s1-s0)
 fmt.Printf("grants=%d waited=%d waitNs=%d routedB=%d\\n",turnGranted.Load()-g0,turnWait.Load()-w0,turnNs.Load()-tw0,turnPlan.Load()-p0)
 '''+a)
(p/'zeros3_astra_lab_test.go').write_text(s)
