package main
import("bytes";"fmt";"io";"maps";"net/http";"net/http/httptest";"runtime";"slices";"strings";"testing")

func lr435Throttles(c *chunkCache)string{
 var x []string
 for i:=range c.shards{x=append(x,fmt.Sprint(c.shards[i].throttle.Load()))}
 return strings.Join(x,"")
}

func TestLR435FeedbackUnderPressure(t *testing.T){
 l:=authHistoryLab(t,70,4,3<<20)
 defer l.close()
 l.migrate(AuthPolicy{AllowDelta:true,NoReadCost:true})
 l.reclaim()
 defer func(v bool){authPrefetch=v}(authPrefetch)
 authPrefetch=true
 defer ma1159Toggle.Store(false)
 keys:=slices.Sorted(maps.Keys(l.want))
 fallback:=l.s.auth.fallbacks.Load()
 for _,cap:=range []int64{2<<20,4<<20}{
  for r,order:=range [4][2]bool{{false,true},{true,false},{false,true},{true,false}}{
   for _,fixed:=range order{
    ma1159Toggle.Store(fixed)
    l.s.ccache=newChunkCache(cap)
    mySrv,signer:=newTestServerAndSignerFor(t,l.s)
    srv:=httptest.NewServer(mySrv)
    t.Cleanup(srv.Close)
    runtime.GC()
    var a,b runtime.MemStats
    runtime.ReadMemStats(&a)
    cpu:=ma1159CPU()
    // Four adjoining phases deliberately retain state, unlike MA1159's purges.
    // Hot phases hit a small repeated set; scan phases widen the offsets/keys.
    for phase:=0;phase<4;phase++{
     for i:=0;i<192;i++{
      n:=128<<10
      if i%4==0{n=4096}
      key:=keys[i%len(keys)]
      d:=l.want[key]
      p:=(r*7221+i*132017+phase*19637)%(len(d)-n)
      if phase%2==1{p=(r*4633+(i%6)*12997)%(len(d)-n)}
      headers:=map[string]string{"Range":fmt.Sprintf("bytes=%d-%d",p,p+n-1)}
      response:=doSignedRequest(t,srv.Client(),srv.URL,signer,"GET","/b/"+key,nil,headers)
      b,e:=io.ReadAll(response.Body);response.Body.Close();mustOK(t,e)
      if response.StatusCode!=http.StatusPartialContent||!bytes.Equal(b,d[p:p+n]){t.Fatal("feedback signed bytes differ",cap,r,fixed,phase,i)}
     }
     st:=l.s.ccache.stats()
     t.Logf("cap=%d round=%d variant=%v phase=%d lookups=%d hits=%d misses=%d admits=%d evictions=%d peak=%d throttles=%s",
      cap,r,fixed,phase,st.Hits+st.Misses,st.Hits,st.Misses,st.Admits,st.Evictions,st.MaxThrottle,lr435Throttles(l.s.ccache))
    }
    cpu=ma1159CPU()-cpu
    srv.Close()
    runtime.ReadMemStats(&b)
    st:=l.s.ccache.stats()
    if st.Admits==0||st.Hits==0{t.Fatal("no contention in fixture",cap,st)}
    t.Logf("cap=%d round=%d variant=%v signed=768 cpu=%d alloc=%d admits=%d evictions=%d peak=%d throttles=%s",cap,r,fixed,cpu,b.TotalAlloc-a.TotalAlloc,st.Admits,st.Evictions,st.MaxThrottle,lr435Throttles(l.s.ccache))
   }
  }
 }
 if l.s.auth.fallbacks.Load()!=fallback{t.Fatal("signed fallback")}
 l.verifyOK("latest adaptive chunk cache phase replay")
}
