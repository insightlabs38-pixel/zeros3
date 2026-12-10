package main
import ("testing";"bytes";"io";"os";"compress/gzip";"sync/atomic";"crypto/sha256";"math/rand";"slices";"fmt")
var ma1048Mode atomic.Int64
func ma1048Input(t testing.TB,k string)([]byte,[]byte) {
 t.Helper()
 z:=rand.New(rand.NewSource(61021))
 var a,b []byte
 if k=="random" {
  a,b=make([]byte,12<<20),make([]byte,12<<20);z.Read(a);z.Read(b);return a,b
 }
 f,e:=os.Open("../../ma808/inputs/"+k);if e!=nil{t.Fatal(e)}
 g,e:=gzip.NewReader(f);if e!=nil{t.Fatal(e)}
 a,e=io.ReadAll(io.LimitReader(g,12<<20));g.Close();f.Close();if e!=nil{t.Fatal(e)}
 b=slices.Clone(a)
 for i:=31819;i<len(b);i+=56730 {n:=min(len(b)-i,1802);for j:=0;j<n;j+=7 {b[i+j]^=byte(i+j)}}
 return a,b
}
func ma1048Record(t testing.TB,k string)(*dwDcoreWRecord,*bytes.Reader,[]byte,dwDcoreWParams) {
 t.Helper()
 a,x:=ma1048Input(t,k);r,q:=bytes.NewReader(a),bytes.NewReader(x);h:=sha256.Sum256(a)
 p:=dwDcoreDefaultWParams();p.Window=896<<10;p.Segment=32<<10;p.Workers=2;p.Coded=true;p.Resid=true;p.Demote=true;p.Anchor.MaxAnchors=1<<18
 idx,e:=dwDcoreBuildWIndex(r,int64(len(a)),p.Anchor,2,&h);if e!=nil{t.Fatal(e)}
 var z bytes.Buffer
 _,e=dwDcoreWEncode(&z,q,int64(len(x)),r,int64(len(a)),idx,p);if e!=nil{t.Fatal(e)}
 w,e:=dwDcoreOpenWRecord(bytes.NewReader(z.Bytes()),int64(z.Len()));if e!=nil{t.Fatal(e)}
 return w,r,x,p
}
func TestMA1048Exact(t *testing.T) {
 for _,k:=range []string{"git.tar.gz","libarchive.tar.gz","random"} {
  w,r,target,p:=ma1048Record(t,k)
  var old dwDcoreWDecodeStats
  for _,mode:=range []int64{0,1,2,3,0} {
   ma1048Mode.Store(mode)
   var got bytes.Buffer
   st,e:=w.Decode(&got,r,p);if e!=nil||!bytes.Equal(got.Bytes(),target){t.Fatalf("%s m=%d whole %v",k,mode,e)}
   if mode==0{old=st}else if st!=old{t.Fatalf("physical read proof %s %v/%v",k,st,old)}
   rng:=rand.New(rand.NewSource(7233))
   for i:=range 14 {
    n:=[]int{4096,99,65536}[i%3];at:=rng.Intn(len(target)-n)
    b,_,e:=w.DecodeRange(r,p,int64(at),int64(n));if e!=nil||!bytes.Equal(b,target[at:at+n]){t.Fatalf("%s m=%d range %v",k,mode,e)}
   }
  }
 }
}
func BenchmarkMA1048(b *testing.B) {
 for _,k:=range []string{"git.tar.gz","libarchive.tar.gz","random"} {
  w,r,x,p:=ma1048Record(b,k)
  for j,m:=range []int64{0,1,2,3,0} {
   b.Run(fmt.Sprintf("%s/full/%d-mode%d",k,j,m),func(b *testing.B){ma1048Mode.Store(m);b.ReportAllocs();b.SetBytes(int64(len(x)));for b.Loop(){if _,e:=w.Decode(io.Discard,r,p);e!=nil{b.Fatal(e)}}})
   b.Run(fmt.Sprintf("%s/narrow/%d-mode%d",k,j,m),func(b *testing.B){ma1048Mode.Store(m);b.ReportAllocs();b.SetBytes(4096);for b.Loop(){if _,_,e:=w.DecodeRange(r,p,2171800,4096);e!=nil{b.Fatal(e)}}})
  }
 }
}
