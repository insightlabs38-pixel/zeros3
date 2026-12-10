from pathlib import Path
s=Path("ma888/src/ma888_test.go").read_text().replace("ma888","ma891").replace("MA888","MA891")
s=s.replace("TestMA891DF64MixedFormatSSTCachePressure","TestMA891DF64SignedSSTPeerLatency")
s=s.replace('"fmt"','"fmt"\n "io"\n "net/http"\n "net/http/httptest"\n "sort"')
i=s.index("for _, capMiB := range")
s=s[:i]+'''cred:=Credentials{AccessKeyID:"MA891_LOCAL_FIXTURE",SecretAccessKey:"local-generated-fixture-secret-only"}
 sg:=testSigner{accessKey:cred.AccessKeyID,secretKey:cred.SecretAccessKey,region:"us-east-1"}
 srv:=httptest.NewServer(NewServer(l.s,cred,"us-east-1"));defer srv.Close()
 client:=srv.Client()
 type check struct{ req *http.Request; body []byte; contentRange string }
 payload:=func(k,idx,n int)check{
  o:=objs[k]
  w:=min(n,len(o.data)-1)
  lo:=(idx*22961)%(len(o.data)-w)
  rq:=mustSignedRequest(t,sg,http.MethodGet,srv.URL+"/b/"+o.name,nil)
  rq.Header.Set("Range",fmt.Sprintf("bytes=%d-%d",lo,lo+w-1))
  return check{rq,o.data[lo:lo+w],fmt.Sprintf("bytes %d-%d/%d",lo,lo+w-1,len(o.data))}
 }
 type result struct{ lat []int64;err error }
 run:=func(in []check,start <-chan struct{},out chan<- result){
  <-start
  z:=result{lat:make([]int64,0,len(in))}
  defer func(){out<-z}()
  for _,a:=range in{
   w:=time.Now();rsp,e:=client.Do(a.req)
   if e!=nil{z.err=e;return}
   b,e:=io.ReadAll(rsp.Body);rsp.Body.Close()
   if e!=nil{z.err=e;return}
   if !bytes.Equal(b,a.body)||rsp.StatusCode!=206||rsp.ContentLength!=int64(len(a.body))||rsp.Header.Get("Content-Range")!=a.contentRange {
    z.err=fmt.Errorf("signed peer response differs on %s",a.req.URL.Path)
    return
   }
   z.lat=append(z.lat,time.Since(w).Microseconds())
  }
 }
 quant:=func(xs []int64)(int64,int64){
  if len(xs)==0{return 0,0}
  sort.Slice(xs,func(i,j int)bool{return xs[i]<xs[j]})
  return xs[len(xs)/2],xs[(95*len(xs)+99)/100-1]
 }
 for _,capMiB:=range []int{8,16,96}{for _,lane:=range []string{"cyclic","changing","peer-only"}{
  t.Run(fmt.Sprintf("%d/%s",capMiB,lane),func(t *testing.T){
   for r:=range 7{for j:=range 2{
    arm:=(r+j)%2
    c:=newRepReadCache(int64(capMiB)<<20);l.s.rep.rc.Store(c)
    ma891Enabled.Store(arm==1)
    for i:=range 8{read(i%2,i)}
    read(ns,2)
    read(ns+1,5)
    var si,pi []check
    for i:=range 48 {
     if lane!="peer-only" {
      k:=(i+r)%ns
      if lane=="changing" {k=1;if i>=24{k=0}}
      si=append(si,payload(k,i,4096))
     }
     j:=ns+(3*i+r)%(len(objs)-ns)
     w:=4096;if i%4==3{w=65536}
     pi=append(pi,payload(j,i,w))
    }
    runtime.GC();var mm,zz runtime.MemStats;runtime.ReadMemStats(&mm)
    native,h,m:=l.s.rep.rangeReads.Load(),ma891Hits.Load(),ma891Misses.Load()
    start:=make(chan struct{});sOut:=make(chan result,1);pOut:=make(chan result,1)
    go run(si,start,sOut);go run(pi,start,pOut)
    cpu,w:=ma891CPU(),time.Now();close(start)
    sr,pr:=<-sOut,<-pOut
    dc,dw:=ma891CPU()-cpu,time.Since(w).Microseconds();runtime.ReadMemStats(&zz)
    mustOK(t,sr.err);mustOK(t,pr.err)
    if l.s.rep.rangeReads.Load()-native!=int64(len(si)+len(pi)) || (arm==1 && ma891Hits.Load()-h+ma891Misses.Load()-m!=int64(len(si))) {t.Fatal("native counters differ")}
    sm,st:=quant(sr.lat);pm,pt:=quant(pr.lat)
    c.mu.Lock()
    var plan int64
    for _,e:=range c.derived{if _,ok:=e.v.(*repSSRecipe);ok{plan+=e.cost}}
    reps,total:=len(c.reps),c.cost
    c.mu.Unlock()
    if total>int64(capMiB)<<20||plan>int64(capMiB)<<18{t.Fatal("cache budget crossed")}
    t.Logf("MA891 cap=%d lane=%s r=%d arm=%d cpu=%d wall=%d B=%d N=%d sst=%d peers=%d sst50=%d sst95=%d peer50=%d peer95=%d hits=%d plan=%d reps=%d",capMiB,lane,r,arm,dc,dw,zz.TotalAlloc-mm.TotalAlloc,zz.Mallocs-mm.Mallocs,len(si),len(pi),sm,st,pm,pt,ma891Hits.Load()-h,plan,reps)
   }}
  })
 }}
 ma891Enabled.Store(false)
}
'''
Path("ma891/src/ma891_test.go").write_text(s)
