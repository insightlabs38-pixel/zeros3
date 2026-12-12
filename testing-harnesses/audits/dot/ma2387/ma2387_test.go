//go:build linux

package main

import (
 "bytes"
 "compress/gzip"
 "crypto/sha256"
 "encoding/binary"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "testing"
)

func ma2387Authentic(t *testing.T)*authLab{
 t.Helper()
 old:=[3]int64{authWindowMin,authWindowSize,authSegmentSize}
 t.Cleanup(func(){authWindowMin,authWindowSize,authSegmentSize=old[0],old[1],old[2]})
 authWindowMin,authWindowSize,authSegmentSize=1<<20,256<<10,32<<10
 f,e:=os.Open(filepath.Join(os.Getenv("LR631_CORPUS"),"zstd-1.5.7.tar.gz"));mustOK(t,e)
 z,e:=gzip.NewReader(f);mustOK(t,e)
 raw,e:=io.ReadAll(io.LimitReader(z,12<<20));mustOK(t,e);mustOK(t,z.Close());mustOK(t,f.Close())
 const width=(2<<20)+4099
 l:=newAuthLab(t)
 for family:=range 4{
  off:=family*width
  if off+width>len(raw){t.Fatal("insufficient corpus")}
  base:=raw[off:off+width]
  follow:=bytes.Clone(base)
  for i:=4003;i<len(follow);i+=79031{follow[i]^=13}
  tail:=append(bytes.Clone(follow[:width/3]),genRandomBytes(int64(2387+family),8193)...)
  tail=append(tail,follow[width/3:]...)
  for i,v:=range [][]byte{base,follow,tail}{l.put(fmt.Sprintf("family%d/v%d",family,i),v)}
 }
 return l
}

func TestMA2387WindowedRetentionCensus(t *testing.T){
 initial:=rgWinBudget
 defer func(){rgWinBudget=initial}()
 for _,family:=range []string{"generated","diverse-zstd-source"}{
  var proof [32]byte
  for _,budget:=range []int64{24<<20,96<<20}{
   t.Run(fmt.Sprintf("%s/%d",family,budget),func(t *testing.T){
    ma2387Trace.Lock();ma2387Trace.count=[3]ma2387Count{};ma2387Trace.Unlock()
    rgWinBudget=budget
    var l *authLab
    if family=="generated"{l,_=df84History(t)}else{l=ma2387Authentic(t)}
    p:=defaultServeOptimizePolicy();p.Workers=2
    rep:=l.optimize(p)
    if rep.Failed!=0||rep.Windowed==nil||rep.Applied==0{t.Fatalf("no actual fresh optimization: %+v",rep)}
    l.exact(family);l.verifyOK(family)
    h:=sha256.New()
    for _,b:=range df84Records(t,l.s){h.Write(binary.AppendUvarint(nil,uint64(len(b))));h.Write(b)}
    sum:=sha256.Sum256(h.Sum(nil))
    if proof==([32]byte{}){proof=sum}else if proof!=sum{t.Fatal("budget control changed the authority bytes")}
    ma2387Trace.Lock();vals:=ma2387Trace.count;ma2387Trace.Unlock()
    for i,v:=range vals{
     if i<2&&v.noReuse+v.reuse==0{t.Fatalf("no observed windowed entries in class %d",i)}
     t.Logf("MA2387 row family=%s budget=%d kind=%s one_use=%d reused=%d one_bytes=%d reused_bytes=%d pooled_peak=%d plans_kept=%d plan_hits=%d digest=%x",family,budget,[]string{"index","source","envelope"}[i],v.noReuse,v.reuse,v.noReuseBytes,v.reuseBytes,rep.Windowed.PeakBytes,rep.Windowed.PlansKept,rep.Windowed.PlanHits,sum)
    }
   })
  }
 }
}
