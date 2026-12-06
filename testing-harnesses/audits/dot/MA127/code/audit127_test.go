package main

import (
 "bytes"
 "crypto/sha256"
 "encoding/binary"
 "fmt"
 "os"
 "testing"
)

func ma127Input(i,n int) []byte {
 x:=make([]byte,n)
 a:=uint64(i+17)
 for j:=range x{
  if i%7==0{a^=a<<13;a^=a>>7;a^=a<<17;x[j]=byte(a)}else{x[j]=("packs/dict/metadata-129586000\n")[(j+i)%29]}
 }
 if n>=8{binary.LittleEndian.PutUint64(x,uint64(i))}
 return x
}

func ma127Worker(mode string) *packCompressor {
 c:=newPackCompressor()
 if mode=="blocked" || mode=="native"{c.blockLog=15}
 if mode=="native"{c.native=true}
 if mode=="preset" || mode=="blocked"{
  d:=bytes.Repeat([]byte("packs/dict/metadata-129586000\n"),512)
  c.blk=&packDict{data:d,sha:sha256.Sum256(d)}
  c.preset=mode=="preset"
 }
 return c
}
func ma127Sizes(mode string) []int {
 switch mode{
 case "fallback":return []int{768,4096,4097,65536,24,1024}
 case "blocked","native":return []int{128,1024,65536,98304,768,4096}
 default:return []int{24,64,192,768,1024,4096}
 }
}
func TestMA127Bytes(t *testing.T){
 orig:=pdSmallRecords
 defer func(){pdSmallRecords=orig}()
 for _,mode:=range []string{"small","preset","fallback","blocked","native","toggle"}{
  t.Run(mode,func(t *testing.T){
   c:=ma127Worker(mode)
   sizes:=ma127Sizes(mode)
   fn,e:=os.CreateTemp(t.TempDir(),"pack127-*.pack");if e!=nil{t.Fatal(e)}
   b:=&packBuilder{f:fn,path:fn.Name(),w:newPackWriter(fn),off:packHeaderSize}
   var hdr [packHeaderSize]byte
   putPackHeader(hdr[:]);b.w.Write(hdr[:])
   var counts [8]int
   bytesStored:=0
   for i:=range 96{
    pdSmallRecords=mode!="toggle"||i%3!=1
    x:=ma127Input(i,sizes[i%len(sizes)])
    h:=sha256.Sum256(x)
    y,codec:=c.encode(x)
    d:=func([32]byte)(packDictValue,error){if c.blk==nil{return packDictValue{},fmt.Errorf("no dict")};return packDictValue{data:c.blk.data},nil}
    out,e:=decodePackPayloadD(codec,y,uint32(len(x)),h,nil,d,true)
    if e!=nil||!bytes.Equal(out,x){t.Fatalf("mode %s record %d codec %d: %v",mode,i,codec,e)}
    b.addEncoded(h,len(x),y,codec);counts[codec]++;bytesStored+=len(y)
   }
   pdSmallRecords=orig
   f,_,e:=b.Finish();if e!=nil{t.Fatal(e)}
   x,e:=os.ReadFile(f);if e!=nil{t.Fatal(e)}
   fmt.Printf("PACK127\t%s\t%d\t%d\t%x\t%v\t%t\n",mode,len(x),bytesStored,sha256.Sum256(x),counts,c.fw!=nil)
  })
 }
}

var sink127 *pdContext
var size127 int

func BenchmarkMA127(b *testing.B){
 for _,n:=range []int{0,4096,16384,32768}{
  b.Run(fmt.Sprintf("context/%d",n),func(b *testing.B){
   x:=ma127Input(2,n);b.ReportAllocs();b.ResetTimer()
   for range b.N{sink127=newPDContext(x)}
  })
 }
 for _,mode:=range []string{"small","preset","fallback","blocked","native"}{
  b.Run("worker/"+mode,func(b *testing.B){
   sizes:=ma127Sizes(mode); raw:=make([][]byte,12)
   for i:=range raw{raw[i]=ma127Input(i,sizes[i%len(sizes)])}
   b.ReportAllocs(); b.ResetTimer()
   sum:=0
   for range b.N{
    c:=ma127Worker(mode)
    for _,x:=range raw{y,_:=c.encode(x);sum+=len(y)}
   }
   size127=sum
  })
 }
}
