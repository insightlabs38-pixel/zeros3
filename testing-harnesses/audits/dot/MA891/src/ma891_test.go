package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
 "io"
 "net/http"
 "net/http/httptest"
 "sort"
	"os"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func ma891CPU() int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		panic(e)
	}
	return (u.Utime.Sec+u.Stime.Sec)*1000000 + u.Utime.Usec + u.Stime.Usec
}
func TestMA891DF64SignedSSTPeerLatency(t *testing.T) {
	type object struct {
		name string
		kind repKind
		data []byte
	}
	var objs []object
	load := func(n, f string, k repKind) {
		b, e := os.ReadFile("../data/" + f)
		mustOK(t, e)
		objs = append(objs, object{n, k, b})
	}
	sstNames := []string{"wide_plain", "wide_snappy", "curl_curl-8_10_1_4096", "curl_curl-8_15_0_4096", "curl_curl-8_17_0_4096", "nginx_release-1.26.3_4096", "nginx_release-1.28.0_4096", "nginx_release-1.29.4_4096"}
	for _, n := range sstNames {
		load("s-"+n, n+".sst", repKindSST)
	}
	ns := len(objs)
	load("parquet-raw", "wide_plain.parquet", repKindParquet)
	load("parquet-snappy", "wide_snappy.parquet", repKindParquet)
	for i := range 6 {
		objs = append(objs, object{fmt.Sprintf("sqlite-%d", i), repKindSQLite, repTestSQLite(300, 4096, int64(71121+i))})
		car := repTestBlocks(300, 3000, int64(91240+i))
		objs = append(objs, object{fmt.Sprintf("car-%d", i), repKindCAR, repTestCARv2(repTestCAR(car), car)})
	}
	l := newAuthLab(t)
	for _, o := range objs {
		l.put(o.name, o.data)
		root, _, e := l.s.repConstructAt(l.man(o.name), nil, nil, 0, true)
		mustOK(t, e)
		s := l.s.newRepSource(root.Descs, nil)
		call, e := (&repEnv{Src: s, Limits: repProdLimits}).open(root.Rep)
		mustOK(t, e)
		if call.Rep.Kind != o.kind {
			t.Fatalf("%s not native kind %d (got %d)", o.name, o.kind, call.Rep.Kind)
		}
		s.close()
		d := sha256.Sum256(o.data)
		mustOK(t, l.s.authPublish(&authRecord{SHA: d, Size: int64(len(o.data)), Gen: 1, Form: authFormRep, Root: root, Sketch: make([]uint64, 16)}))
	}
	read := func(k, i int) {
		o := objs[k]
		lo := i * (len(o.data) - 4096) / 63
		got := l.read(o.name, byteRange{int64(lo), int64(lo + 4095)})
		if !bytes.Equal(got, o.data[lo:lo+4096]) {
			t.Fatalf("%s/%d differs", o.name, i)
		}
	}
	cred:=Credentials{AccessKeyID:"MA891_LOCAL_FIXTURE",SecretAccessKey:"local-generated-fixture-secret-only"}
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
