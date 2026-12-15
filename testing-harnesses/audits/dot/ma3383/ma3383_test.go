package main

import (
 "bytes"
 "fmt"
 "io"
 "os"
 "testing"
)

type ma3383Counter struct{r io.ReaderAt; reads,bytes int64}
func(c *ma3383Counter) ReadAt(p []byte,off int64)(int,error){c.reads++;c.bytes+=int64(len(p));return c.r.ReadAt(p,off)}
func TestMA3383CoverageWindows(t *testing.T){
 for _,n:=range []int{1,16,256}{
  for _,gap:=range []int64{0,32768,262144}{
    f,e:=os.CreateTemp(t.TempDir(),"prefix");mustOK(t,e);defer f.Close()
    size:=int64(3<<20)+int64(n)*gap
    mustOK(t,f.Truncate(size))
    units:=make([]txnUnit,n)
    var off int64
    for i:=range units{
       frames:=bytes.Repeat([]byte(fmt.Sprintf("%05d",i)),32+i%4)
       units[i]=txnUnit{off:off,frames:frames}
       _,e=f.WriteAt(frames,off);mustOK(t,e)
       off+=int64(len(frames))+gap
    }
    for damaged:=0;damaged<2;damaged++{
       if damaged==1{_,e=f.WriteAt([]byte{255},units[n/2].off+1);mustOK(t,e)}
       var stockReads,stockBytes int64
       for mode:=int32(0);mode<=2;mode++{
          c:=&ma3383Counter{r:f}
          var w ma3383Coverage
          for i:=range units{
             ok,e:=w.covered(c,units,i,size,mode);mustOK(t,e)
             if ok!=(damaged==0||i!=n/2){t.Fatalf("wrong proof n=%d mode=%d i=%d",n,mode,i)}
          }
          if mode==0{stockReads,stockBytes=c.reads,c.bytes}
          if mode==1&&(c.reads!=stockReads||c.bytes>stockBytes){t.Fatalf("trim read cost %d/%d vs %d/%d",c.reads,c.bytes,stockReads,stockBytes)}
          if damaged==0{t.Logf("MA3383 case n=%d gap=%d mode=%d reads=%d bytes=%d scratchcap=%d",n,gap,mode,c.reads,c.bytes,cap(w.win))}
       }
    }
  }
 }
 t.Log("MA3383 exact: covered bytes and mismatch attribution across 54 read-window shapes")
}
func TestMA3383NativeShared(t *testing.T){
 for m:=int32(0);m<=2;m++ {
   t.Run(fmt.Sprintf("mode%d",m),func(t *testing.T){
      ma3383CoverageMode.Store(m);defer ma3383CoverageMode.Store(0)
      TestDF104SharedUnits(t)
   })
 }
 t.Log("MA3383 exact: all arms retain real segment/shared-journal proof and contradiction behavior")
}
