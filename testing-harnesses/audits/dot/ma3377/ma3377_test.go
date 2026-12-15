package main
import(
 "bytes"
 "fmt"
 "os"
 "reflect"
 "runtime"
 "testing"
 "time"
)
func TestMA3377OrdinaryDecodePrice(t *testing.T){
 wide,rounds:=4096,6
 if os.Getenv("MA3377_RACE")=="1"{wide,rounds=512,1}
 dir,s:=pruneFixture(t,[]string{"short","wide"},32)
 for i:=32;i<wide;i++{mustPutObject(t,s,"b","wide",[]byte(fmt.Sprintf("wide natural archive version %d",i+1)),"text/plain",nil)}
 mustOK(t,s.nsConsolidate(true))
 mustOK(t,s.Close())
 s,e:=OpenStore(dir);mustOK(t,e);defer s.Close()
 for _,c:=range []struct{key string; versions,repeats int}{{"short",32,256},{"wide",wide,8}}{
  if rounds==1{c.repeats=2}
  t.Run(c.key,func(t *testing.T){
   s.mu.Lock()
   ok:=s.ns.gen!=nil&&s.ns.gen.meta.Published
   g:=s.ns.gen
   body,found,e:=s.ns.hist.get(nsKey("b",c.key))
   payload:=bytes.Clone(body)
   s.mu.Unlock()
   mustOK(t,e)
   if !ok||!found{t.Fatal("not a published history row",c.key)}
   want,e:=g.ma3377LegacyDecode(payload);mustOK(t,e)
   if len(want)!=c.versions{t.Fatal("unexpected published version count",len(want),c.versions)}
   for round:=range rounds{
    order:=[]string{"legacy","shared","shared","legacy"}
    if round%2!=0{order=[]string{"shared","legacy","legacy","shared"}}
    for pos,arm:=range order{
     decode:=g.ma3377LegacyDecode
     if arm=="shared"{decode=g.decodeHistory}
     equal,e:=decode(payload);mustOK(t,e)
     if !reflect.DeepEqual(equal,want){t.Fatal("decoded metadata changed",arm)}
     runtime.GC()
     var before,after runtime.MemStats
     runtime.ReadMemStats(&before)
     start:=time.Now()
     count:=0
     for range c.repeats{
      rows,e:=decode(payload)
      if e!=nil{t.Fatal(e)}
      count+=len(rows)
     }
     ns:=time.Since(start).Nanoseconds()
     runtime.ReadMemStats(&after)
     if count!=c.repeats*c.versions{t.Fatal("wrong decoded rows",count)}
     t.Logf("MA3377 sample key=%s versions=%d around=%d slot=%d arm=%s repeats=%d ns=%d allocated=%d",c.key,c.versions,round,pos,arm,c.repeats,ns,after.TotalAlloc-before.TotalAlloc)
    }
   }
  })
 }
 t.Log("MA3377 exact old and shared decoders of genuine published point payloads")
}
