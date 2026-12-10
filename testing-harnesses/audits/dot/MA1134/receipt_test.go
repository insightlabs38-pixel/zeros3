package main

import(
 "bytes"
 "crypto/sha256"
 "encoding/binary"
 "io"
 "runtime"
 "sync/atomic"
 "syscall"
 "testing"
)
var ma1134Mode atomic.Int64
func ma1134CPU()int64{
 var r syscall.Rusage
 if syscall.Getrusage(syscall.RUSAGE_SELF,&r)!=nil{return 0}
 return int64(r.Utime.Sec+r.Stime.Sec)*1e9+int64(r.Utime.Usec+r.Stime.Usec)*1000
}
func TestMA1134VirtualOffsets(t *testing.T){
 l:=newAuthLab(t);defer l.close();defer ma1134Mode.Store(0)
 const N=2048
 var refs []repChunkRef
 var data []byte
 bounds:=make([]int64,0,N+1)
 for i:=0;i<N;i++{
  width:=1536+((i*2171+i*i)%11333)
  part:=make([]byte,width)
  for j:=0;j<width;j+=32{
   var seed [16]byte;binary.LittleEndian.PutUint64(seed[:8],uint64(i));binary.LittleEndian.PutUint64(seed[8:],uint64(j))
   sha:=sha256.Sum256(seed[:]);copy(part[j:],sha[:])
  }
  q,e:=l.s.casWrite(part);mustOK(t,e)
  bounds=append(bounds,int64(len(data)))
  refs=append(refs,repChunkRef{SHA:q,Len:uint32(width)})
  data=append(data,part...)
 }
 bounds=append(bounds,int64(len(data)));id:=sha256.Sum256(data)
 for _,mode:=range []int64{0,8,16,32}{
  ma1134Mode.Store(mode)
  d:=&repDesc{Size:int64(len(data)),Refs:refs};mustOK(t,d.validate())
  for i,b:=range bounds[:N]{
   got,start:=d.ma1134Seek(b)
   if got!=i||start!=b{t.Fatal("start boundary changed",mode,i,got,start)}
   got,start=d.ma1134Seek(bounds[i+1]-1)
   if got!=i||start!=b{t.Fatal("end boundary changed",mode,i,got,start)}
  }
  src:=l.s.newRepSource(map[[32]byte]*repDesc{id:d},nil)
  for j:=0;j<49;j++{
   off:=int64((j*781993)%(len(data)-4096)); if j==48{off=int64(len(data))-67}
   y:=make([]byte,4096);got,e:=src.ReadAt(id,y,off)
   n:=int(min(4096,int64(len(data))-off))
   if got!=n||!bytes.Equal(y[:n],data[off:off+int64(n)])||(n==4096&&e!=nil)||(n!=4096&&e!=io.EOF){t.Fatal("native read changed",mode,j,off,got,e)}
  }
  src.close();t.Logf("stride=%d checked_boundaries=%d native_ranges=49 offset_bytes=%d",mode,2*N,8*(cap(d.offs)+cap(d.ma1134Points)))
 }
 for round,order:=range [][]int64{{0,8,16,32,0},{32,16,0,8,0},{0,16,8,32,0}}{
  for _,mode:=range order{
   ma1134Mode.Store(mode)
   d:=&repDesc{Size:int64(len(data)),Refs:refs};mustOK(t,d.validate())
   src:=l.s.newRepSource(map[[32]byte]*repDesc{id:d},nil)
   runtime.GC()
   var a,b runtime.MemStats
   runtime.ReadMemStats(&a);cc:=ma1134CPU()
   dst:=make([]byte,4096)
   for j:=0;j<256;j++{
    at:=(j*93811+round*37)%(len(data)-4096)
    n,e:=src.ReadAt(id,dst,int64(at));mustOK(t,e)
    if n!=len(dst)||!bytes.Equal(dst,data[at:at+4096]){t.Fatal("paired native read changed",round,mode,j)}
   }
   cpu:=ma1134CPU()-cc;runtime.ReadMemStats(&b)
   src.close()
   t.Logf("round=%d stride=%d n=256 offset_bytes=%d cpu=%d alloc=%d",round,mode,8*(cap(d.offs)+cap(d.ma1134Points)),cpu,b.TotalAlloc-a.TotalAlloc)
  }
 }
 chunk:=make([]byte,repDirectMax)
 for i:=range chunk{chunk[i]=byte(i^(i>>9))}
 sha,e:=l.s.casWrite(chunk);mustOK(t,e)
 huge:=bytes.Repeat([]byte{3},32)
 var virt [32]byte;copy(virt[:],huge)
 const count=16640
 large:=make([]repChunkRef,count)
 for i:=range large{large[i]=repChunkRef{SHA:sha,Len:uint32(len(chunk))}}
 for _,m:=range []int64{0,16,32}{
  ma1134Mode.Store(m);d:=&repDesc{Size:int64(count)*int64(len(chunk)),Refs:large};mustOK(t,d.validate())
  src:=l.s.newRepSource(map[[32]byte]*repDesc{virt:d},nil)
  good:=append(bytes.Clone(chunk[len(chunk)-81:]),chunk[:199]...)
  at:=(int64(1)<<32)-81
  buf:=make([]byte,len(good));n,e:=src.ReadAt(virt,buf,at);mustOK(t,e)
  if n!=len(good)||!bytes.Equal(good,buf){t.Fatal("large offset lost high bits",m,n)}
  src.close();t.Logf("stride=%d logical_large=%d",m,d.Size)
 }
}
