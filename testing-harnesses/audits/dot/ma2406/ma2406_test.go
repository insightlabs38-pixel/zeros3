package main

import (
 "archive/tar"
 "bytes"
 "compress/gzip"
 "crypto/sha256"
 "encoding/binary"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "runtime"
 "slices"
 "testing"
 "time"
)

func TestMA2406VictimGuard(t *testing.T) {
 ma2402Mode=4
 defer func(){ma2402Mode=0}()
 ready:=make(chan struct{});close(ready)
 // Already under pressure. Compact and stock both evict the oldest
 // anchor, but only stock would remove the next (distinct) anchor.
 x:=&rgWinEnt{k:rgWinKey{kind:'x'},ready:ready,cost:15,tick:1}
 y:=&rgWinEnt{k:rgWinKey{kind:'x'},ready:ready,cost:25,tick:2}
 p:=&rgWinPool{used:95,budget:100,m:map[rgWinKey]*rgWinEnt{
    {kind:'x',size:1}:x,{kind:'x',size:2}:y,
 }}
 if !p.ma2402UsePacked(24,20)||p.ma2402UsePacked(24,21){t.Fatal("second-victim boundary")}
 y.refs=1
 if p.ma2402UsePacked(24,20){t.Fatal("borrowed entry counted as victim")}
 if !p.ma2402UsePacked(8,5){t.Fatal("direct first-victim boundary")}
 x.refs=1
 if p.ma2402UsePacked(8,5){t.Fatal("packing selected without an anchor victim")}
}

func ma2406TAR(t *testing.T)([]byte,[]int){
 t.Helper()
 f,e:=os.Open(filepath.Join(os.Getenv("LR631_CORPUS"),"curl-8.24.0.tar.gz"));mustOK(t,e)
 defer f.Close()
 gz,e:=gzip.NewReader(f);mustOK(t,e)
 b,e:=io.ReadAll(gz);mustOK(t,e);mustOK(t,gz.Close())
 if len(b)!=26204160{t.Fatal("unexpected authentic release tar size",len(b))}
 rr:=bytes.NewReader(b)
 tr:=tar.NewReader(rr)
 var edits []int
 for {
    h,e:=tr.Next();if e==io.EOF{break};mustOK(t,e)
    if (h.Typeflag==tar.TypeReg||h.Typeflag==tar.TypeRegA) && h.Size>=8192 {
       start:=len(b)-rr.Len()
       // Touch only material read from this regular file's body, never a
       // header or a record checksum. Test children reparse the edited TAR.
       edits=append(edits,start+int(h.Size)/2)
    }
    _,e=io.Copy(io.Discard,tr);mustOK(t,e)
 }
 if len(edits)<32{t.Fatal("too few eligible files")}
 return b,edits
}

func ma2406TARValid(t *testing.T,b []byte){
 t.Helper();tr:=tar.NewReader(bytes.NewReader(b));n:=0
 for {
   _,e:=tr.Next();if e==io.EOF {break};mustOK(t,e);n++
   _,e=io.Copy(io.Discard,tr);mustOK(t,e)
 }
 if n<1000 {t.Fatal("fixture no longer contains release records",n)}
}

func TestMA2406CurlWideHoldout(t *testing.T){
 parentBudget,parentCutoff:=rgWinBudget,authWindowMin
 defer func(){rgWinBudget=parentBudget;authWindowMin=parentCutoff;ma2402Mode=0}()
 // The earlier pass followed stock selection into the small-object
 // encoder. Lower only the test cutoff to exercise actual wide slots.
 authWindowMin=20<<20
 orig,edits:=ma2406TAR(t)
 var reference [][]byte
 for _,budget:=range []int64{72,96,144}{
   modes:=[]int{0,2,4}
   if budget<144{modes=[]int{0,1,2,4}}
   for _,mode:=range modes{t.Run(fmt.Sprintf("%d/%d",budget,mode),func(t *testing.T){
      ma2402Mode=mode;rgWinBudget=budget<<20
      l:=newAuthLab(t)
      b:=slices.Clone(orig)
      for v:=range 4{
         if v>0{for j:=range 12{i:=edits[(47*v+13*j)%len(edits)];b[i]^=byte(v+67);b[i+1]^=37}}
         ma2406TARValid(t,b)
         l.put("curl/history.tar",slices.Clone(b))
      }
      pol:=defaultServeOptimizePolicy()
      pol.Workers=2
      pol.AnchorBytes=64
      pol.AllowRep=false
      if dwDcoreWSlotBytes(int64(len(b)),true)!=7{t.Fatal("holdout misses seven-byte path")}
      ma2402PackedBuilds.Store(0);ma2402PlainBuilds.Store(0)
      runtime.GC()
      var a,z runtime.MemStats
      runtime.ReadMemStats(&a)
      start:=time.Now()
      rep:=l.optimize(pol);spent:=time.Since(start)
      runtime.ReadMemStats(&z)
      w:=rep.Windowed
      if rep.Failed!=0||rep.Applied==0||w==nil||w.IndexBuilds==0{t.Fatalf("wide probe not exercised: %+v",rep)}
      if uint64(w.IndexBuilds)!=ma2402PackedBuilds.Load()+ma2402PlainBuilds.Load(){t.Fatal("unattributed fresh index builds")}
      l.exact("curl wide index holdout");l.verifyOK("curl wide index holdout")
      recs:=df84Records(t,l.s)
      if reference==nil {reference=recs} else if !slices.EqualFunc(reference,recs,bytes.Equal){t.Fatal("wide holdout authority differed")}
      h:=sha256.New()
      for _,r:=range recs{h.Write(binary.AppendUvarint(nil,uint64(len(r))));h.Write(r)}
      t.Logf("MA2406 row budget=%d mode=%d sha=%x builds=%d hits=%d compact=%d wide=%d pooled=%d alloc=%d wall_ns=%d",budget,mode,h.Sum(nil),w.IndexBuilds,w.IndexHits,ma2402PackedBuilds.Load(),ma2402PlainBuilds.Load(),w.PeakBytes,z.TotalAlloc-a.TotalAlloc,spent.Nanoseconds())
   })}
 }
}
