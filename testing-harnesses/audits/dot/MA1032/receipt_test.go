package main

import ("testing";"bytes";"os";"io";"compress/gzip";"math/rand";"slices";"reflect";"crypto/sha256";"fmt")

func ma1032Inputs(t testing.TB) map[string][][]byte {
 t.Helper()
 out:=make(map[string][][]byte)
 for _,p:=range []struct{name,a,b string}{
  {"jq","jq-1.7.tar.gz","jq-1.8.1.tar.gz"},
  {"nginx","release-1.26.3.tar.gz","release-1.29.4.tar.gz"},
  {"curl","curl-8_15_0.tar.gz","curl-8_17_0.tar.gz"},
 } {
  for _,name:=range []string{p.a,p.b} {
   f,e:=os.Open("../../ma849/archives/"+name); if e!=nil {t.Fatal(e)}
   g,e:=gzip.NewReader(f);if e!=nil{t.Fatal(e)}
   b,e:=io.ReadAll(io.LimitReader(g,2128<<10));g.Close();f.Close();if e!=nil{t.Fatal(e)}
   out[p.name]=append(out[p.name],b)
  }
 }
 r:=rand.New(rand.NewSource(85702));a,b:=make([]byte,2<<20),make([]byte,2<<20);r.Read(a);r.Read(b)
 out["different"]=[][]byte{a,b}
 out["repeated"]=[][]byte{bytes.Repeat([]byte("01234567"),1<<17),bytes.Repeat([]byte("71012345"),1<<17)}
 return out
}
func ma1032CheckOps(t *testing.T, bases [][]byte,target []byte, o []dwDcoreOp) {
 t.Helper()
 n:=int64(0)
 for _,v:=range o {
  if v.TPos!=n||v.N<=0||n+v.N>int64(len(target)){t.Fatal("invalid op range")}
  b:=v.Lit
  if v.Base>=0 {b=bases[v.Base][v.Off:v.Off+v.N]}
  if !bytes.Equal(b,target[n:n+v.N]) {t.Fatal("not exact restoration")}
  n+=v.N
 }
 if n!=int64(len(target)){t.Fatal("short restore")}
}
func TestMA1032Exact(t *testing.T) {
 m:=ma1032Inputs(t)
 for _,name:=range []string{"jq","nginx","curl","different","repeated","empty-table"} {
  a:=m[name];if name=="empty-table" {a=[][]byte{nil,m["different"][1][:15000]}}
  for _,w:=range []int{4,16,31,64} {
   p:=dwDcoreDefaultParams();p.Window=w;p.MaxAnchors=1<<15
   base,target:=a[0],a[1]
   multi:=[][]byte{nil,base,nil,base[:len(base)/7]}
   old,e:=dwDcoreBuildIndex(multi,p);if e!=nil{t.Fatal(e)}
   for _,makeIdx:=range []func([][]byte,dwDcoreParams,*[]uint64)(*dwDcoreIndex,error){ma1032BuildRoll,ma1032BuildLayout,ma1032BuildBoth}{
    buf:=make([]uint64,len(old.table));for i:=range buf {buf[i]=1}
    x,e:=makeIdx(multi,p,&buf);if e!=nil||buf!=nil||!reflect.DeepEqual(old,x){t.Fatalf("%s %d table mismatch %v",name,w,e)}
    for _,loc:=range []int{0,24} {
     want:=old.MatchLocal(target,loc)
     for _,ops:=range [][]dwDcoreOp{x.MatchLocalMA1032Roll(target,loc),x.MatchLocalMA1032Guard(target,loc)} {
      if !slices.EqualFunc(want,ops,func(a,b dwDcoreOp)bool{return a.TPos==b.TPos&&a.N==b.N&&a.Base==b.Base&&a.Off==b.Off&&bytes.Equal(a.Lit,b.Lit)}){t.Fatalf("%s %d %d op mismatch",name,w,loc)}
      ma1032CheckOps(t,multi,target,ops)
     }
    }
   }
   r:=bytes.NewReader(base);sum:=sha256.Sum256(base)
   x,e:=dwDcoreBuildWIndex(r,int64(len(base)),p,2,&sum);if e!=nil{t.Fatal(e)}
   y,e:=dwDcoreBuildWIndexMA1032Roll(r,int64(len(base)),p,2,&sum);if e!=nil||!reflect.DeepEqual(x,y){t.Fatalf("windowed build %s %d %v",name,w,e)}
  }
 }
}
var ma1032I *dwDcoreIndex
var ma1032W *dwDcoreWIndex
var ma1032O []dwDcoreOp
func BenchmarkMA1032(b *testing.B) {
 m:=ma1032Inputs(b)
 for _,name:=range []string{"jq","nginx","curl","different","tiny","empty"} {
  a:=m[name];if name=="tiny"{a=[][]byte{m["jq"][0][:512],m["jq"][1][:512]}}
  if name=="empty"{a=[][]byte{nil,m["different"][1][:100<<10]}}
  base,target:=a[0],a[1];p:=dwDcoreDefaultParams();p.MaxAnchors=1<<16
  bases:=[][]byte{base};x,e:=dwDcoreBuildIndex(bases,p);if e!=nil{b.Fatal(e)}
  r:=bytes.NewReader(base);sum:=sha256.Sum256(base)
  for _,z:=range []struct{name string; f func([][]byte,dwDcoreParams,*[]uint64)(*dwDcoreIndex,error)}{
   {"base",dwDcoreBuildIndexInto},{"layout",ma1032BuildLayout},{"roll",ma1032BuildRoll},{"both",ma1032BuildBoth},{"aa",dwDcoreBuildIndexInto},
  } {
   b.Run(fmt.Sprintf("%s/build/%s",name,z.name),func(b *testing.B){b.ReportAllocs();b.SetBytes(int64(len(base)));scratch:=make([]uint64,len(x.table)); for b.Loop(){ma1032I,_=z.f(bases,p,&scratch);scratch=ma1032I.table}})
  }
  for _,z:=range []struct{name string; f func([]byte,int)[]dwDcoreOp}{{"base",x.MatchLocal},{"roll",x.MatchLocalMA1032Roll},{"guard",x.MatchLocalMA1032Guard},{"aa",x.MatchLocal}} {
   b.Run(fmt.Sprintf("%s/match/%s",name,z.name),func(b *testing.B){b.ReportAllocs();b.SetBytes(int64(len(target)));for b.Loop(){ma1032O=z.f(target,0)}})
  }
  if len(base)>512 {
   for _,z:=range []struct{name string; f func(io.ReaderAt,int64,dwDcoreParams,int,*[32]byte)(*dwDcoreWIndex,error)}{{"base",dwDcoreBuildWIndex},{"roll",dwDcoreBuildWIndexMA1032Roll},{"aa",dwDcoreBuildWIndex}}{
    b.Run(fmt.Sprintf("%s/windowbuild/%s",name,z.name),func(b *testing.B){b.ReportAllocs();b.SetBytes(int64(len(base)));for b.Loop(){ma1032W,_=z.f(r,int64(len(base)),p,2,&sum)}})
   }
  }
 }
}
