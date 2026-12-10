package ma720
import (
 "fmt"
 "slices"
 "strings"
 "testing"
)
type oRow struct{seq int}
type vRow struct{seq int}
func alternateSeal[V any](o *nsOverlay[V], mode string){
 if o.m==nil{return}
 const fill=nsBlockMax*3/4
 o.blocks=nil
 if mode=="index"{
  payload:=make([]nsKV[V],0,len(o.m))
  for k,v:=range o.m{payload=append(payload,nsKV[V]{k,v})}
  idx:=make([]int,len(payload));for i:=range idx{idx[i]=i}
  slices.SortFunc(idx,func(a,b int)int{return strings.Compare(payload[a].k,payload[b].k)})
  for len(idx)>0{
   n:=min(fill,len(idx));b:=make([]nsKV[V],n)
   for i,j:=range idx[:n]{b[i]=payload[j]}
   o.blocks=append(o.blocks,b);idx=idx[n:]
  }
 }else{
  keys:=make([]string,0,len(o.m));for k:=range o.m{keys=append(keys,k)}
  if mode=="keys-func"{slices.SortFunc(keys,strings.Compare)}else{slices.Sort(keys)}
  for len(keys)>0{
   n:=min(fill,len(keys));b:=make([]nsKV[V],n)
   for i,k:=range keys[:n]{b[i]=nsKV[V]{k,o.m[k]}}
   o.blocks=append(o.blocks,b);keys=keys[n:]
  }
 }
 o.n,o.m=len(o.m),nil
 o.lgen,o.bgen=o.epoch,make([]uint64,len(o.blocks))
 for i:=range o.bgen{o.bgen[i]=o.epoch}
}
func key(i,width int)string{return fmt.Sprintf("bucket-%02d\x00%s/subdir/%06d/%010d",i%10,strings.Repeat("x",width),i%171,i)}
func fixture[V any](n,width int, value func(int)V)map[string]V{
 m:=make(map[string]V,n)
 for i:=range n{m[key(i,width)]=value(i)}
 return m
}
func check[V any](t *testing.T, m map[string]V, val func(V,V)bool){
 for _,mode:=range []string{"keys","keys-func","index"}{
 a,b:=&nsOverlay[V]{m:m,epoch:19},&nsOverlay[V]{m:m,epoch:19}
 a.seal();alternateSeal(b,mode)
 if a.n!=b.n||b.n!=len(m)||b.m!=nil||a.lgen!=b.lgen||!slices.Equal(a.bgen,b.bgen)||len(a.blocks)!=len(b.blocks){t.Fatal("geometry")}
 aa,bb:=a.snapshot(),b.snapshot()
 if a.epoch!=b.epoch{t.Fatal("epoch")}
 for i:=range aa{
  if len(aa[i])!=len(bb[i]){t.Fatal("block length")}
  for j,v:=range aa[i]{if r:=bb[i][j]; r.k!=v.k||!val(r.v,v.v){t.Fatal("wrong key or value")}}
 }
 if len(bb)>0 {
  prev:=bb[0][0]
  alternateSeal(b,mode)
  if r:=b.snapshot()[0][0];prev.k!=r.k||!val(prev.v,r.v){t.Fatal("not idempotent")}
 }
 }
}
func TestMA720SealDifferential(t *testing.T){
 for _,n:=range []int{0,1,191,192,193,3999,32768}{
  check(t,fixture(n,32,func(i int)*oRow{return &oRow{i}}),func(a,b *oRow)bool{return a==b})
  check(t,fixture(n,32,func(i int)[]*vRow{return []*vRow{{i},{i+1},{i+2}}}),slices.Equal[[]*vRow])
 }
}
var oSink *nsOverlay[*oRow]
var vSink *nsOverlay[[]*vRow]
func BenchCase[V any](b *testing.B,n int, buf map[string]V,sink **nsOverlay[V]){
 for _,mode:=range []string{"stock","keys","keys-func","index"}{
  b.Run(fmt.Sprintf("%d/%s",n,mode),func(b *testing.B){
   b.ReportAllocs()
   for b.Loop(){
    o:=&nsOverlay[V]{m:buf,epoch:19}
    if mode!="stock"{alternateSeal(o,mode)}else{o.seal()}
    *sink=o
   }
  })
 }
}
func BenchmarkMA720Object(b *testing.B){for _,w:=range []int{0,96}{b.Run(fmt.Sprint(w),func(b *testing.B){for _,n:=range []int{1500,32768}{BenchCase(b,n,fixture(n,w,func(i int)*oRow{return &oRow{i}}),&oSink)}})}}
func BenchmarkMA720History(b *testing.B){for _,w:=range []int{0,96}{b.Run(fmt.Sprint(w),func(b *testing.B){for _,n:=range []int{1500,32768}{BenchCase(b,n,fixture(n,w,func(i int)[]*vRow{return []*vRow{{i},{i+1},{i+2}}}),&vSink)}})}}
