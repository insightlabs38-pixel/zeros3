package main
import ("testing";"crypto/sha256";"io";"os";"bytes";"compress/gzip";"fmt";"math/rand";"slices")

func ma1041Data(t testing.TB, kind string) []byte {
 t.Helper()
 if kind=="random" {
  q:=make([]byte,64<<20);r:=rand.New(rand.NewSource(97024));r.Read(q);return q
 }
 f,e:=os.Open("../../ma808/inputs/"+kind+".tar.gz");if e!=nil{t.Fatal(e)}
 g,e:=gzip.NewReader(f);if e!=nil{t.Fatal(e)}
 raw,e:=io.ReadAll(io.LimitReader(g,52<<20));g.Close();f.Close();if e!=nil{t.Fatal(e)}
 return raw
}
func ma1041Reads(size,ch int64,w int) int64{
 var n int64
 for i:=int64(0);i<size;i+=ch{n+=min(size-i,ch+int64(w)-1)}
 return n
}

func TestMA1041Exact(t *testing.T) {
 for _,f:=range []string{"git","libarchive","random"} {
  all:=ma1041Data(t,f);data:=all[:min(len(all),8<<20+17)]
  r:=bytes.NewReader(data);h:=sha256.Sum256(data)
  p:=dwDcoreDefaultParams();p.MaxAnchors=1<<17
  for _,w:=range []int{16,33} {
   p.Window=w
   x,e:=dwDcoreBuildWIndex(r,int64(len(data)),p,3,&h);if e!=nil{t.Fatal(e)}
   for _,q:=range [][2]int64{{64<<10,0},{256<<10,32},{1<<20,0},{1<<20,16},{1<<20,64},{2<<20,64}} {
    y,e:=ma1041Build(r,int64(len(data)),p,3,&h,q[0],int(q[1]))
    if e!=nil||y.SHA!=x.SHA||!slices.Equal(x.table,y.table)||x.Anchors!=y.Anchors||y.BuildReads!=ma1041Reads(int64(len(data)),q[0],w) {t.Fatalf("shape=%s w=%d q=%v incorrect or %v",f,w,q,e)}
   }
  }
 }
}

var ma1041X *dwDcoreWIndex
func BenchmarkMA1041(b *testing.B) {
 for _,f:=range []string{"git","libarchive","random"}{
  raw:=ma1041Data(b,f)
  src,e:=os.CreateTemp(b.TempDir(),"base");if e!=nil{b.Fatal(e)}
  if _,e=src.Write(raw);e!=nil{b.Fatal(e)}
  h:=sha256.Sum256(raw);p:=dwDcoreDefaultParams();p.MaxAnchors=1<<20
  for j,q:=range [][2]int64{{0,0},{256<<10,0},{1<<20,16},{1<<20,64},{256<<10,64},{2<<20,64},{0,0}}{
   b.Run(fmt.Sprintf("%s/%d-c%d-p%d",f,j,q[0],q[1]),func(b *testing.B){
    b.ReportAllocs();b.SetBytes(int64(len(raw)))
    for b.Loop() {
     if q[0]==0 {ma1041X,e=dwDcoreBuildWIndex(src,int64(len(raw)),p,4,&h)} else {ma1041X,e=ma1041Build(src,int64(len(raw)),p,4,&h,q[0],int(q[1]))}
     if e!=nil{b.Fatal(e)}
    }
    b.ReportMetric(float64(ma1041X.BuildReads),"read_bytes")
   })
  }
  src.Close()
 }
}
