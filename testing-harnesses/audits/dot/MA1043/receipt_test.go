package main

import ("testing";"bytes";"io";"slices";"sync/atomic";"crypto/sha256";"fmt";"encoding/binary";"math/rand";"runtime";"time";"context";"os")
var ma1043Mode atomic.Int64

// Build valid tables whose frame tuples describe normal literal tree output.
// Pure table fixture doesn't touch payload or prove frame integrity by itself.
func ma1043Table(t testing.TB,n int,irregular bool)([]byte,[]dwDcore_frameRec) {
 t.Helper()
 var out bytes.Buffer
 out.WriteString(dwDcore_wMagic)
 recs:=make([]dwDcore_frameRec,n)
 d:=sha256.Sum256([]byte{7})
 var total int64
 for i:=range recs {
  z:=int64(4<<20)
  if i==n-1 {z=70<<10} else if irregular&&i%13==11 {z/=2}
  recs[i]=dwDcore_frameRec{tlen:z,plen:4,mode:1,sum:d}
  // Table opening uses metadata; native checks below cover real blobs.
  out.Write([]byte{3,0,0,0});total+=z
 }
 _,e:=dwDcore_writeTable(&out,nil,dwDcore_wTrailerMagic,d,17,total,d,recs,int64(out.Len()));if e!=nil{t.Fatal(e)}
 return out.Bytes(),recs
}
func TestMA1043Table(t *testing.T) {
 for _,n:=range []int{0,1,2,8,127,128,129,4096,32768} {
  for _,ir:=range []bool{false,true} {
   ma1043Mode.Store(0)
   b,_:=ma1043Table(t,n,ir)
   old,e:=dwDcoreOpenWRecord(bytes.NewReader(b),int64(len(b)));if e!=nil{t.Fatal(e)}
   for _,m:=range []int64{1,2,4,7} {
    ma1043Mode.Store(m)
    q,_:=ma1043Table(t,n,ir)
    if !bytes.Equal(q,b){t.Fatal("table writer changed bytes")}
    now,e:=dwDcoreOpenWRecord(bytes.NewReader(q),int64(len(q)));if e!=nil{t.Fatal(e)}
    if !slices.Equal(old.frames,now.frames)||!slices.Equal(old.tstart,now.tstart)||!slices.Equal(old.pstart,now.pstart)||old.maxWindow!=now.maxWindow{t.Fatal("validated table fields changed")}
    r:=rand.New(rand.NewSource(142))
    for j,z:=range now.frames {
     for _,off:=range []int64{now.tstart[j],now.tstart[j]+z.tlen-1,now.tstart[j]+r.Int63n(z.tlen)} {
      if now.frameAt(off)!=old.frameAt(off)||now.frameAt(off)!=j{t.Fatal("frame query mismatch")}
     }
    }
   }
  }
 }
}
func TestMA1043Native(t *testing.T) {
 oldA,oldB:=authWindowMin,authWindowSize
 defer func(){authWindowMin,authWindowSize=oldA,oldB}()
 authWindowMin,authWindowSize=1<<20,64<<10
 for _,f:=range []int{43,87} {
  for _,m:=range []int64{0,1,2,4,7,0} {
   ma1043Mode.Store(m)
   l:=authHistoryLab(t,uint64(f),4,4_000_000)
   pol:=AuthPolicy{MinSaving:.05, MaxDepth:2, MaxReadAmp:-1, WindowKiB:128}
   rep:=l.migrate(pol)
   native:=0
   for _,p:=range rep.Plans {if p.Form=="delta"&&p.Size>authWindowMin{native++}}
   if native==0 {t.Fatal("windowed graph not exercised")}
   l.reclaim();l.close();l.open()
   var a,b runtime.MemStats;runtime.ReadMemStats(&a);at:=time.Now()
   read:=gf2SignedReader(t,l)
   var hits int
   for key,want:=range l.want {
    for _,p:=range [][2]int{{7,4096},{(128<<10)-1021,4096},{len(want)-5092,4096}} {
     got:=read(key,p[0],p[1]);if !bytes.Equal(got,want[p[0]:p[0]+p[1]]){t.Fatal("native signed record differs")};hits++
    }
   }
   wall:=time.Since(at);runtime.ReadMemStats(&b)
   t.Logf("MA1043 fixture=%d m=%d native=%d responses=%d bytes=%d alloc=%d ns=%d",f,m,native,hits,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,wall.Nanoseconds())
   l.close();if e:=os.RemoveAll(l.dir);e!=nil{t.Fatal(e)}
  }
 }
}
var ma1043R *dwDcoreWRecord
var ma1043Int int
func BenchmarkMA1043(b *testing.B) {
 for _,n:=range []int{4,128,4096,32768} {
  ma1043Mode.Store(0)
  raw,recs:=ma1043Table(b,n,false)
  r:=bytes.NewReader(raw)
  for j,m:=range []int64{0,1,2,4,7,0} {
   b.Run(fmt.Sprintf("open/%d/%d-m%d",n,j,m),func(b *testing.B){
    ma1043Mode.Store(m);b.ReportAllocs()
    for b.Loop(){ma1043R,_=dwDcoreOpenWRecord(r,int64(len(raw)))}
   })
   b.Run(fmt.Sprintf("write/%d/%d-m%d",n,j,m),func(b *testing.B){
    ma1043Mode.Store(m);b.ReportAllocs()
    for b.Loop(){_,_=dwDcore_writeTable(io.Discard,nil,dwDcore_wTrailerMagic,[32]byte{},17,123,[32]byte{},recs,int64(len(dwDcore_wMagic)))}
   })
   b.Run(fmt.Sprintf("lookup/%d/%d-m%d",n,j,m),func(b *testing.B){
    ma1043Mode.Store(m);b.ReportAllocs()
    rec,e:=dwDcoreOpenWRecord(r,int64(len(raw)));if e!=nil{b.Fatal(e)}
    var i uint64
    for b.Loop(){i+=97453;ma1043Int=rec.frameAt(int64(i%uint64(rec.Size)))}
   })
  }
 }
}
var _=binary.MaxVarintLen64
var _=context.Background
