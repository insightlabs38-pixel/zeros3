package main
import(
 "bytes"
 "math/rand"
 "testing"
)
func ma3060Oracle(a,b []byte,back bool)int{
 k,hi,score:=0,0,0
 for i:=0;i<min(len(a),len(b));i++{
  p,q:=i,i;if back{p,q=len(a)-1-i,len(b)-1-i}
  if a[p]==b[q]{score++}else{score--}
  if score>hi{hi=score;k=i+1}
 }
 return k
}
func TestMA3060Oracle(t *testing.T){
 rng:=rand.New(rand.NewSource(4096073))
 checks:=0
 for r:=0;r<1536;r++{
  n:=r*11%8192
  a,b:=make([]byte,n),make([]byte,n+13);_,_=rng.Read(a);_,_=rng.Read(b)
  for i:=range a{if (i+r%97)%23<r%24{b[i]=a[i]}}
  for _,back:=range []bool{true,false}{
   if got,want:=xdResidReach(a,b,back),ma3060Oracle(a,b,back);got!=want{t.Fatalf("n=%d back=%t %d vs %d",n,back,got,want)}
   checks++
  }
 }
 n:=8192
 a:=bytes.Repeat([]byte{3},n)
 for _,shape:=range []string{"late-winner","late-tie","all-equal","all-different"} {
  b:=bytes.Clone(a)
  for i:=range b {
   if shape=="all-different" || shape=="late-winner" && i<n/3 || shape=="late-tie" && i>=n/4 && i<n*3/4{b[i]=88}
  }
  for _,back:=range []bool{false,true}{if got,want:=xdResidReach(a,b,back),ma3060Oracle(a,b,back);got!=want{t.Fatalf("%s back %t %d vs %d",shape,back,got,want)};checks++}
 }
 t.Logf("MA3060 exact reach controls=%d",checks)
}
