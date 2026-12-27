"""Use the same nested 3611 KiB history range and physical packs as BPT.
Only the lab changes. Check for outstanding engine reservations after
all clients and handlers have finished, including short transfers."""
from pathlib import Path
import sys
out,lab=map(Path,sys.argv[1:])
def sub(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b)
s=lab.read_text()
sub('l := newAuthLab(t)', '''l := newAuthLab(t)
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
sub('ts := httptest.NewServer(handler)', """var active sync.WaitGroup
 ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  active.Add(1);defer active.Done()
  handler.ServeHTTP(w,r)
 }))""")
sub('bg.Wait()',"""bg.Wait()
 active.Wait()
 if authLongHeld.Load()!=0 || l.s.pipeStreams.Load()!=0 || authLongBusy.Load()!=0 {t.Fatal("unsettled reservations")}""")
sub('before := current()', '''g0,b0,d0:=counter("OutputGroups"),counter("OutputCharged"),counter("OutputRefused")
 r0,l0,c0:=counter("OutputReaders"),counter("OutputBytes"),counter("OutputCapacity")
 before := current()''')
sub('after := current()', '''after := current()
 fmt.Printf("cohort=%s shares=%d logical=%d capacities=%d groups=%d charged=%d refused=%d\\n",spec,counter("OutputReaders")-r0,counter("OutputBytes")-l0,counter("OutputCapacity")-c0,counter("OutputGroups")-g0,counter("OutputCharged")-b0,counter("OutputRefused")-d0)''')
out.write_text(s)
