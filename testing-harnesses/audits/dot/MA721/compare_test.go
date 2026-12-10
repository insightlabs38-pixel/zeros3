package ma721

import (
 "bytes"
 "encoding/binary"
 "fmt"
 "math/rand"
 "strings"
 "testing"
)

func bytesCandidate(b []byte,s string)int{return bytes.Compare(b,[]byte(s))}
func stringCandidate(b []byte,s string)int{return strings.Compare(string(b),s)}
func wordsCandidate(b []byte,s string)int{
 n:=min(len(b),len(s))
 i:=0
 for ;i+8<=n;i+=8{
  x:=binary.BigEndian.Uint64(b[i:])
  y:=binary.BigEndian.Uint64([]byte(s[i:i+8]))
  if x<y{return -1}
  if x>y{return 1}
 }
 return nsCmpBS(b[i:],s[i:])
}
func hybrid(b []byte,s string)int{if min(len(b),len(s))<24{return nsCmpBS(b,s)};return wordsCandidate(b,s)}
var sink int

func TestMA721Lexicographic(t *testing.T){
 r:=rand.New(rand.NewSource(721))
 candidates:=[]func([]byte,string)int{bytesCandidate,stringCandidate,wordsCandidate,hybrid}
 check:=func(a,b []byte){
  want:=nsCmpBS(a,string(b))
  for i,f:=range candidates{if got:=f(a,string(b));got!=want{t.Fatalf("candidate %d result %d want %d",i,got,want)}}
 }
 for i:=range 7200{
  a:=make([]byte,r.Intn(1024))
  r.Read(a);b:=append([]byte(nil),a...)
  n:=r.Intn(len(b)+1)
  if n<len(b)&&i%3==0{b[n]^=255}
  if i%3==1{b=b[:n]}
  check(a,b);check(b,a)
 }
 check(nil,[]byte{});check(nil,[]byte{0});check([]byte{0xff},[]byte{0})
 a:=[]byte(strings.Repeat("ab\x00",200))
 b:=string(a)
 if n:=testing.AllocsPerRun(1000,func(){sink=wordsCandidate(a,b)});n!=0{t.Fatalf("word candidate allocates: %f",n)}
}

func BenchmarkMA721Compare(b *testing.B){
 for _,prefix:=range []int{0,8,48,192}{
 for _,form:=range []string{"first-byte","prefix","equal","shorter"}{
  a:=strings.Repeat("x",prefix)+"A"
  z:=strings.Repeat("x",prefix)+"B"
  switch form{
  case "first-byte":z="Z"+z[1:]
  case "equal":z=a
  case "shorter":z=a[:prefix]
  }
  q:=[]byte(a)
  b.Run(fmt.Sprintf("%d/%s",prefix,form),func(b *testing.B){
   for _,candidate:=range []struct{name string;f func([]byte,string)int}{{"stock",nsCmpBS},{"bytes",bytesCandidate},{"string",stringCandidate},{"word",wordsCandidate},{"hybrid",hybrid}}{
    b.Run(candidate.name,func(b *testing.B){b.ReportAllocs();for b.Loop(){sink=candidate.f(q,z)}})
   }
  })
 }
 }
}
