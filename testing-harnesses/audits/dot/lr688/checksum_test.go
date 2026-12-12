package lrc

import (
 "encoding/binary"
 "fmt"
 "hash/crc32"
 "math/bits"
 "math/rand/v2"
 "testing"
)

type row [32]uint32
func mul(m row,x uint32) uint32 {
 var acc uint32
 for x!=0 {i:=bits.TrailingZeros32(x);acc^=m[i];x&=x-1}
 return acc
}
func square(m row) (out row) {for i,x:=range m {out[i]=mul(m,x)};return}
var power=func()(p [32]row){
 var m row
 m[0]=0x82f63b78
 for i:=1;i<len(m);i++{m[i]=1<<(i-1)}
 p[0]=square(square(square(m)))
 for i:=1;i<len(p);i++{p[i]=square(p[i-1])}
 return
}()
var castagnoli=crc32.MakeTable(crc32.Castagnoli)
const residue uint32=0x48674bc7
func algebra(header []byte,n uint32) uint32 {
 c:=crc32.Checksum(header,castagnoli)
 for n!=0 {i:=bits.TrailingZeros32(n);c=mul(power[i],c);n&=n-1}
 return c^residue
}
func input(size int,seed uint64) []byte {
 b:=make([]byte,5+size+4)
 b[0]=1
 binary.LittleEndian.PutUint32(b[1:],uint32(size+4))
 r:=rand.New(rand.NewPCG(seed,3)); for i:=5;i<5+size;i++ {b[i]=byte(r.Uint64())}
 binary.LittleEndian.PutUint32(b[5+size:],crc32.Checksum(b[5:5+size],castagnoli))
 return b
}
func TestWriterChecksums(t *testing.T) {
 for s:=range 4096 {
   size:=s
   if s%127==0 {size=s*257}
   b:=input(size,uint64(s))
   if x,y:=algebra(b[:5],uint32(len(b)-5)),crc32.Checksum(b,castagnoli);x!=y{t.Fatalf("size=%d: %08x vs %08x",size,x,y)}
 }
}
var output uint32
func BenchmarkWriterCRC32C(b *testing.B) {
 for _,size:=range []int{100,500,2048,8192,32768,131072,1048576}{
  frame:=input(size,uint64(size))
  for _,mode:=range []bool{false,true}{
   b.Run(fmt.Sprintf("bytes=%d/algebra=%t",size,mode),func(b *testing.B){
    b.ReportAllocs()
    var sum uint32
    if mode {
     for b.Loop() {sum^=algebra(frame[:5],uint32(len(frame)-5))}
    } else {
     for b.Loop() {sum^=crc32.Checksum(frame,castagnoli)}
    }
    output=sum
   })
  }
 }
}
