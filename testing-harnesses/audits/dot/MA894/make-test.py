from pathlib import Path
s=Path("ma891/src/ma891_test.go").read_text().replace("ma891","ma894").replace("MA891","MA894")
s=s.replace("TestMA894DF64SignedSSTPeerLatency","TestMA894DF64FixedOfferSSTPeerLatency").replace('"sort"','"sort"\n"sync"')
i=s.index("type result struct")
s=s[:i]+'''type observation struct{ service,total,queue int64;err error }
 type task struct {idx int; due time.Time}
 stream:=func(reqs []check,start time.Time,gap time.Duration,out chan<- []observation){
  obs:=make([]observation,len(reqs));items:=make(chan task,len(reqs))
  var workers sync.WaitGroup
  for range 2 {
   workers.Add(1)
   go func(){
    defer workers.Done()
    for z:=range items {
     a:=reqs[z.idx]
     w:=time.Now()
     rsp,e:=client.Do(a.req)
     if e!=nil {obs[z.idx].err=e;continue}
     b,e:=io.ReadAll(rsp.Body);rsp.Body.Close()
     if e!=nil {obs[z.idx].err=e;continue}
     if !bytes.Equal(b,a.body)||rsp.StatusCode!=206||rsp.ContentLength!=int64(len(a.body))||rsp.Header.Get("Content-Range")!=a.contentRange{
      obs[z.idx].err=fmt.Errorf("signed response differs on %s",a.req.URL.Path);continue
     }
     done:=time.Now()
     obs[z.idx]=observation{service:done.Sub(w).Microseconds(),total:done.Sub(z.due).Microseconds(),queue:w.Sub(z.due).Microseconds()}
    }
   }()
  }
  for i:=range reqs {
   at:=start.Add(time.Duration(i)*gap)
   if d:=time.Until(at);d>0 {time.Sleep(d)}
   items<-task{i,at}
  }
  close(items);workers.Wait();out<-obs
 }
 percentile:=func(xs []observation,axis int,p int)int64{
  a:=make([]int64,len(xs))
  for i,x:=range xs {
   mustOK(t,x.err)
   switch axis{case 0:a[i]=x.service;case 1:a[i]=x.total;case 2:a[i]=x.queue}
  }
  sort.Slice(a,func(i,j int)bool{return a[i]<a[j]})
  return a[(p*len(a)+99)/100-1]
 }
 for _,capMiB:=range []int{8,16,96}{
  for _,gap:=range []int{1,3}{
   for _,lane:=range []string{"changing","cyclic"}{
    t.Run(fmt.Sprintf("%d/%dms/%s",capMiB,gap,lane),func(t *testing.T){
     for r:=range 7{for j:=range 2{
      arm:=(r+j)%2
      c:=newRepReadCache(int64(capMiB)<<20)
      l.s.rep.rc.Store(c);ma894Enabled.Store(arm==1)
      for i:=range 8{read(i%2,i)}
      read(ns,2);read(ns+1,5)
      var si,pi []check
      for i:=range 48{
       k:=(i+r)%ns
       if lane=="changing"{k=1;if i>=24{k=0}}
       si=append(si,payload(k,i,4096))
       pk:=ns+(3*i+r)%(len(objs)-ns)
       width:=4096;if i%4==3{width=65536}
       pi=append(pi,payload(pk,i,width))
      }
      runtime.GC()
      var mm,zz runtime.MemStats;runtime.ReadMemStats(&mm)
      native,h,m:=l.s.rep.rangeReads.Load(),ma894Hits.Load(),ma894Misses.Load()
      at:=time.Now().Add(3*time.Millisecond)
      sOut,pOut:=make(chan []observation,1),make(chan []observation,1)
      cpu:=ma894CPU()
      go stream(si,at,time.Duration(gap)*time.Millisecond,sOut)
      go stream(pi,at,time.Duration(gap)*time.Millisecond,pOut)
      ss,pp:=<-sOut,<-pOut
      dc:=ma894CPU()-cpu;runtime.ReadMemStats(&zz)
      if len(ss)!=48||len(pp)!=48||l.s.rep.rangeReads.Load()-native!=96 || (arm==1&&ma894Hits.Load()-h+ma894Misses.Load()-m!=48){t.Fatal("fixed offer or native coverage differ")}
      for _,v:=range ss{mustOK(t,v.err)}
      for _,v:=range pp{mustOK(t,v.err)}
      c.mu.Lock();total:=c.cost
      var plan int64
      for _,e:=range c.derived{if _,ok:=e.v.(*repSSRecipe);ok{plan+=e.cost}}
      reps:=len(c.reps);c.mu.Unlock()
      if total>int64(capMiB)<<20 || plan>int64(capMiB)<<18 {t.Fatal("cache budget crossed")}
      t.Logf("MA894 cap=%d gap=%d lane=%s r=%d arm=%d cpu=%d B=%d peer_s50=%d peer_s95=%d peer_t50=%d peer_t95=%d peer_q95=%d sst_s50=%d sst_s95=%d sst_t50=%d sst_t95=%d sst_q95=%d hits=%d plan=%d reps=%d",capMiB,gap,lane,r,arm,dc,zz.TotalAlloc-mm.TotalAlloc,percentile(pp,0,50),percentile(pp,0,95),percentile(pp,1,50),percentile(pp,1,95),percentile(pp,2,95),percentile(ss,0,50),percentile(ss,0,95),percentile(ss,1,50),percentile(ss,1,95),percentile(ss,2,95),ma894Hits.Load()-h,plan,reps)
     }}
    })
   }
  }
 }
 ma894Enabled.Store(false)
}
'''
Path("ma894/src/ma894_test.go").write_text(s)
