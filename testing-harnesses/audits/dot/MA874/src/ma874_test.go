package main

import (
 "bytes"
 "crypto/sha256"
 "io"
 "os"
 "runtime"
 "syscall"
 "testing"
 "time"
)
func ma874CPU() int64 {
 var u syscall.Rusage
 if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&u);e!=nil{panic(e)}
 return (u.Utime.Sec+u.Stime.Sec)*1000000+u.Utime.Usec+u.Stime.Usec
}
func TestMA874NativeWholeAndRangePlainBorrow(t *testing.T) {
 for _,name:=range []string{"wide_plain","wide_snappy","rocksdb_lz4hc_small"} {
  t.Run(name,func(t *testing.T){
    b,e:=os.ReadFile("../data/"+name+".sst");mustOK(t,e)
    l:=newAuthLab(t);l.s.rep.hardCodecs.Store(true)
    l.put("source.sst",b)
    root,_,e:=l.s.repConstructAt(l.man("source.sst"),nil,nil,0,true);mustOK(t,e)
    src:=l.s.newRepSource(root.Descs,nil)
    call,e:=(&repEnv{Src:src,Limits:repProdLimits}).open(root.Rep);mustOK(t,e)
    if call.Rep.Kind!=repKindSST{t.Fatal("not native SST")}
    _,p,e:=repSCparseSSTRecipe(call);mustOK(t,e)
    src.close()
    d:=sha256.Sum256(b)
    mustOK(t,l.s.authPublish(&authRecord{SHA:d,Size:int64(len(b)),Gen:1,Form:authFormRep,Root:root,Sketch:make([]uint64,16)}))
    man:=l.man("source.sst")
    for _,lane:=range []string{"range","whole"} {
     for round:=range 9{for j:=range 2 {
       arm:=(round+j)%2
       ma874Mode.Store(arm==1)
       runtime.GC()
       var a,z runtime.MemStats;runtime.ReadMemStats(&a)
       n0,w0,f0,p0:=l.s.rep.rangeReads.Load(),l.s.rep.reads.Load(),ma874Fast.Load(),ma874Plain.Load()
       start,cpu:=time.Now(),ma874CPU()
       if lane=="range" {
        for i:=range 32{
         off:=i*(len(b)-4096)/31
         got:=repReadAll(t,l.s,man,byteRange{int64(off),int64(off+4095)})
         if !bytes.Equal(got,b[off:off+4096]){t.Fatal("range differs")}
        }
       }else{
        rd:=l.s.openObjectReader(man,byteRange{0,int64(len(b))-1})
        h:=sha256.New();sz:=0
        for{chunk,e:=rd.next();if e==io.EOF{break};mustOK(t,e);sz+=len(chunk);_,_=h.Write(chunk)}
        rd.close()
        if sz!=len(b)||!bytes.Equal(h.Sum(nil),d[:]){t.Fatal("whole differed")}
       }
       dur,used:=time.Since(start).Microseconds(),ma874CPU()-cpu
       runtime.ReadMemStats(&z)
       n,w,fast,plain:=l.s.rep.rangeReads.Load()-n0,l.s.rep.reads.Load()-w0,ma874Fast.Load()-f0,ma874Plain.Load()-p0
       if (lane=="range" && (n!=32||w!=0)) || (lane=="whole" && (w!=1||n!=0)) || (arm==0 && fast!=0) || (arm==1 && fast!=plain){t.Fatal("unexpected native or ownership route")}
       if name=="wide_plain" && p.Form!=repSSFormBlocks && plain==0{t.Fatal("uncompressed route not tested")}
       t.Logf("MA874 name=%s lane=%s r=%d arm=%d form=%d blocks=%d plain=%d fast=%d n=%d w=%d cpu=%d wall=%d B=%d N=%d",name,lane,round,arm,p.Form,len(p.Blocks),plain,fast,n,w,used,dur,z.TotalAlloc-a.TotalAlloc,z.Mallocs-a.Mallocs)
     }}
    }
  })
 }
 ma874Mode.Store(false)
}
