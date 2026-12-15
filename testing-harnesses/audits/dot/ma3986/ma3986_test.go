package main

import (
 "bytes"
 "crypto/sha256"
 "encoding/binary"
 "fmt"
 "io"
 "os"
 "runtime"
 "slices"
 "testing"
 "time"
)

var ma3986Mode int

func TestMA3986SpoolCapacity(t *testing.T){
 old:=repIXspoolMem;defer func(){repIXspoolMem=old;ma3986Mode=0}()
 for id,conf:= range []struct{rows, width, cap int}{{96,512,1<<20},{28,120<<10,2<<20},{50000,6,1<<20},{5000,900,2<<20}}{
  t.Run(fmt.Sprint(id),func(t *testing.T){
   repIXspoolMem=conf.cap
   type row struct{pos, off int64; stream, cls byte; data []byte}
   xs:=make([]row,conf.rows)
   for i:=range xs{
     b:=bytes.Repeat([]byte{byte(i),byte(i>>8),byte(i>>16)},(conf.width+2)/3)[:conf.width]
     xs[i]=row{int64((i*997)%31),int64(i%13),byte(i%7),byte(i%3),b}
   }
   sorted:=slices.Clone(xs)
   slices.SortStableFunc(sorted,func(a,b row)int{if a.pos<b.pos{return -1};if a.pos>b.pos{return 1};if a.off<b.off{return -1};if a.off>b.off{return 1};return 0})
   expected:=sha256.New()
   add:=func(w io.Writer,pos int64,stream,cls byte,b []byte){
      var h [14]byte;binary.LittleEndian.PutUint64(h[:8],uint64(pos));h[8],h[9]=stream,cls;binary.LittleEndian.PutUint32(h[10:],uint32(len(b)))
      w.Write(h[:]);w.Write(b)
   }
   for _,x:=range sorted{add(expected,x.pos,x.stream,x.cls,x.data)}
   n:=5;if testRace{n=1}
   for round:=range n{
    for arm:=range 4{
     m:=(round+arm)%4;ma3986Mode=m
     dir:=t.TempDir()
     sp,e:=repIXNewSortedRefSpool(dir,len(xs),int64(conf.rows)*int64(conf.width+16));mustOK(t,e)
     dst,e:=repIXNewRefSpool(dir,int64(conf.rows)*int64(conf.width+40));mustOK(t,e)
     var a,b runtime.MemStats
     runtime.ReadMemStats(&a);start:=time.Now()
     peak,post,spillAt:=0,0,-1
     for i,x:=range xs{
       mustOK(t,sp.Append(x.pos,x.off,x.stream,x.cls,x.data))
       if sp.f==nil {
         capBytes:=cap(sp.mem)+48*cap(sp.index);peak=max(peak,capBytes)
         if m&1!=0&&capBytes>conf.cap{t.Fatal("bounded capacity exceeded in memory")}
       }else{
         if spillAt<0{spillAt=i}
         post=max(post,cap(sp.index)*48)
       }
     }
     mustOK(t,sp.CopySorted(dst))
     elapsed:=time.Since(start).Nanoseconds();runtime.ReadMemStats(&b)
     var disk int64
     if sp.f!=nil{
       fi,e:=sp.f.Stat();mustOK(t,e);disk+=fi.Size()
       for _,p:=range sp.runs{f,e:=os.Stat(p);mustOK(t,e);disk+=f.Size()}
     }
     mustOK(t,dst.Rewind());got:=sha256.New()
     for range sorted{
       r,e:=dst.Next();mustOK(t,e);add(got,r.Pos,r.Stream,r.Class,r.Bytes)
     }
     if !bytes.Equal(expected.Sum(nil),got.Sum(nil)){t.Fatal("record stream bytes or ordering changed")}
     if _,e:=dst.Next();e!=io.EOF{t.Fatalf("trailing: %v",e)}
     mustOK(t,sp.Close());mustOK(t,dst.Close())
     t.Logf("MA3986 price shape=%d rows=%d arm=%d round=%d prepeak=%d postindex=%d spillAt=%d staged=%d ns=%d alloc=%d",id,len(xs),m,round,peak,post,spillAt,disk,elapsed,b.TotalAlloc-a.TotalAlloc)
    }
   }
   t.Logf("MA3986 exact: %d stable sorted records matched",len(xs))
  })
 }
}
