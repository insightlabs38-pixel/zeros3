package main

import ("testing";"bytes";"io";"errors";"os";"time";"crypto/sha256";"sync/atomic";"runtime";"math/rand";"fmt";"slices";"compress/gzip")

var ma1040Mode,ma1040NewBuffers,ma1040Live,ma1040Peak atomic.Int64

type ma1040Writer struct {dst io.Writer;n int;slow bool}
func (w *ma1040Writer) Write(p []byte)(int,error) {
 w.n++
 if w.slow&&w.n%5==1{time.Sleep(250*time.Microsecond)}
 return w.dst.Write(p)
}
type ma1040ShortWrite struct { call int }
func (w *ma1040ShortWrite) Write(p []byte)(int,error) {
 w.call++;if w.call>3{return 0,io.ErrShortWrite};return len(p),nil
}
func ma1040Archive(t testing.TB, file string, n int)[]byte {
 t.Helper()
 f,e:=os.Open("../../ma808/inputs/"+file);if e!=nil{t.Fatal(e)}
 g,e:=gzip.NewReader(f);if e!=nil{t.Fatal(e)}
 a,e:=io.ReadAll(io.LimitReader(g,int64(n)));g.Close();f.Close();if e!=nil{t.Fatal(e)}
 return a
}
func ma1040Fixtures(t testing.TB, kind string)([]byte,[]byte) {
 t.Helper()
 if kind=="unrelated" {
  a,b:=make([]byte,20<<20),make([]byte,20<<20)
  rng:=rand.New(rand.NewSource(124001));rng.Read(a);rng.Read(b)
  return a,b
 }
 f:="git.tar.gz";if kind=="hot-copies"{f="libarchive.tar.gz"}
 a:=ma1040Archive(t,f,26<<20)
 b:=slices.Clone(a)
 for i:=835;i<len(b);i+=66035 {b[i]^=29;if kind!="hot-copies"{for j:=i;j<min(i+640,len(b));j+=9{b[j]^=23}}}
 return a,b
}
func ma1040Reset(m int64) {
 ma1040Mode.Store(m);ma1040NewBuffers.Store(0);ma1040Live.Store(0);ma1040Peak.Store(0)
}
func TestMA1040WorkerOwnership(t *testing.T) {
 for _,kind:=range []string{"hot-copies","mixed","unrelated"} {
  a,b:=ma1040Fixtures(t,kind);a,b=a[:min(len(a),5<<20)],b[:min(len(b),5<<20)]
  r,y:=bytes.NewReader(a),bytes.NewReader(b);s:=sha256.Sum256(a)
  p:=dwDcoreDefaultWParams();p.Window=256<<10;p.Anchor.MaxAnchors=1<<17;p.Workers=3
  x,e:=dwDcoreBuildWIndex(r,int64(len(a)),p.Anchor,p.Workers,&s);if e!=nil{t.Fatal(e)}
  for _,fmtv:=range []int{1,2,3} {
   p.Segment=0;p.Coded=false;if fmtv>1{p.Segment=32<<10;p.Coded=fmtv==3}
   p.Resid,p.Demote=p.Coded,p.Coded
   var want []byte
   for _,mode:=range []int64{0,1,2,3} {
    ma1040Reset(mode);var out bytes.Buffer
    _,e:=dwDcoreWEncode(&out,y,int64(len(b)),r,int64(len(a)),x,p);if e!=nil||ma1040Live.Load()!=0{t.Fatalf("encode leaked input mode=%d %v",mode,e)}
    if mode==0 {want=out.Bytes()} else if !bytes.Equal(out.Bytes(),want){t.Fatalf("changed output %s/%d/%d",kind,fmtv,mode)}
    if _,e=dwDcoreOpenWRecord(bytes.NewReader(out.Bytes()),int64(out.Len()));e!=nil{t.Fatal(e)}
   }
  }
  for _,mode:=range []int64{0,1,3} {
   ma1040Reset(mode)
   _,e:=dwDcoreWEncode(&ma1040ShortWrite{},y,int64(len(b)),r,int64(len(a)),x,p)
   if !errors.Is(e,io.ErrShortWrite)||ma1040Live.Load()!=0{t.Fatalf("write error or buffer ownership: %v",e)}
  }
 }
}
func TestMA1040StagePressure(t *testing.T) {
 for _,kind:=range []string{"hot-copies","mixed","unrelated"} {
  a,b:=ma1040Fixtures(t,kind);r,y:=bytes.NewReader(a),bytes.NewReader(b);s:=sha256.Sum256(a)
  p:=dwDcoreDefaultWParams();p.Window=1<<20;p.Segment=64<<10;p.Workers=4;p.Coded=true;p.Resid=true;p.Demote=true;p.Anchor.MaxAnchors=1<<18
  x,e:=dwDcoreBuildWIndex(r,int64(len(a)),p.Anchor,p.Workers,&s);if e!=nil{t.Fatal(e)}
  for _,slow:=range []bool{false,true} {
   for round:=range 3 {
    var want [32]byte
    for _,m:=range [][]int64{{0,1,2,3,0},{0,3,2,1,0},{0,2,1,3,0}}[round] {
     ma1040Reset(m); runtime.GC()
     var a0,a1 runtime.MemStats;runtime.ReadMemStats(&a0); at:=time.Now();h:=sha256.New();w:=&ma1040Writer{dst:h,slow:slow}
     st,e:=dwDcoreWEncode(w,y,int64(len(b)),r,int64(len(a)),x,p)
     elapsed:=time.Since(at).Nanoseconds();runtime.ReadMemStats(&a1)
     if e!=nil||ma1040Live.Load()!=0{t.Fatalf("stage %v",e)}
     var got [32]byte;h.Sum(got[:0]);if want==([32]byte{}){want=got};if got!=want{t.Fatal("slow writer changed exact record")}
     t.Logf("MA1040 shape=%s delay=%v round=%d arm=%d ns=%d bytes=%d inputs=%d peak_inputs=%d base_reads=%d record=%d sha=%x",kind,slow,round,m,elapsed,a1.TotalAlloc-a0.TotalAlloc,ma1040NewBuffers.Load(),ma1040Peak.Load(),st.BaseReadBytes,st.RecordBytes,got)
    }
   }
  }
 }
}
var _=fmt.Sprintf
