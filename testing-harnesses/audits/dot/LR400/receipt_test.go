package main
import ("testing";"bytes";"os";"io";"compress/gzip";"compress/zlib";"crypto/sha256";"math/rand";"slices";"time")

type lr400Obj struct { fam,age,pos int; data []byte; sha [32]byte }
type lr400Price struct { bytes, pages int; nanos int64 }
func lr400Load(t *testing.T) []lr400Obj {
 var out []lr400Obj
 for i,cohort:=range [][]string{
  {"jq-1.6.tar.gz","jq-1.7.tar.gz","jq-1.8.1.tar.gz"},
  {"release-1.26.3.tar.gz","release-1.28.0.tar.gz","release-1.29.4.tar.gz"},
  {"curl-8_10_1.tar.gz","curl-8_15_0.tar.gz","curl-8_17_0.tar.gz"},
 } {
  for j,f:=range cohort {
   fd,e:=os.Open("../../ma849/archives/"+f);if e!=nil{t.Fatal(e)}
   g,e:=gzip.NewReader(fd);if e!=nil{t.Fatal(e)}
   b,e:=io.ReadAll(io.LimitReader(g,2304<<10));g.Close();fd.Close();if e!=nil{t.Fatal(e)}
   for k:=0;k+(144<<10)<=len(b);k+=144<<10 {
    a:=b[k:k+(144<<10)]
    out=append(out,lr400Obj{i,j,k/(144<<10),a,sha256.Sum256(a)})
   }
  }
 }
 return out
}
func lr400Pair(t *testing.T,x *dwDcoreIndex,b,y lr400Obj) lr400Price {
 t.Helper()
 began:=time.Now()
 ops:=x.Match(y.data)
 raw,refs,e:=xdEncodeOpsPol([]xdSrc{{b.sha,b.data}},xdFromDw(ops),y.data,y.sha,xdEncOpts{span:32<<10,resid:true,demote:true})
 if e!=nil{t.Fatal(e)}
 elapsed:=time.Since(began)
 h,more,e:=xdParseHeader(raw);if e!=nil||more||h.sha!=y.sha||h.total!=int64(len(raw)) {t.Fatalf("bad native receipt %v %v",more,e)}
 if len(refs)>1||len(refs)!=len(h.bases)||len(refs)==1&&refs[0].SHA!=b.sha {t.Fatal("base references differ")}
 var got []byte
 touched:=make([]map[int64]bool,len(h.frames))
 for i,f:=range h.frames {
  oo,e:=xdDecodeFrame(&h,i,raw[f.poff:f.poff+f.plen]);if e!=nil{t.Fatal(e)}
  seen:=make(map[int64]bool)
  for _,a:=range oo {
   if a.base<0 {got=append(got,a.lit...);continue}
   for j:=a.off>>16;j<=(a.off+a.n-1)>>16;j++ {seen[j]=true}
   p:=b.data[a.off:a.off+a.n]
   if len(a.res)!=0 {for j,v:=range p {got=append(got,v+a.res[j])}} else {got=append(got,p...)}
  }
  touched[i]=seen
 }
 if !bytes.Equal(got,y.data){t.Fatal("native window decoded differently")}
 var pages []int
 r:=rand.New(rand.NewSource(2469))
 for range 28 {
  lo:=int64(r.Intn(len(y.data)-(4<<10)+1))
  all:=map[int64]bool{}
  for i,f:=range h.frames {if f.tpos<lo+(4<<10)&&f.tpos+f.span>lo {for e:=range touched[i]{all[e]=true}}}
  pages=append(pages,len(all))
 }
 slices.Sort(pages)
 return lr400Price{len(raw),pages[(95*len(pages)+99)/100-1],elapsed.Nanoseconds()}
}

func TestLR400HistoricalPrior(t *testing.T) {
 obj:=lr400Load(t)
 p:=rsDefaultParams()
 fs:=make([][]rsFeat,len(obj));ls:=make([]uint8,len(obj))
 for i,o:=range obj {fs[i],ls[i]=p.features(o.data)}
 idx:=newRSIndex(p,fs,ls)
 ix:=make(map[int32]*dwDcoreIndex)
 for vi,y:=range obj {
  if y.age!=2||y.pos%2!=0 {continue}
  v:=int32(vi)
  elig:=func(id int32)bool{b:=obj[id];return id!=v&&b.sha!=y.sha&&(b.age<y.age||b.fam==y.fam)}
  var keyHint []int32
  for i,b:=range obj{if b.fam==y.fam&&b.age<y.age&&b.pos==y.pos&&elig(int32(i)){keyHint=append(keyHint,int32(i))}}
  all:=idx.rank(v,int64(len(y.data)),elig,nil,nil)
  keyed:=idx.rank(v,int64(len(y.data)),elig,keyHint,nil)
  hist:=idx.rank(v,int64(len(y.data)),func(id int32)bool{b:=obj[id];return elig(id)&&b.fam==y.fam&&b.age<y.age},keyHint,nil)
  decoy:=idx.rank(v,int64(len(y.data)),func(id int32)bool{b:=obj[id];return elig(id)&&b.fam==(y.fam+1)%3&&b.age<y.age},nil,nil)
  var independent bytes.Buffer;w:=zlib.NewWriter(&independent);w.Write(y.data);w.Close()
  got:=make(map[int32]lr400Price)
  price:=func(id int32)lr400Price {
   if x,ok:=got[id];ok{return x}
   x:=ix[id]
   if x==nil {
    q:=dwDcoreDefaultParams();q.MaxAnchors=1<<15
    var e error;x,e=dwDcoreBuildIndex([][]byte{obj[id].data},q);if e!=nil{t.Fatal(e)}
    ix[id]=x
   }
   z:=lr400Pair(t,x,obj[id],y);got[id]=z;return z
  }
  capRows:=func(x []rsCand,k int)[]rsCand{return x[:min(k,len(x))]}
  fill:=func(a,b []rsCand,k int) []rsCand {
   out:=slices.Clone(a); for _,f:=range b {
    if len(out)>=k {break}
    if !slices.ContainsFunc(out,func(q rsCand)bool{return q.u==f.u}) {out=append(out,f)}
   }
   return out
  }
  gated:=capRows(hist,1)
  if len(gated)>0&&len(all)>0&&gated[0].cov*2<all[0].cov {gated=nil}
  for _,k:=range []int{1,2,4} {
   for _,a:=range []struct{name string; c []rsCand}{
    {"stock",capRows(all,k)},{"keyed",capRows(keyed,k)},{"history1",fill(capRows(hist,1),all,k)},{"guarded",fill(gated,all,k)},
    {"permuted1",fill(capRows(decoy,1),all,k)},{"stock-aa",capRows(all,k)},
    {"oracle-union",fill(fill(capRows(all,12),capRows(hist,12),24),keyed,36)},
   } {
    best:=lr400Price{bytes:independent.Len()};winner:=int32(-1);var ns int64
    for _,r:=range a.c {p:=price(r.u);ns+=p.nanos;if p.bytes<best.bytes {best=p;winner=r.u}}
    t.Logf("LR400 f=%d pos=%d budget=%d lane=%s candidates=%d bytes=%d pages95=%d best=%d independent=%d rank-count=%d history-count=%d ns=%d",
     y.fam,y.pos,k,a.name,len(a.c),best.bytes,best.pages,winner,independent.Len(),len(all),len(hist),ns)
   }
  }
 }
}
