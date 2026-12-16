package main
import("bytes";"fmt";"net/http";"net/http/httptest";"os";"runtime";"sync/atomic";"testing")
var ma4384OneShot atomic.Int64

func TestMA4384RealOneShot(t *testing.T){
 raw,e:=os.ReadFile(os.Getenv("MA4364_DB"));if e!=nil{t.Fatal(e)}
 if len(raw)<=32<<20{t.Fatal("need real large roster",len(raw))}
 s,e:=OpenStore(t.TempDir());if e!=nil{t.Fatal(e)}
 defer s.Close();s.setRepMode(repModePrefer)
 if e=s.CreateBucket("b");e!=nil{t.Fatal(e)}
 creds:=Credentials{AccessKeyID:"MA4384",SecretAccessKey:"only-local-signed-test"}
 ts:=httptest.NewServer(NewServer(s,creds,"us-east-1"));defer ts.Close()
 cfg:=syncClientConfig{Endpoint:ts.URL,Bucket:"b",Creds:creds,Region:"us-east-1",HTTPClient:ts.Client()}
 put,reply,e:=cfg.signAndDo(t.Context(),http.MethodPut,"/b/db",raw,map[string]string{"Content-Type":"application/x-sqlite3"})
 if e!=nil||put.StatusCode!=200{t.Fatal("fixture PUT",e,string(reply))}
 _,man,e:=s.HeadObject("b","db");if e!=nil{t.Fatal(e)}
 root,e:=s.loadRepRoot(man.ManifestUUID);if e!=nil{t.Fatal(e)}
 positions:=[]int{31,64*4096+37,len(raw)/2+77,len(raw)-512}
 before:=ma4384OneShot.Load()
 for _,off:=range positions{
  r,b,e:=cfg.signAndDo(t.Context(),http.MethodGet,"/b/db",nil,map[string]string{"Range":fmt.Sprintf("bytes=%d-%d",off,off+63)})
  if e!=nil||r.StatusCode!=206||!bytes.Equal(b,raw[off:off+64]){t.Fatal("signed one-shot differs",off,e)}
 }
 if ma4384OneShot.Load()-before!=int64(len(positions)){t.Fatal("did not use one-shot handler")}
 off:=22991
 b4:=ma4384OneShot.Load()
 r,b,e:=cfg.signAndDo(t.Context(),http.MethodGet,"/b/db",nil,map[string]string{"Range":fmt.Sprintf("bytes=%d-%d",off,off+65535)})
 if e!=nil||r.StatusCode!=206||!bytes.Equal(b,raw[off:off+65536])||ma4384OneShot.Load()!=b4{t.Fatal("wide fallback changed",e)}
 for _,off:=range positions{for arm:=0;arm<2;arm++{
  var a,z runtime.MemStats;runtime.ReadMemStats(&a)
  for range 12{
   src:=s.newRepSource(root.Descs,nil)
   env:=repEnv{Src:src,Limits:repProdLimits,Cache:s.repCache()}
   c,e:=env.open(root.Rep)
   if e!=nil{src.close();t.Fatal(e)}
   var out bytes.Buffer
   if arm==0{e=sqliteReadRange(c,int64(off),64,&out)}else{e=sqliteColdRosterRange(c,int64(off),64,&out)}
   src.close()
   if e!=nil||!bytes.Equal(out.Bytes(),raw[off:off+64]){t.Fatal("cold authenticated source differs",off,e)}
  }
  runtime.ReadMemStats(&z)
  t.Logf("MA4384 one-shot off=%d arm=%d alloc=%d calls=12",off,arm,z.TotalAlloc-a.TotalAlloc)
 }}
 t.Log("MA4384 exact signed top-level SQLite one-shot path and wide fallback")
}
