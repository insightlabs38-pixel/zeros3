package main
import (
 "bytes"
 "crypto/sha256"
 "encoding/binary"
 "encoding/hex"
 "fmt"
 "strings"
 "testing"
)
func ma3390OriginalDigest(h string,l int64)([32]byte,string,error){
 sum,err:=decodeHexSHA256(h)
 if err!=nil{return sum,"",fmt.Errorf("invalid chunk digest: %w",err)}
 if l<=0||l>maxSyncChunkBytes{return sum,"",fmt.Errorf("invalid chunk length %d (want 1..%d)",l,maxSyncChunkBytes)}
 return sum,hex.EncodeToString(sum[:]),nil
}
func ma3390Stock(k byte,d []syncChunkDescriptor)([]byte,error){
 b:=appendBulkHeader(make([]byte,0,bulkFrameSize(k,d)),k,len(d),bulkDescriptorBytes(d))
 for _,r:=range d{sum,_,e:=ma3390OriginalDigest(r.SHA256,r.Length);if e!=nil{return nil,e};b=appendBulkDesc(b,sum,int(r.Length))}
 return b,nil
}
func ma3390Input(n int) []syncChunkDescriptor{
 d:=make([]syncChunkDescriptor,n)
 for i:=range d{
   h:=sha256.Sum256(binary.LittleEndian.AppendUint64(nil,uint64(i)))
   d[i]=syncChunkDescriptor{SHA256:hex.EncodeToString(h[:]),Length:int64(1+i)}
 }
 return d
}
func TestMA3390BulkWriter(t *testing.T){
 for _,k:=range []byte{bulkKindNegotiate,bulkKindFetch,bulkKindMissing}{
  for _,n:=range []int{0,1,128,4096}{
   d:=ma3390Input(n)
   want,e:=ma3390Stock(k,d);mustOK(t,e)
   got,e:=encodeBulkDescriptors(k,d);mustOK(t,e)
   if !bytes.Equal(got,want){t.Fatalf("literal bytes kind=%d n=%d",k,n)}
  }
  for _,c:=range []syncChunkDescriptor{
    {SHA256:strings.Repeat("c",64),Length:0},{SHA256:strings.Repeat("c",64),Length:maxSyncChunkBytes+1},
    {SHA256:strings.Repeat("z",64),Length:1},{SHA256:strings.Repeat("c",63),Length:1},
    {SHA256:strings.Repeat("C",64),Length:maxSyncChunkBytes},
    {SHA256:strings.Repeat("C",64),Length:1},
  }{
   _,n,e:=ma3390OriginalDigest(c.SHA256,c.Length)
   _,m,f:=normalizedSyncDigest(c.SHA256,c.Length)
   if n!=m||fmt.Sprint(e)!=fmt.Sprint(f){t.Fatalf("same canonical result and error needed: %q != %q: %v/%v",n,m,e,f)}
   want,e:=ma3390Stock(k,[]syncChunkDescriptor{c})
   got,f:=encodeBulkDescriptors(k,[]syncChunkDescriptor{c})
   if !bytes.Equal(got,want)||fmt.Sprint(e)!=fmt.Sprint(f){t.Fatal("wire or error changed")}
  }
 }
 t.Log("MA3390 exact: 30 binary frame and normalization controls")
}
var ma3390Frame []byte
func BenchmarkMA3390Write(b *testing.B){
 for _,n:=range []int{1,128,4096}{
  data:=ma3390Input(n)
  for i,f:=range []func(byte,[]syncChunkDescriptor)([]byte,error){ma3390Stock,encodeBulkDescriptors}{
   b.Run(fmt.Sprintf("n%d/variant%d",n,i),func(b *testing.B){
    b.ReportAllocs()
    for range b.N{r,e:=f(bulkKindNegotiate,data);if e!=nil{b.Fatal(e)};ma3390Frame=r}
   })
  }
 }
}
