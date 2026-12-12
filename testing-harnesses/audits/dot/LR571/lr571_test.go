package main
import(
 "bytes"
 "crypto/sha256"
 "encoding/binary"
 "fmt"
 "os"
 "runtime"
 "testing"
)
func lr571RawFromVerifiedScan(path,id string,log uint8,offset int64)([]byte,error){
 a:=(-offset)&((1<<log)-1)
 head:=append([]byte(remoteReadIndexMagic),remoteReadIndexVersion,log,0,0,0,0,0,0)
 head=binary.LittleEndian.AppendUint32(head,uint32(a))
 body:=[]byte{}
 count:=0
 out,_,e:=verifyPackFileWhile(path,func(entry packEntry, logical, _ []byte)bool{
  if entry.codec!=packCodecRaw{return false}
  if len(logical)<=1<<log{return true}
  o:=int64(entry.off)
  g1,n:=rawGrid(o,int64(len(logical)),a,log)
  for k:=range n{
   lo,hi:=int64(0),g1-o
   if k>0{lo,hi=hi+(k-1)<<log,hi+k<<log}
   sum:=sha256.Sum256(logical[lo:min(hi,int64(len(logical)))])
   body=append(body,sum[:]...)
  }
  head=binary.LittleEndian.AppendUint64(head,entry.off)
  head=append(head,remoteReadRaw,0,0,0)
  head=binary.LittleEndian.AppendUint32(head,uint32(n*sha256.Size))
  count++
  return true
 })
 if e!=nil{return nil,e}
 if out.id!=id{return nil,fmt.Errorf("unexpected verified pack")}
 if count==0{return nil,nil}
 binary.LittleEndian.PutUint32(head[8:12],uint32(count))
 return append(head,body...),nil
}
func TestLR571BuildRawIndexInExistingVerifiedScan(t *testing.T){
 g1CDCSpecific(t,"layout")
 df56Writer(t,false)
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j1")
 oldSeg,oldLog:=smallObjectSegments,remoteRawBlockLog
 smallObjectSegments=false
 defer func(){smallObjectSegments,remoteRawBlockLog=oldSeg,oldLog}()
 for _,rev:=range []int{0,2}{
  data,e:=os.ReadFile(fmt.Sprintf("../tmp/rev%d.zip",rev));mustOK(t,e)
  dir:=t.TempDir();s,e:=OpenStore(dir);mustOK(t,e)
  mustOK(t,s.CreateBucket("b"))
  _,e=s.PutObject("b","archive",data,"application/zip",nil);mustOK(t,e)
  rr,e:=s.reachabilityScan(false,nil);mustOK(t,e)
  _,e=s.compactLive(rr.liveSet(),compactOptions{Tier:tierHot,TargetBytes:1<<20,MinBytes:1,PackSmall:true});mustOK(t,e)
  for _,log:=range []uint8{12,14}{
   remoteRawBlockLog=log
   for _,offset:=range []int64{0,4093,16367}{
    var total,baseBytes,varBytes,indexBytes,baseAlloc,varAlloc int64
    for _,p:=range s.packSnap().packs{
     if p.open{continue}
     total+=p.size
     f,e:=openPack(p.path);mustOK(t,e)
     var m0,m1,m2 runtime.MemStats
     runtime.ReadMemStats(&m0);before:=lr564PackBytes.Load()
     old,e:=buildRemoteReadIndex(f,p.size,p.id,offset);mustOK(t,e)
     d:=lr564PackBytes.Load();runtime.ReadMemStats(&m1)
     baseBytes+=d-before
     mustOK(t,f.Close())
     before=lr564PackBytes.Load()
     next,e:=lr571RawFromVerifiedScan(p.path,p.id,log,offset);mustOK(t,e)
     varBytes+=lr564PackBytes.Load()-before
     runtime.ReadMemStats(&m2)
     baseAlloc+=int64(m1.TotalAlloc-m0.TotalAlloc)
     varAlloc+=int64(m2.TotalAlloc-m1.TotalAlloc)
     if !bytes.Equal(old,next){t.Fatal("serialized verified metadata differed")}
     indexBytes+=int64(len(next))
    }
    if total==0||indexBytes==0{t.Fatal("no index evidence")}
    t.Logf("LR571 row rev=%d log=%d offset=%d pack_bytes=%d index_bytes=%d baseline_file_bytes=%d scanner_file_bytes=%d baseline_alloc=%d scanner_alloc=%d",rev,log,offset,total,indexBytes,baseBytes,varBytes,baseAlloc,varAlloc)
   }
  }
  mustOK(t,s.Close())
 }
}
