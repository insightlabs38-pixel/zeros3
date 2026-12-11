package main

import (
 "bytes"
 "context"
 "fmt"
 "io"
 "net/http"
 "strconv"
 "testing"
)

type ma1544RT func(*http.Request)(*http.Response,error)
func(f ma1544RT)RoundTrip(r *http.Request)(*http.Response,error){return f(r)}

func ma1544Client(data []byte,off,n int)*remoteStore {
 rs:=newRemoteStore(remoteConfig{Endpoint:"http://unused.audit.invalid/prefix/",Bucket:"audit",Prefix:"/archive/test/",StoreID:"local-signed-assembly",Region:"us-east-1"})
 rs.creds=Credentials{AccessKeyID:"LocalRequestShapeOnly",SecretAccessKey:"LocalRequestShapeSecret"}
 key:="/prefix/audit/archive/test/local-signed-assembly/packs/real"
 rangeText:=fmt.Sprintf("bytes=%d-%d",off,off+n-1)
 h:=http.Header{"Content-Range":[]string{fmt.Sprintf("bytes %d-%d/%d",off,off+n-1,len(data))},"Content-Length":[]string{strconv.Itoa(n)}}
 rs.http=&http.Client{Transport:ma1544RT(func(req *http.Request)(*http.Response,error){
  if req.URL.Path!=key||req.Header.Get("Range")!=rangeText||req.Header.Get("Authorization")==""||req.Header.Get("X-Amz-Content-Sha256")!=emptySHA256Hex {
   return nil,fmt.Errorf("unexpected signed request %s %s",req.URL.Path,req.Header.Get("Range"))
  }
  return &http.Response{Request:req,StatusCode:http.StatusPartialContent,Header:h,ContentLength:int64(n),
    Body:io.NopCloser(bytes.NewReader(data[off:off+n]))},nil
 })}
 return rs
}

func TestMA1544ExactSignedGet(t *testing.T){
 defer func(){ma1544URL=false;ma1544Range=false}()
 data:=b4Body(1544,4<<20)
 for _,n:=range []int{4096,16384,65536}{
  for _,off:=range []int{0,127,16384,1903041}{
   r:=ma1544Client(data,off,n)
   for a:=range 4{
    ma1544URL,ma1544Range=a&1!=0,a&2!=0
    got:=make([]byte,n)
    mustOK(t,r.getInto(context.Background(),"packs/real",int64(len(data)),int64(off),[][]byte{got},nil))
    if !bytes.Equal(got,data[off:off+n]){t.Fatal("range differs",off,n,a)}
   }
   if r.stats.Gets.Load()!=4 {t.Fatal("expected four identical requests")}
  }
 }
}

func BenchmarkMA1544SignAndGet(b *testing.B){
 data:=b4Body(1545,4<<20)
 for _,n:=range []int{16384,65536}{
  off:=1903041
  r:=ma1544Client(data,off,n)
  for pair:=range 3{for j:=range 4{
   a:=(pair+j)%4
   b.Run(fmt.Sprintf("%d/%d/%d",n,pair,a),func(b *testing.B){
    defer func(){ma1544URL=false;ma1544Range=false}()
    ma1544URL,ma1544Range=a&1!=0,a&2!=0
    b.ReportAllocs()
    out:=make([]byte,n)
    dst:=[][]byte{out}
    ctx:=context.Background()
    for b.Loop(){
     if e:=r.getInto(ctx,"packs/real",int64(len(data)),int64(off),dst,nil);e!=nil{b.Fatal(e)}
    }
   })
  }}
 }
}
