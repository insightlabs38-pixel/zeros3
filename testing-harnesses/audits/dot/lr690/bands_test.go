package lrc

import (
 "fmt"
 "hash/crc32"
 "math/bits"
 "testing"
)

func BenchmarkChecksumIrregularSizes(b *testing.B) {
 for _,size:=range []int{511,1019,1023,1531,2043,2047,2390,4091,4095,8179,8191,135220,1122053}{
  frame:=input(size,uint64(size*23))
  n:=uint32(len(frame)-5)
  for _,mode:=range []bool{false,true}{
   b.Run(fmt.Sprintf("bytes=%d/pop=%d/algebra=%t",size,bits.OnesCount32(n),mode),func(b *testing.B){
    b.ReportAllocs()
    var sum uint32
    if mode {
     for b.Loop() {sum^=algebra(frame[:5],n)}
    } else {
     for b.Loop() {sum^=crc32.Checksum(frame,castagnoli)}
    }
    output=sum
   })
  }
 }
}
