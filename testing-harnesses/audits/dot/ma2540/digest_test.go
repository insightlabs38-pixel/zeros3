package main
import(
 "bytes"
 "encoding/binary"
 "encoding/hex"
 "fmt"
 "os"
 "strings"
 "testing"
)
func ma2540Normalize(d string,n int64,scan bool)([32]byte,string,error){
 sum,e:=decodeHexSHA256(d)
 if e!=nil{return sum,"",fmt.Errorf("invalid chunk digest: %w",e)}
 if n<=0||n>maxSyncChunkBytes{return sum,"",fmt.Errorf("invalid chunk length %d (want 1..%d)",n,maxSyncChunkBytes)}
 if scan {
  for i:=0;i<len(d);i++{if d[i]>='A'&&d[i]<='F'{return sum,hex.EncodeToString(sum[:]),nil}}
  return sum,d,nil
 }
 var normalized [64]byte
 hex.Encode(normalized[:],sum[:])
 if bytes.Equal([]byte(d),normalized[:]){return sum,d,nil}
 return sum,string(normalized[:]),nil
}
type ma2540Record struct{digest string;n int64}
var ma2540Sum [32]byte
var ma2540Digest string
func TestMA2540DigestExact(t *testing.T){
 b,e:=os.ReadFile(os.Getenv("MA2540_REFS"));if e!=nil||len(b)%36!=0{t.Fatal(e)}
 var plain []ma2540Record
 for i:=0;i<len(b);i+=36{
  plain=append(plain,ma2540Record{hex.EncodeToString(b[i:i+32]),int64(binary.LittleEndian.Uint32(b[i+32:i+36]))})
 }
 for i,r:=range append(plain,ma2540Record{"abc",12},ma2540Record{strings.Repeat("a",64),0},ma2540Record{strings.Repeat("X",64),0},ma2540Record{strings.Repeat("f",64),262145}){
  for _,d:=range []string{r.digest,strings.ToUpper(r.digest),"雪"+r.digest}{
   a,x,e:=normalizedSyncDigest(d,r.n)
   for _,scan:=range []bool{false,true}{
    b,y,f:=ma2540Normalize(d,r.n,scan)
    if a!=b||x!=y||fmt.Sprint(e)!=fmt.Sprint(f){t.Fatal("normalization differed",i,scan)}
   }
  }
 }
 for _,lane:=range []string{"lower","mixed","upper"}{
  rows:=append([]ma2540Record(nil),plain...)
  for i:=range rows{if lane=="upper"||(lane=="mixed"&&i%16==0){rows[i].digest=strings.ToUpper(rows[i].digest)}}
  for rep:=range 4{
   for j:=range 4{
    arm:=(j+rep)%4
    b:=testing.Benchmark(func(b *testing.B){for b.Loop(){
     for _,r:=range rows{
      var e error
      if arm<2{ma2540Sum,ma2540Digest,e=normalizedSyncDigest(r.digest,r.n)}else{
       ma2540Sum,ma2540Digest,e=ma2540Normalize(r.digest,r.n,arm==3)
      }
      if e!=nil{b.Fatal(e)}
     }
    }})
    t.Logf("MA2540 lane=%s count=%d rep=%d arm=%d ns=%d bytes=%d allocs=%d",lane,len(rows),rep,arm,b.NsPerOp(),b.AllocedBytesPerOp(),b.AllocsPerOp())
   }
  }
 }
}
