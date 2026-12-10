package main
import ("testing";"crypto/sha256";"bytes";"io";"os";"compress/gzip";"math/rand";"fmt";"sync/atomic";"slices")

var ma1039Mode atomic.Int64
func ma1039Input(t testing.TB, kind string)([]byte,[]byte) {
 t.Helper()
 var a,b []byte
 if kind=="unrelated" {
  a,b=make([]byte,7<<20),make([]byte,7<<20)
  r:=rand.New(rand.NewSource(960526));r.Read(a);r.Read(b)
 } else {
  f,e:=os.Open("../../ma808/inputs/"+kind);if e!=nil{t.Fatal(e)}
  g,e:=gzip.NewReader(f);if e!=nil{t.Fatal(e)}
  a,e=io.ReadAll(io.LimitReader(g,7<<20));g.Close();f.Close();if e!=nil{t.Fatal(e)}
  b=slices.Clone(a)
  r:=rand.New(rand.NewSource(970619))
  for i:=1027;i<len(b);i+=29083 {
   k:=min(3072,len(b)-i)
   if i%5==0{r.Read(b[i:i+k])}else{for j:=0;j<k;j+=39{b[i+j]^=byte(i+j)}}
  }
 }
 return a,b
}
func TestMA1039Records(t *testing.T) {
 for _,kind:=range []string{"git.tar.gz","libarchive.tar.gz","unrelated"} {
  a,b:=ma1039Input(t,kind);ar,br:=bytes.NewReader(a),bytes.NewReader(b)
  h:=sha256.Sum256(a)
  for _,win:=range []int64{96<<10,768<<10} {
   q:=dwDcoreDefaultWParams();q.Window=win;q.Workers=1;q.Anchor.MaxAnchors=1<<17
   x,e:=dwDcoreBuildWIndex(ar,int64(len(a)),q.Anchor,2,&h);if e!=nil{t.Fatal(e)}
   for _,c:=range []int{1,2,3} {
    q.Segment=0;q.Coded=false;if c>1 {q.Segment=12<<10;q.Coded=c==3}
    q.Resid,q.Demote=q.Coded,q.Coded
    ma1039Mode.Store(0)
    var raw bytes.Buffer
    want,e:=dwDcoreWEncode(&raw,br,int64(len(b)),ar,int64(len(a)),x,q);if e!=nil{t.Fatal(e)}
    for _,mode:=range []int64{1,2,4,7} {
     ma1039Mode.Store(mode)
     var out bytes.Buffer
     st,e:=dwDcoreWEncode(&out,br,int64(len(b)),ar,int64(len(a)),x,q);if e!=nil{t.Fatal(e)}
     if st!=want||!bytes.Equal(raw.Bytes(),out.Bytes()){t.Fatalf("exact %s win=%d c=%d mode=%d size=%d/%d",kind,win,c,mode,raw.Len(),out.Len())}
    }
    t.Logf("MA1039 exact %s win=%d c=%d bytes=%d stats=%+v",kind,win,c,raw.Len(),want)
   }
  }
 }
}

func BenchmarkMA1039(b *testing.B) {
 for _,f:=range []string{"git.tar.gz","libarchive.tar.gz","unrelated"} {
  a,t:=ma1039Input(b,f); ar,br:=bytes.NewReader(a),bytes.NewReader(t);h:=sha256.Sum256(a)
  q:=dwDcoreDefaultWParams();q.Window=192<<10;q.Workers=1;q.Anchor.MaxAnchors=1<<17
  x,e:=dwDcoreBuildWIndex(ar,int64(len(a)),q.Anchor,1,&h);if e!=nil{b.Fatal(e)}
  for _,code:=range []int{1,3} {
   q.Segment=0;q.Coded=false;if code==3{q.Segment=16<<10;q.Coded=true;q.Resid=true;q.Demote=true}
   for j,m:=range []int64{0,1,2,4,7,0} {
    b.Run(fmt.Sprintf("%s/c%d/%d-m%d",f,code,j,m),func(b *testing.B){
     ma1039Mode.Store(m);b.ReportAllocs();b.SetBytes(int64(len(t)))
     for b.Loop(){_,e:=dwDcoreWEncode(io.Discard,br,int64(len(t)),ar,int64(len(a)),x,q);if e!=nil{b.Fatal(e)}}
    })
   }
  }
 }
}
