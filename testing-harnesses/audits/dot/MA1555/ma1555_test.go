package main

import (
 "bytes"
 "context"
 "fmt"
 "io"
 "net/http"
 "testing"
)
type ma1555RT func(*http.Request)(*http.Response,error)
func(f ma1555RT) RoundTrip(q *http.Request)(*http.Response,error){return f(q)}

func ma1555Session(data []byte)*remoteStore{
 s:=newRemoteStore(remoteConfig{Endpoint:"http://unused.audit.invalid",Bucket:"fixture",Region:"us-east-1",StoreID:"local-exact"})
 s.creds=Credentials{AccessKeyID:"LocalFillAccessKey",SecretAccessKey:"LocalFillSecret"}
 s.http=&http.Client{Transport:ma1555RT(func(q *http.Request)(*http.Response,error){
  var a,b int
  n,e:=fmt.Sscanf(q.Header.Get("Range"),"bytes=%d-%d",&a,&b)
  if n!=2||e!=nil||a<0||b<a||b>=len(data)||q.Header.Get("Authorization")==""{
   return nil,fmt.Errorf("unexpected signed read")
  }
  return &http.Response{StatusCode:206,Request:q,ContentLength:int64(b-a+1),Header:http.Header{
   "Content-Range":[]string{fmt.Sprintf("bytes %d-%d/%d",a,b,len(data))},
  },Body:io.NopCloser(bytes.NewReader(data[a:b+1]))},nil
 })}
 return s
}

func TestMA1555ExactColdRuns(t *testing.T){
 defer func(){ma1555Inline=false}()
 sample:=b4Body(1555,4<<20)
 for _,width:=range []int{4096,65536,1048576}{
  var nWant int64
  for arm:=range 2{
   ma1555Inline=arm==1
   s:=ma1555Session(sample)
   st:=s.snapshot()
   for i:=range 32{
    off:=int64(i*17123)
    out:=make([]byte,width)
    mustOK(t,s.readAtCtx(context.Background(),fmt.Sprintf("packs/valid-%d",i),int64(len(sample)),out,off,true))
    if !bytes.Equal(out,sample[off:off+int64(width)]){t.Fatal("cold payload differs",width,arm,i)}
   }
   stats:=remoteStatsDelta(s.snapshot(),st)
   if arm==0{nWant=stats.GetBytes}
   if stats.GetBytes!=nWant||stats.Gets<32{t.Fatal("bytes/calls differ",width,arm,stats)}
   t.Logf("MA1555 exact width=%d arm=%d reads=32 gets=%d bytes=%d",width,arm,stats.Gets,stats.GetBytes)
  }
 }
}

func BenchmarkMA1555SingleColdRun(b *testing.B){
 old:=remoteCacheBytes;remoteCacheBytes=1<<20
 defer func(){remoteCacheBytes=old;ma1555Inline=false}()
 sample:=b4Body(1555,4<<20)
 for _,width:=range []int{4096,65536,1048576}{
  for pair:=range 3{for j:=range 2 {
   arm:=(pair+j)%2
   b.Run(fmt.Sprintf("%d/%d/%d",width,pair,arm),func(b *testing.B){
    ma1555Inline=arm==1
    s:=ma1555Session(sample)
    out:=make([]byte,width)
    i:=0
    ctx:=context.Background()
    b.SetBytes(int64(width));b.ReportAllocs()
    for b.Loop(){
     if e:=s.readAtCtx(ctx,fmt.Sprintf("packs/valid-%d",i),int64(len(sample)),out,int64(i&4095),true);e!=nil{b.Fatal(e)}
     i++
    }
   })
  }}
 }
}
