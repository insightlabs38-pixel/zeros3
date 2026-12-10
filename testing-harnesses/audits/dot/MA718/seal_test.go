package ma718
import (
 "fmt"
 "slices"
 "testing"
)
type oRow struct{seq int}
type vRow struct{seq int}
func alternateSeal[V any](o *nsOverlay[V]){
 if o.m==nil{return}
 keys:=make([]string,0,len(o.m))
 for k:=range o.m{keys=append(keys,k)}
 slices.Sort(keys)
 const fill=nsBlockMax*3/4
 o.blocks=nil
 for len(keys)>0{
  n:=min(fill,len(keys))
  b:=make([]nsKV[V],n)
  for i,k:=range keys[:n]{b[i]=nsKV[V]{k,o.m[k]}}
  o.blocks=append(o.blocks,b)
  keys=keys[n:]
 }
 o.n,o.m=len(o.m),nil
 o.lgen,o.bgen=o.epoch,make([]uint64,len(o.blocks))
 for i:=range o.bgen{o.bgen[i]=o.epoch}
}
func key(i int)string{return fmt.Sprintf("bucket-%02d\x00subdir/%06d/%010d",i%10,i%171,i)}
func fixture[V any](n int, value func(int)V)map[string]V{
 m:=make(map[string]V,n)
 for i:=range n{m[key(i)]=value(i)}
 return m
}
func check[V any](t *testing.T, m map[string]V, val func(V,V)bool){
 a,b:=&nsOverlay[V]{m:m,epoch:19},&nsOverlay[V]{m:m,epoch:19}
 a.seal();alternateSeal(b)
 if a.n!=b.n||b.n!=len(m)||b.m!=nil||a.lgen!=b.lgen||!slices.Equal(a.bgen,b.bgen)||len(a.blocks)!=len(b.blocks){t.Fatal("geometry")}
 aa,bb:=a.snapshot(),b.snapshot()
 if a.epoch!=b.epoch{t.Fatal("epoch")}
 for i:=range aa{
  if len(aa[i])!=len(bb[i]){t.Fatal("block length")}
  for j,v:=range aa[i]{if r:=bb[i][j]; r.k!=v.k||!val(r.v,v.v){t.Fatal("wrong key or value")}}
 }
 if len(bb)>0 {
  prev:=bb[0][0]
  alternateSeal(b)
  if r:=b.snapshot()[0][0];prev.k!=r.k||!val(prev.v,r.v){t.Fatal("not idempotent")}
 }
}
func TestMA718SealDifferential(t *testing.T){
 for _,n:=range []int{0,1,191,192,193,3999,32768}{
  check(t,fixture(n,func(i int)*oRow{return &oRow{i}}),func(a,b *oRow)bool{return a==b})
  check(t,fixture(n,func(i int)[]*vRow{return []*vRow{{i},{i+1},{i+2}}}),slices.Equal[[]*vRow])
 }
}
var oSink *nsOverlay[*oRow]
var vSink *nsOverlay[[]*vRow]
func BenchCase[V any](b *testing.B,n int, buf map[string]V,sink **nsOverlay[V]){
 for _,mode:=range []string{"stock","alternate"}{
  b.Run(fmt.Sprintf("%d/%s",n,mode),func(b *testing.B){
   b.ReportAllocs()
   for b.Loop(){
    o:=&nsOverlay[V]{m:buf,epoch:19}
    if mode=="alternate"{alternateSeal(o)}else{o.seal()}
    *sink=o
   }
  })
 }
}
func BenchmarkMA718Object(b *testing.B){for _,n:=range []int{1500,8192,32768}{BenchCase(b,n,fixture(n,func(i int)*oRow{return &oRow{i}}),&oSink)}}
func BenchmarkMA718History(b *testing.B){for _,n:=range []int{1500,8192,32768}{BenchCase(b,n,fixture(n,func(i int)[]*vRow{return []*vRow{{i},{i+1},{i+2}}}),&vSink)}}
