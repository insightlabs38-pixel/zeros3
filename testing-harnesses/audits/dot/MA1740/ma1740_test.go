package main
import(
 "bytes"
 "fmt"
 "net/http"
 "net/http/httptest"
 "os"
 "reflect"
 "runtime"
 "testing"
 "time"
)
func TestMA1740AuthoritySummaryLifetime(t *testing.T){
 g1CDCSpecific(t,"cdcbaseline")
 ma1739MarkState=true
 defer func(){ma1739MarkState=false}()
 defer func(){ma1740Summary=false}()
 for _,n:=range []int{0,192}{
  t.Run(fmt.Sprint(n),func(t *testing.T){
   l:=b5Family(t);defer l.close()
   s:=l.s
   source,e:=os.ReadFile("../tmp/rev0-file0");mustOK(t,e)
   for i:=range n{
    name:=fmt.Sprintf("pin-%03d",i)
    off:=i*25109%(len(source)-(512<<10))
    l.put(name,source[off:off+(512<<10)])
    _,m,e:=s.HeadObject("b",name);mustOK(t,e)
    sha,e:=decodeHexSHA256(m.ObjectSHA256);mustOK(t,e)
    mustOK(t,s.authEnsurePin(&authObj{sha:sha,man:m,bucket:"b",key:name}))
   }
   ma1740Summary=false
   old,e:=s.computeReachability(false);mustOK(t,e)
   if !old.OK()||old.AuthPins<n+1||old.AuthDeltas<2{t.Fatalf("authority fixture not exercised, pins=%d deltas=%d",old.AuthPins,old.AuthDeltas)}
   h,signer:=newTestServerAndSignerFor(t,s)
   for pair:=range 7{
    for step:=range 2{
     arm:=(pair+step)%2
     ma1740Summary=arm==1
     var a,b runtime.MemStats
     runtime.ReadMemStats(&a);t0:=time.Now()
     got,e:=s.computeReachability(false)
     ns:=time.Since(t0).Nanoseconds();runtime.ReadMemStats(&b)
     mustOK(t,e)
     // Internal digest tables use different row orders when maps are enumerated.
     // Compare their exact keyed contents before comparing every report field.
     same:=func(x,y *digestTable)bool {
      if x==nil||y==nil{return x==y}
      if x.len()!=y.len(){return false}
      for i,key:=range x.keys{j:=y.find(key);if j<0||x.lens[i]!=y.lens[j]{return false}}
      return true
     }
     matched:=same(old.tbl,got.tbl)&&same(old.manTbl,got.manTbl)
     before,after:=old,got
     before.tbl,before.manTbl,after.tbl,after.manTbl=nil,nil,nil,nil
     if !matched||!reflect.DeepEqual(before,after){
      var fields []string
      a,b:=reflect.ValueOf(before),reflect.ValueOf(after)
      for i:=range a.NumField(){if a.Field(i).CanInterface()&&!reflect.DeepEqual(a.Field(i).Interface(),b.Field(i).Interface()){fields=append(fields,a.Type().Field(i).Name)}}
      t.Fatalf("authority report differs arm=%d tables=%v fields=%v",arm,matched,fields)
     }
     uri:="/b/k/v0"
     q:=httptest.NewRequest(http.MethodGet,uri,nil)
     q.Header.Set("Range","bytes=4097-8192")
     signTestRequest(t,q,signer,uri,"",nil,time.Now(),nil)
     w:=httptest.NewRecorder();h.ServeHTTP(w,q)
     if w.Code!=206||!bytes.Equal(w.Body.Bytes(),l.want["k/v0"][4097:8193]){t.Fatal("authority reads changed")}
     t.Logf("MA1740 row added_pins=%d pair=%d arm=%d ns=%d allocated=%d allocations=%d pins=%d deltas=%d chunks=%d",n,pair,arm,ns,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,got.AuthPins,got.AuthDeltas,got.ChunksChecked)
    }
   }
  })
 }
}
