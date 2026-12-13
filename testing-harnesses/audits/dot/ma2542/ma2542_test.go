package main
import(
 "bytes"
 "fmt"
 "os"
 "path/filepath"
 "strings"
 "testing"
)
var ma2542Hash [32]byte
var ma2542Text string
func TestMA2542NativeNormalize(t *testing.T){
 for _,name:=range []string{"curl-8.24.0","cmake-4.3.6"}{
  t.Run(name,func(t *testing.T){
   body,e:=os.ReadFile(filepath.Join(os.Getenv("MA2542_CORPUS"),name+".tar.gz"));mustOK(t,e)
   p:=newDF86Peer(t,"b")
   _,e=p.srv.store.PutObject("b","source",body,"application/octet-stream",nil);mustOK(t,e)
   cfg:=p.cfg()
   keys:=[]nativeBatchObject{{Bucket:"b",Key:"source"}}
   a,e:=nativeBatchItems(cfg,nativeBatchDescribe,keys);mustOK(t,e)
   desc,e:=nativeObjectDescription(a[0],keys[0]);mustOK(t,e)
   if len(desc.Chunks)<8{t.Fatal("not a substantive roster")}
   alias:=append([]syncChunkDescriptor(nil),desc.Chunks...)
   for i:=range alias{alias[i].SHA256=strings.ToUpper(alias[i].SHA256)}
   compare:=func(q []syncChunkDescriptor)nativeBatchMissing{
    result,e:=nativeBatchCall[syncChunkDescriptor,nativeBatchMissing](cfg,nativeBatchNegotiate,q);mustOK(t,e)
    if result.Version!=nativeBatchVersion||result.Count!=len(q){t.Fatal("negotiation reply does not match")}
    return result
   }
   stock,upper:=compare(desc.Chunks),compare(alias)
   if !bytes.Equal(stock.Bits,upper.Bits)||!bytes.Equal(stock.Bits,make([]byte,(len(alias)+7)/8)){t.Fatal("existing chunk detection changed")}
   for _,r:=range alias{
    a,x,e:=normalizedSyncDigest(r.SHA256,r.Length)
    b,y,f:=ma2542Stock(r.SHA256,r.Length)
    if a!=b||x!=y||fmt.Sprint(e)!=fmt.Sprint(f){t.Fatal("normalization changed")}
   }
   for rep:=range 3{
    for j:=range 3{
     arm:=(rep+j)%3
     v:=testing.Benchmark(func(b *testing.B){for b.Loop(){
      for _,row:=range desc.Chunks{
       var e error
       if arm==2{ma2542Hash,ma2542Text,e=normalizedSyncDigest(row.SHA256,row.Length)}else{
        ma2542Hash,ma2542Text,e=ma2542Stock(row.SHA256,row.Length)
       }
       if e!=nil{b.Fatal(e)}
      }
     }})
     t.Logf("MA2542 lane=%s refs=%d rep=%d arm=%d ns=%d bytes=%d allocs=%d",
      name,len(desc.Chunks),rep,arm,v.NsPerOp(),v.AllocedBytesPerOp(),v.AllocsPerOp())
    }
   }
  })
 }
}
