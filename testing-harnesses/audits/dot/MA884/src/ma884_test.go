package main

import (
 "bytes"
 "crypto/sha256"
 "fmt"
 "io"
 "net/http"
 "net/http/httptest"
 "os"
 "runtime"
 "syscall"
 "testing"
 "time"
)
func ma884CPU() int64{
 var u syscall.Rusage
 if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&u);e!=nil{panic(e)}
 return (u.Utime.Sec+u.Stime.Sec)*1000000+u.Utime.Usec+u.Stime.Usec
}
func TestMA884DF64SignedSSTRangeAttribution(t *testing.T) {
 for _,name:=range []string{"wide_plain","wide_snappy","rocksdb_lz4hc_small","curl_curl-8_15_0_4096","nginx_release-1.28.0_16384"} {
  t.Run(name,func(t *testing.T){
    data,e:=os.ReadFile("../data/"+name+".sst");mustOK(t,e)
    l:=newAuthLab(t);l.s.rep.hardCodecs.Store(true)
    l.put("sample.sst",data)
    root,_,e:=l.s.repConstructAt(l.man("sample.sst"),nil,nil,0,true);mustOK(t,e)
    src:=l.s.newRepSource(root.Descs,nil)
    call,e:=(&repEnv{Src:src,Limits:repProdLimits}).open(root.Rep);mustOK(t,e)
    if call.Rep.Kind!=repKindSST{t.Fatal("not native SST")}
    _,plan,e:=repSCparseSSTRecipe(call);mustOK(t,e);src.close()
    d:=sha256.Sum256(data)
    mustOK(t,l.s.authPublish(&authRecord{SHA:d,Size:int64(len(data)),Gen:1,Form:authFormRep,Root:root,Sketch:make([]uint64,16)}))
    cred:=Credentials{AccessKeyID:"MA884_LOCAL_FIXTURE",SecretAccessKey:"local-generated-fixture-secret-only"}
    sg:=testSigner{accessKey:cred.AccessKeyID,secretKey:cred.SecretAccessKey,region:"us-east-1"}
    srv:=httptest.NewServer(NewServer(l.s,cred,"us-east-1"));defer srv.Close()
    client:=srv.Client()
    for _,width:=range []int{4096,65536}{
     if width>=len(data) {continue}
     type request struct{ expect []byte; contentRange string; headers map[string]string }
     inputs:=make([]request,12)
     for i:=range inputs {
      start:=i*(len(data)-width)/11; end:=start+width-1
      inputs[i]=request{data[start:end+1],fmt.Sprintf("bytes %d-%d/%d",start,end,len(data)),map[string]string{"Range":fmt.Sprintf("bytes=%d-%d",start,end)}}
     }
     verify:=func(a request) {
      rsp:=doSignedRequest(t,client,srv.URL,sg,http.MethodGet,"/b/sample.sst",nil,a.headers)
      b,e:=io.ReadAll(rsp.Body);rsp.Body.Close();mustOK(t,e)
      if !bytes.Equal(b,a.expect)||rsp.StatusCode!=206||rsp.ContentLength!=int64(width)||rsp.Header.Get("Content-Range")!=a.contentRange{t.Fatal("signed native receipt differs")}
     }
     ma884Mode.Store(0);verify(inputs[0])
     for round:=range 7{for j:=range 3{
      arm:=(round+j)%3;ma884Mode.Store(int32(arm))
      runtime.GC();var a,b runtime.MemStats;runtime.ReadMemStats(&a)
      before,calls:=l.s.rep.rangeReads.Load(),ma884Calls[arm].Load()
      wall,cpu:=time.Now(),ma884CPU()
      for _,in:=range inputs{verify(in)}
      ew,ec:=time.Since(wall).Microseconds(),ma884CPU()-cpu
      runtime.ReadMemStats(&b)
      got:=ma884Calls[arm].Load()-calls
      if got!=12 || l.s.rep.rangeReads.Load()-before!=12{t.Fatal("wrong native route count")}
      t.Logf("MA884 name=%s width=%d blocks=%d rep=%x r=%d arm=%d calls=%d cpu=%d wall=%d B=%d N=%d",name,width,len(plan.Blocks),root.Rep,round,arm,got,ec,ew,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs)
     }}
    }
  })
 }
 ma884Mode.Store(0)
}
