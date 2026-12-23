package refs
import ("encoding/hex";"fmt";"strings";"testing";"crypto/sha256")
type ref struct{ sum string; n int64 }
var sink []ref
func refs(raw []byte, mode int) []ref {
 n:=len(raw)/32
 out:=make([]ref,n,n+4)
 var all string
 switch mode {
 case 1: all=hex.EncodeToString(raw)
 case 2:
  var b strings.Builder; b.Grow(n*64);var tmp [64]byte
  for i:=range n {hex.Encode(tmp[:],raw[i*32:(i+1)*32]);b.Write(tmp[:])}
  all=b.String()
 }
 for i:=range out {
  s:=""
  if mode==0{s=hex.EncodeToString(raw[i*32:(i+1)*32])}else{s=all[i*64:(i+1)*64]}
  out[i]=ref{s,65536}
 }
 return out
}
func BenchmarkRefSlab(b *testing.B) {
 for _,n:=range []int{5,36,108,512,4096,16384}{
  raw:=make([]byte,n*32)
  for i:=range n {s:=sha256.Sum256([]byte(fmt.Sprint(i)));copy(raw[i*32:],s[:])}
  for mode:=range 3 {
   b.Run(fmt.Sprintf("%d/%d",n,mode),func(b *testing.B){b.ReportAllocs();for b.Loop(){sink=refs(raw,mode)}})
  }
 }
}
