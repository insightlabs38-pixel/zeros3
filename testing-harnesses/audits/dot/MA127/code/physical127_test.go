package main

import (
 "bytes"
 "crypto/sha256"
 "encoding/binary"
 "fmt"
 "os"
 "testing"
)

func phy127Input(i,n int) []byte {
 x:=make([]byte,n)
 a:=uint64(i+17)
 for j:=range x{
  if i%7==0{a^=a<<13;a^=a>>7;a^=a<<17;x[j]=byte(a)}else{x[j]=("packs/dict/metadata-129586000\n")[(j+i)%29]}
 }
 if n>=8{binary.LittleEndian.PutUint64(x,uint64(i))}
 return x
}

func phy127Worker(mode string) *packCompressor {
 c:=newPackCompressor()
 if mode=="blocked" || (mode=="native"||mode=="native-direct"){c.blockLog=15}
 if mode=="native"{c.native=true}
 if mode=="preset" || mode=="blocked"{
  d:=bytes.Repeat([]byte("packs/dict/metadata-129586000\n"),512)
  c.blk=&packDict{data:d,sha:sha256.Sum256(d)}
  c.preset=mode=="preset"
 }
 return c
}
func phy127Sizes(mode string) []int {
 switch mode{
 case "fallback":return []int{768,4096,4097,65536,24,1024}
 case "blocked","native","native-direct":return []int{128,1024,65536,98304,768,4096}
 default:return []int{24,64,192,768,1024,4096}
 }
}
func TestMA127Physical(t *testing.T){
 orig:=pdSmallRecords
 defer func(){pdSmallRecords=orig}()
 for _,mode:=range []string{"small","preset","fallback","blocked","native","native-direct","toggle"}{
  t.Run(mode,func(t *testing.T){
   c:=phy127Worker(mode)
   sizes:=phy127Sizes(mode)
   fn,e:=os.CreateTemp(t.TempDir(),"pack127-*.pack");if e!=nil{t.Fatal(e)}
   b:=&packBuilder{f:fn,path:fn.Name(),w:newPackWriter(fn),off:packHeaderSize}
   var hdr [packHeaderSize]byte
   putPackHeader(hdr[:]);b.w.Write(hdr[:])
   dc:=packCodecDict
   if c.preset{dc=packCodecPresetDict}
   if c.blk!=nil{
    c.blk.copySHA=sha256.Sum256(append([]byte(packDictCopyMagic),c.blk.data...))
    b.addEncoded(c.blk.sha,len(c.blk.data),c.blk.data,dc)
   }
   var counts [8]int
   bytesStored:=0
   for i:=range 96{
    pdSmallRecords=mode!="toggle"||i%3!=1
    x:=phy127Input(i,sizes[i%len(sizes)])
    h:=sha256.Sum256(x)
    y,codec:=c.encode(x)
    if mode=="native-direct"{
      if out,ok:=c.encodeNative(x);ok{y,codec=out,packCodecNative}
    }
    d:=func([32]byte)(packDictValue,error){if c.blk==nil{return packDictValue{},fmt.Errorf("no dict")};return packDictValue{data:c.blk.data},nil}
    out,e:=decodePackPayloadD(codec,y,uint32(len(x)),h,nil,d,true)
    if e!=nil||!bytes.Equal(out,x){t.Fatalf("mode %s record %d codec %d: %v",mode,i,codec,e)}
    b.addEncoded(h,len(x),y,codec);counts[codec]++;bytesStored+=len(y)
   }
   pdSmallRecords=orig
   if c.blk!=nil{b.addDictCopy(c.blk,dc)}
   f,_,e:=b.Finish();if e!=nil{t.Fatal(e)}
   info,recs,e:=verifyPackFile(f);if e!=nil||len(recs)<96||info.records<96{t.Fatalf("verify pack: %v",e)}
   if mode=="native-direct"&&counts[packCodecNative]==0{t.Fatal("no native entry")}
   x,e:=os.ReadFile(f);if e!=nil{t.Fatal(e)}
   fmt.Printf("PACK127\t%s\t%d\t%d\t%x\t%v\t%t\n",mode,len(x),bytesStored,sha256.Sum256(x),counts,c.fw!=nil)
  })
 }
}
