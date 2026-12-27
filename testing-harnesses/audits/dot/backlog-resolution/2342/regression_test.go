package main
import(
 "bytes"
 "crypto/sha256"
 "fmt"
 "io"
 "net/http"
 "net/http/httptest"
 "os"
 "slices"
 "sync"
 "testing"
 "time"
)
func TestBacklogActualStagePrefix2342(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 raw,e:=os.ReadFile("/tmp/zs-base231/zeros3.go");must(e)
 elf,e:=os.ReadFile("/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/go");must(e)
 s,e:=OpenStore(t.TempDir());must(e);defer s.Close();must(s.CreateBucket("source"))
 for _,skew:=range []bool{false,true}{
  var batch []compactCandidate;seen:=map[[32]byte]bool{};var bodies [][]byte;var keys []string
  for i:=range 192{
   n:=64<<10;if skew&&i%16==15{n=512<<10}else if skew{n=16<<10}
   src:=raw;if i%3==1{src=elf};off:=i*73121%(len(src)-n)
   p:=append(bytes.Clone(src[off:off+n]),[]byte(fmt.Sprintf("real source member %d",i))...)
   key:=fmt.Sprintf("skew-%v/%d",skew,i);en,e:=s.PutObject("source",key,p,"application/octet-stream",nil);must(e)
   m,e:=s.readVerifiedManifest(en.manifestUUID,en.manifestSHA256);must(e);for _,c:=range m.Chunks{id,e:=decodeHexSHA256(c.SHA256);must(e);if !seen[id]{batch=append(batch,compactCandidate{sum:id,size:c.Length});seen[id]=true}}
   keys=append(keys,key);bodies=append(bodies,p)
  }
  if len(batch)<128{t.Fatal("insufficient native actual staged components",len(batch))}
  s.sealSegments()
  cred:=Credentials{AccessKeyID:"LOCAL2342",SecretAccessKey:"NativeStageForegroundFixture"};srv:=httptest.NewServer(NewServer(s,cred,"us-east-1"))
  cfg:=syncClientConfig{Endpoint:srv.URL,Creds:cred,Region:"us-east-1",HTTPClient:srv.Client(),Out:io.Discard}
  var want [32]byte
  for rep:=0;rep<3;rep++{for j:=0;j<2;j++{
   arm:=(rep+j)%2
   comp:=newPackCompressor();b,e:=s.newPackBuilderAs(tierHot,comp,len(batch),false);must(e)
   b.limitBytes=-1
   var wg sync.WaitGroup;var foreground []time.Duration;var fe error;begin:=make(chan struct{})
   wg.Add(1);go func(){defer wg.Done();<-begin;for k:=range 16{i:=k*11%len(keys);start:=time.Now();r,data,e:=cfg.signAndDo(t.Context(),http.MethodGet,syncObjectPath("source",keys[i]),nil,map[string]string{"Range":"bytes=0-4095"});if e!=nil||r.StatusCode!=206||!bytes.Equal(data,bodies[i][:4096]){fe=fmt.Errorf("exact foreground read %d: %v",i,e);return};foreground=append(foreground,time.Since(start));time.Sleep(time.Millisecond)}}()
   started:=time.Now();close(begin);var first time.Duration;observe:=func(k int){if k==0{first=time.Since(started)}}
   if arm==0{e=s.stageStock2342(b,batch,s.casRead,func(_ compactCandidate,e error)error{return e},comp,4,nil,observe)}else{e=s.stagePrefix2342(b,batch,s.casRead,func(_ compactCandidate,e error)error{return e},comp,4,nil,observe)}
   if e!=nil{b.Abort();wg.Wait();t.Fatal(e)}
   path,entries,e:=b.Finish();must(e);wall:=time.Since(started);wg.Wait();must(fe);slices.Sort(foreground)
   _,actual,e:=verifyPackFile(path);must(e);if len(actual)!=len(batch)||len(entries)!=len(batch){t.Fatal("actual staged count")}
   p,e:=os.ReadFile(path);must(e);must(os.Remove(path));h:=sha256.Sum256(p)
   if rep==0&&j==0{want=h}else if h!=want{t.Fatal("exact staged bytes or order")}
   t.Logf("skew=%v arm=%d rep=%d records=%d output=%d wall=%s first_append=%s foreground_p95=%s",skew,arm,rep,len(batch),len(p),wall,first,foreground[(len(foreground)*95+99)/100-1])
  }}
  srv.Close()
 }
 v,e:=s.Verify(true);must(e);if !v.OK(){t.Fatal(v.Issues)}
}
