package main
import(
 "bytes"
 "compress/gzip"
 "fmt"
 "io"
 "os"
 "testing"
)
func ma2531Zip(w *gzip.Writer,raw []byte,out *bytes.Buffer)error{
 out.Reset();w.Reset(out)
 if _,e:=w.Write(raw);e!=nil{return e}
 return w.Close()
}
func ma2531Unzip(raw []byte, limit int)([]byte,error){
 gz,e:=gzip.NewReader(bytes.NewReader(raw));if e!=nil{return nil,e}
 out,e:=io.ReadAll(io.LimitReader(gz,int64(limit+1)))
 closeErr:=gz.Close()
 if e!=nil{return nil,e};if closeErr!=nil{return nil,closeErr}
 if len(out)>limit{return nil,fmt.Errorf("decoded response limit")}
 return out,nil
}
var ma2531Sink []byte
func TestMA2531EnvelopeCoding(t *testing.T){
 root:=os.Getenv("LR744_REFS")
 c:=lr744Refs(t,root+"/cmake-4.3.6-gzip.refs")
 u:=lr744Refs(t,root+"/curl-8.24.0-gzip.refs")
 for _,lane:=range []struct{name string;n int;refs []syncChunkDescriptor;size int;same,absent bool}{
  {"cmake-repeated",24,c,len(c),true,false},{"curl-repeated",24,u,len(u),true,false},
  {"nonoverlapping",24,c,24,false,false},{"tiny-mixed",512,c,1,false,true},
 }{
  t.Run(lane.name,func(t *testing.T){
   rows:=make([]syncObjectDescriptor,lane.n)
   for i:=range rows{
    if lane.absent&&i%4!=0{continue}
    chunk:=lane.refs
    if !lane.same{
     start:=(i*lane.size)%(len(lane.refs)-lane.size+1)
     chunk=chunk[start:start+lane.size]
    }
    var size int64
    for _,r:=range chunk{size+=r.Length}
    rows[i]=syncObjectDescriptor{Protocol:1,CDC:"test-mode",Hash:"sha256",Bucket:"source",
     Key:fmt.Sprintf("prefix/path-%03d",i),VersionID:fmt.Sprintf("%032x",i),ETag:fmt.Sprintf("\"%032x\"",i),
     ContentType:"application/octet-stream",Metadata:map[string]string{"lane":lane.name},Chunks:chunk,Size:size}
   }
   full,e:=lr744Encode(rows,false);if e!=nil{t.Fatal(e)}
   for rep:=range 3{
    for arm:=range 4{
     levels:=[]int{gzip.BestSpeed,gzip.HuffmanOnly,3,gzip.BestSpeed}
     level:=levels[(arm+rep)%4];index:=(arm+rep)%4
     var out bytes.Buffer
     w,e:=gzip.NewWriterLevel(&out,level);if e!=nil{t.Fatal(e)}
     if e=ma2531Zip(w,full,&out);e!=nil{t.Fatal(e)}
     compressed:=bytes.Clone(out.Bytes())
     d,e:=ma2531Unzip(compressed,len(full));if e!=nil||!bytes.Equal(full,d){t.Fatal("wrong envelope",e)}
     if _,e:=ma2531Unzip(compressed,len(full)-1);e==nil{t.Fatal("limit not enforced")}
     en:=testing.Benchmark(func(b *testing.B){
      for b.Loop(){
       if index==3{
        var e error
        w,e=gzip.NewWriterLevel(&out,level);if e!=nil{b.Fatal(e)}
       }
       if e:=ma2531Zip(w,full,&out);e!=nil{b.Fatal(e)}
      }
     })
     de:=testing.Benchmark(func(b *testing.B){for b.Loop(){var e error;ma2531Sink,e=ma2531Unzip(compressed,len(full));if e!=nil{b.Fatal(e)}}})
     t.Logf("MA2531 lane=%s rep=%d arm=%d plain=%d coded=%d enc-ns=%d dec-ns=%d enc-alloc=%d dec-alloc=%d",
      lane.name,rep,index,len(full),len(compressed),en.NsPerOp(),de.NsPerOp(),en.AllocedBytesPerOp(),de.AllocedBytesPerOp())
    }
   }
  })
 }
}
