package sealbench
import (
 "bytes"
 "crypto/sha256"
 "encoding/binary"
 "fmt"
 "math/rand"
 "testing"
)

func priorSeal(ents []agEnt,offset uint64)[]byte{
 b:=agFrame(agSealFrame,agSealPayload(ents))
 b=binary.LittleEndian.AppendUint64(b,offset)
 return append(b,agTrailMagic...)
}
func sealRows(n int,seed int64,wide bool)([]agEnt,uint64){
 rng:=rand.New(rand.NewSource(seed))
 e:=make([]agEnt,n);off:=int64(16)
 if wide{off+=1<<37}
 for i:=range e{
  var b [8]byte;binary.LittleEndian.PutUint64(b[:],uint64(i))
  l:=int64(13+rng.Intn(8192))
  if i%9==0{l=45}
  e[i]=agEnt{sha256.Sum256(b[:]),agLoc{seq:4,off:off,n:l,kind:1+byte(i%2)}}
  off+=l
 }
 return e,uint64(off)
}
func TestMA2751ExactSealBytes(t *testing.T){
 for i:=0;i<600;i++{
  n:=i%211
  if i%43==0{n=32768}
  aoff:=i%3==0
  e,off:=sealRows(n,int64(i),aoff)
  a,b:=priorSeal(e,off),fusedSeal(e,off)
  if !bytes.Equal(a,b){t.Fatal("wire differs",i,n,aoff)}
 }
}
var sealSink []byte
func BenchmarkMA2751Seal(b *testing.B){
 for _,n:=range []int{12,256,8192,32768}{
  e,off:=sealRows(n,2751,false)
  for _,fused:=range []bool{false,true}{
   b.Run(fmt.Sprintf("%d/fused_%v",n,fused),func(b *testing.B){
    b.ReportAllocs()
    for i:=0;i<b.N;i++{
     if fused{sealSink=fusedSeal(e,off)}else{sealSink=priorSeal(e,off)}
    }
   })
  }
 }
}
