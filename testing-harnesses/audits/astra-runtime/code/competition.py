"""Lab only. Split actual class capacity from deferral under the shared
budget. Identical executable, alternate startup policy. Count output
checkouts from allocation/pool until return and reconstruction refusals.
The history is admitted and reclaimed before packing the other objects."""
from pathlib import Path
import sys
out,stage,lab=map(Path,sys.argv[1:])
s=(stage/'zeros3.go').read_text()
def sub(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b)
sub('var packRunArenas [5]sync.Pool','''var packRunArenas [5]sync.Pool
var oldRunArenas sync.Pool
var compMode=os.Getenv("OUTPUT_POLICY")
var compNow, compHigh, compWindowRefused, compWindowTaken, compDeferred, compJobs, compPeak atomic.Int64
func compMark(live,high *atomic.Int64,n int64) {
 used:=live.Add(n)
 for h:=high.Load();used>h;h=high.Load(){if high.CompareAndSwap(h,used){break}}
}
''')
sub('func putPackOutput(b []byte) {','''func putPackOutput(b []byte) {
 compNow.Add(-int64(cap(b)))
 if compMode=="base" {putRunBuf(&oldRunArenas,b);return}''')
sub('func getPackOutput(n int) []byte {','''func getPackOutput(n int) []byte {
 var b []byte
 if compMode=="base" {b=getRunBuf(&oldRunArenas,n,packRunMaxLogical)}else{b=compSized(n)}
 compMark(&compNow,&compHigh,int64(cap(b)))
 return b
}
func compSized(n int) []byte {''')
sub('if len(t.locs) > 1 && remoteBodyCount.Load() == 0 {','if compMode=="stage" && len(t.locs) > 1 && remoteBodyCount.Load() == 0 {')
sub('t.pending = &w','compDeferred.Add(int64(n)); t.pending = &w')
sub('p.inflight += t.bytes','compMark(&compJobs,&compPeak,1);p.inflight += t.bytes')
sub('p.inflight -= t.bytes','compJobs.Add(-1);p.inflight -= t.bytes')
sub('if k > 0 && !reserveBudget(&authLongHeld, k, authLongBudget) {\n\t\treturn false\n\t}', '''if k>0 {
 if !reserveBudget(&authLongHeld,k,authLongBudget){compWindowRefused.Add(1);return false}
 compWindowTaken.Add(1)
 }''')
(out/'zeros3.go').write_text(s)
s=lab.read_text()
sub('l := newAuthLab(t)', '''l := newAuthLab(t)
 if compMode!="base" && compMode!="class" && compMode!="stage" {t.Fatal("unknown arm")}
 if os.Getenv("AUTH")!=""{
  for i,b:=range authHistory(871,5,4719017){l.put(fmt.Sprintf("hist%d",i),b)}
  l.reclaim()
  rep:=l.migrate(AuthPolicy{MaxDepth:2,MinSaving:0.05})
  if rep.Admitted<4{t.Fatal("admission",rep.Admitted)}
  l.reclaim()
  fmt.Printf("migrated=%d pinned=%d\\n",rep.Admitted,rep.Pinned)
 }''')
sub('tr := new(packTrace)', '''if os.Getenv("AUTH")!=""{
  rec,err:=l.s.authLoad(sha256.Sum256(l.want["hist4"]))
  mustOK(t,err)
  if rec==nil{t.Fatal("missing history")}
  fmt.Printf("history4=%d depth=%d bases=%d\\n",rec.Form,rec.Depth,len(rec.Bases))
 }
 tr := new(packTrace)''')
sub('width = 2033 << 10','width = 3611 << 10')
sub('before := current()', '''compPeak.Store(compJobs.Load())
 compHigh.Store(compNow.Load())
 refused,taken,def:=compWindowRefused.Load(),compWindowTaken.Load(),compDeferred.Load()
 before := current()''')
sub('after := current()', '''after := current()
 fmt.Printf("capacity=%s mode=%s peakB=%d endB=%d peakTasks=%d endTasks=%d deferredB=%d windowGrants=%d windowRefusals=%d endHeld=%d\\n",spec,compMode,compHigh.Load(),compNow.Load(),compPeak.Load(),compJobs.Load(),compDeferred.Load()-def,compWindowTaken.Load()-taken,compWindowRefused.Load()-refused,authLongHeld.Load())''')
# Handler cleanup must finish before inspecting final credit counters.
sub('ts := httptest.NewServer(handler)', '''var active sync.WaitGroup
 if preview!=0 {t.Fatal("full transfers only")}
 ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  active.Add(1);defer active.Done()
  handler.ServeHTTP(w,r)
 }))''')
sub('bg.Wait()','''bg.Wait()
 active.Wait()
 if compNow.Load()!=0 || compJobs.Load()!=0 || authLongHeld.Load()!=0 || l.s.pipeStreams.Load()!=0 {t.Fatal("unsettled reservations")}''')
(out/'lab.go').write_text(s)
