package main

import (
 "bytes"
 "crypto/sha256"
 "encoding/binary"
 "encoding/hex"
 "strings"
 "testing"
)

func generatedUUIDs() []string {
 out:=make([]string,4096)
 for i:=range out{
  x:=sha256.Sum256(binary.LittleEndian.AppendUint64(nil,uint64(i)))
  // Timestamp-varying v7 like the native store UUIDs, without using machine time.
  x[0],x[1],x[2],x[3],x[4],x[5]=1,0x9b,0x89,0x52,byte(i>>8),byte(i)
  x[6]=x[6]&15|0x70;x[8]=x[8]&63|0x80
  s:=hex.EncodeToString(x[:16]);out[i]=s[:8]+"-"+s[8:12]+"-"+s[12:16]+"-"+s[16:20]+"-"+s[20:]
 }
 return out
}
func TestOldAndCandidateUUIDExact(t *testing.T) {
 f:=generatedUUIDs()
 test:=func(v string){
   x,a:=parseLegacy(v);y,b:=parseCandidate(v)
   if x!=y||a!=b{t.Fatalf("mismatch for %q: %x/%t versus %x/%t",v,x,a,y,b)}
 }
 for _,s:=range f{test(s);test(strings.ToUpper(s));test(s[:len(s)-1]);test(s+"x")}
 for _,s:=range []string{f[0],f[1024],f[2048],f[4095],strings.Repeat("0",36),""}{
  for p:=range len(s){for i:=range 256{var b []byte;b=append(b,s...);b[p]=byte(i);test(string(b))}}
 }
 test(string(bytes.Repeat([]byte{0},36)))
}
var uuidSink [16]byte
func BenchmarkUUIDFrozen(b *testing.B){
 files:=generatedUUIDs()
 for _,reg:=range []string{"valid","mixed"}{
  corpus:=append([]string(nil),files...)
  if reg=="mixed"{for i:=0;i<len(corpus);i+=3{corpus[i]=strings.ToUpper(corpus[i])}}
  for _,a:=range []struct{name string; fn func(string)([16]byte,bool)}{{"base",parseLegacy},{"candidate",parseCandidate},{"alias",parseLegacy}}{
   b.Run(reg+"/"+a.name,func(b *testing.B){
    b.ReportAllocs()
    for i:=0;i<b.N;i++{
     a,_:=a.fn(corpus[i&(len(corpus)-1)]);uuidSink=a
    }
   })
  }
 }
}
