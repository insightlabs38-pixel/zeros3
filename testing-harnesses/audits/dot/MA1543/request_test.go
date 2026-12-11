package requestshape

import(
 "fmt"
 "net/http"
 "strconv"
 "testing"
)

func rangeFast(off,n int64)string{
 var buf [48]byte
 p:=append(buf[:0],"bytes="...)
 p=strconv.AppendInt(p,off,10)
 p=append(p,'-')
 p=strconv.AppendInt(p,off+n-1,10)
 return string(p)
}

func requestOld(url string,off,n int64)*http.Request{
 r,e:=http.NewRequest(http.MethodGet,url,nil)
 if e!=nil{panic(e)}
 r.Header.Set("Range",fmt.Sprintf("bytes=%d-%d",off,off+n-1))
 return r
}

func requestFast(url string,off,n int64)*http.Request{
 r,e:=http.NewRequest(http.MethodGet,url,nil)
 if e!=nil{panic(e)}
 r.Header.Set("Range",rangeFast(off,n))
 return r
}

type plan struct{prefix,root string}
func newPlan(r *remoteStore)plan{
 return plan{r.keyRoot(),r.objectURL("","")}
}
func (p plan) objectURL(key,q string)string{
 if q==""{return p.root+key}
 return p.root+key+"?"+q
}

func TestExactURLsAndRanges(t *testing.T){
 for _,end:=range []string{"http://127.0.0.1:6780","https://audit.invalid/base/","http://[::1]:12345/","https://audit.invalid///"}{
  for _,prefix:=range []string{"","/","archive","/archive/retained/","p%20safe/test/"}{
   r:= &remoteStore{remoteConfig{end,"my-bucket",prefix,"32-character-example-store-id"}}
   p:=newPlan(r)
   for _,key:=range []string{"packs/audit.zpk","bundles/a.zrb","owner/marker",""}{
    for _,query:=range []string{"","partNumber=37&uploadId=a%2Fb","uploadId=a%2F%3D"}{
     u,v:=r.objectURL(key,query),p.objectURL(key,query)
     if u!=v||r.fullKey(key)!=p.prefix+key{t.Fatal("URL differs",u,v)}
     for _,off:=range []int64{0,1024,16777216,1<<62}{
      a,b:=requestOld(u,off,16384),requestFast(v,off,16384)
      if a.URL.String()!=b.URL.String()||a.Header.Get("Range")!=b.Header.Get("Range"){
       t.Fatal("request differs",u,off)
      }
     }
    }
   }
  }
 }
}

var sink *http.Request
var urls string

func BenchmarkBuildS3Request(b *testing.B){
 for _,query:=range []string{"","partNumber=3&uploadId=body%2Fid"}{
  name:="empty";if query!=""{name="query"}
  cfg:=remoteConfig{"http://localhost:9000/route","cold", "project/archives","fixture-store-id-for-benchmark"}
  r:=&remoteStore{cfg}; plan:=newPlan(r)
  key:="packs/615f7dde84095a647a9ef24227223116efc94a643a7063f3dae82d17764d65b1.zpk"
  for pair:=range 3{for j:=range 4{
   arm:=(pair+j)%4
   b.Run(fmt.Sprintf("%s/%d/%d",name,pair,arm),func(b *testing.B){
    b.ReportAllocs();i:=int64(0)
    for b.Loop(){
     var u string
     if arm&1==0{u=r.objectURL(key,query)}else{u=plan.objectURL(key,query)}
     if arm&2==0{sink=requestOld(u,(i%16384)<<16,16384)}else{sink=requestFast(u,(i%16384)<<16,16384)}
     i++
    }
   })
  }}
 }
}
