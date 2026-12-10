package main
import ("testing";"bytes";"os";"io";"compress/gzip";"math/rand";"slices";"reflect";"encoding/json";"fmt";"context";"crypto/sha256";"sync/atomic";"time";"runtime")
var ma1036RankCalls,ma1036Inversions atomic.Int64
var ma1036Stock atomic.Bool
func ma1036Archive(t testing.TB,name string) []byte {
 t.Helper()
 f,e:=os.Open("../../ma808/inputs/"+name);if e!=nil {t.Fatal(e)}
 g,e:=gzip.NewReader(f);if e!=nil{t.Fatal(e)}
 b,e:=io.ReadAll(io.LimitReader(g,3200<<10));g.Close();f.Close();if e!=nil{t.Fatal(e)}
 return b
}
func ma1036Variants(t testing.TB,f string) [][]byte {
 b:=ma1036Archive(t,f)
 var out [][]byte
 for i:=range 10 {
  a:=slices.Clone(b[i*(112<<10):i*(112<<10)+(224<<10)])
  // Four similar candidates within each small region, two unrelated regions.
  for j:=range 4 {
   q:=slices.Clone(a)
   begin:=1024+j*(32<<10)
   copy(q[begin:],genRandomBytes(int64(71691+i*101+j),1024))
   out=append(out,q)
  }
 }
 return out
}
func TestMA1036NativeRegion(t *testing.T) {
 for _,f:=range []string{"libarchive.tar.gz","git.tar.gz"} {
  all:=ma1036Variants(t,f)
  var want [2][32]byte
  for r:=range 3 {
   for _,arm:=range [][]int{{0,1,0},{1,0,0},{0,0,1}}[r] {
    ma1036Stock.Store(arm==0)
    l:=newAuthLab(t)
    // Two independent neighborhoods, each long enough to create a ranking.
    var items [][]byte
    items=append(items,all[:8]...);items=append(items,all[21:29]...)
    for i,b:=range items {l.put(fmt.Sprintf("region-%02d",i),b)}
    p:=OptimizePolicy{AuthPolicy:AuthPolicy{Order:"oldest",MaxDepth:2,MaxBases:2,AllowDelta:true},Discovery:"region",Region:rsDefaultParams(),Profile:"archive",Locality:[]int{0}}
    p.Bucket="b"
    for j:=range 2 {
     p.Apply=j==1
     a0,b0:=ma1036RankCalls.Load(),ma1036Inversions.Load()
     var m,n runtime.MemStats;runtime.ReadMemStats(&m);start:=time.Now()
     v,e:=l.s.AuthorityOptimize(context.Background(),p);wall:=time.Since(start);runtime.ReadMemStats(&n);if e!=nil{t.Fatal(e)}
     cnt,inv:=ma1036RankCalls.Load()-a0,ma1036Inversions.Load()-b0
     if cnt==0||!p.Apply&&v.Encodes<1||p.Apply&&(v.Applied<1||v.Failed!=0){t.Fatalf("unexercised native rankings: ranks=%d encodes=%d applied=%d",cnt,v.Encodes,v.Applied)}
     rec:=struct{Options,Encodes,Applied int; Planned, Local OptimizeState; Changes []OptimizeChange}{v.Options,v.Encodes,v.Applied,v.Planned,v.Local,v.Changes}
     b,e:=json.Marshal(rec);if e!=nil{t.Fatal(e)}
     h:=sha256.Sum256(b)
     if r==0&&arm==0&&want[j]==([32]byte{}) {want[j]=h}
     if h!=want[j]{t.Fatalf("%s round=%d arm=%d apply=%v plan %x want %x",f,r,arm,p.Apply,h,want[j])}
     t.Logf("MA1036 fixture=%s round=%d arm=%d apply=%v ranks=%d gated=%d bytes=%d allocs=%d ns=%d hash=%x",f,r,arm,p.Apply,cnt,inv,n.TotalAlloc-m.TotalAlloc,n.Mallocs-m.Mallocs,wall.Nanoseconds(),h)
    }
    l.close();l.open();l.exact("reopened native region plan")
    read:=gf2SignedReader(t,l)
    for i,b:=range items {
     if i%4==0&&!bytes.Equal(read(fmt.Sprintf("region-%02d",i),333,4096),b[333:333+4096]){t.Fatal("signed region range differs")}
    }
    l.close();if e:=os.RemoveAll(l.dir);e!=nil{t.Fatal(e)}
   }
  }
 }
}
func TestMA1036HoldoutLeaf(t *testing.T) {
 ma1036Stock.Store(false)
 for _,f:=range []string{"libarchive.tar.gz","git.tar.gz","synthetic-common","synthetic-rare"} {
  x:=ma1036Index(t,f)
  for _,k:=range []int{1,8,24,65,300} {
   x.p.Short=k
   for _,v:=range []int32{0,1,8,21,30} {
    ok:=func(u int32)bool{return u!=v&&u%11!=3}
    extra:=[]int32{1,2,4}
    var hint []int32
    if v==0 {hint=make([]int32,len(x.feats[0]));for i:=range hint{hint[i]=int32(i%7)}}
    a,b:=x.rank(v,234829,ok,extra,hint),x.ma1036OldRank(v,234829,ok,extra,hint)
    if !reflect.DeepEqual(a,b){t.Fatalf("%s k%d v%d rank mismatch",f,k,v)}
   }
  }
 }
}
func ma1036Index(t testing.TB,f string) *rsIndex {
 p:=rsDefaultParams()
 var fs [][]rsFeat;var ls []uint8
 if f=="synthetic-common"||f=="synthetic-rare" {
  r:=rand.New(rand.NewSource(47778));hs:=make([]uint64,3900);for i:=range hs{hs[i]=r.Uint64()}
  for i:=range 4000 {
   n:=80;if i%5==0{n=902}
   a:=make([]rsFeat,0,n)
   for range n{j:=r.Intn(len(hs));if f=="synthetic-common"&&j%15>1{j%=6};z:=rsFeat{h:hs[j],pos:uint32(len(a)),lvl:uint8(7+r.Intn(4))};a=append(a,z)}
   fs=append(fs,a);ls=append(ls,7)
  }
 } else {
  for _,a:=range ma1036Variants(t,f) {f,l:=p.features(a);fs=append(fs,f);ls=append(ls,l)}
 }
 return newRSIndex(p,fs,ls)
}
var ma1036RankSink []rsCand
func BenchmarkMA1036(b *testing.B) {
 for _,f:=range []string{"libarchive.tar.gz","git.tar.gz","synthetic-common","synthetic-rare"} {
  x:=ma1036Index(b,f)
  for _,v:=range []int32{0,21} {
   for j,m:=range []bool{true,false,true,false} {
    b.Run(fmt.Sprintf("%s/v%d/%d",f,v,j),func(b *testing.B){
     ma1036Stock.Store(m);b.ReportAllocs()
     ok:=func(u int32)bool{return u!=v&&u%11!=3}
     extra:=[]int32{1,2,4}
     for b.Loop(){ma1036RankSink=x.rank(v,234829,ok,extra,nil)}
     b.StopTimer()
     before:=ma1036Inversions.Load()
     _=x.rank(v,234829,ok,extra,nil)
     b.ReportMetric(float64(ma1036Inversions.Load()-before),"invert")
    })
   }
  }
 }
}
