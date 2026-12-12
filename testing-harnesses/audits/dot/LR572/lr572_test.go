package main
import(
 "bufio"
 "bytes"
 "crypto/sha256"
 "encoding/binary"
 "encoding/hex"
 "fmt"
 "io"
 "os"
 "runtime"
 "testing"
)
func lr572RawReadIndex(f io.ReaderAt,size int64,id string,log uint8,offset int64)([]byte,error){
 entries,expected,e:=readPackLayout(f,size)
 if e!=nil{return nil,e}
 if hex.EncodeToString(expected[:])!=id{return nil,fmt.Errorf("unexpected index pack identity")}
 align:=(-offset)&((1<<log)-1)
 nEntries,mx,nHashes:=0,0,int64(0)
 for _,entry:=range entries{
  if entry.codec!=packCodecRaw{return nil,errNoSpan}
  mx=max(mx,int(entry.stored))
  if entry.logical<=1<<log{continue}
  _,n:=rawGrid(int64(entry.off),int64(entry.logical),align,log)
  nEntries++;nHashes+=n
 }
 if nHashes>size/sha256.Size{return nil,fmt.Errorf("invalid verified grid geometry")}
 meta:=make([]byte,0,16+nEntries*16)
 meta=append(meta,remoteReadIndexMagic...)
 meta=append(meta,remoteReadIndexVersion,log,0,0)
 meta=binary.LittleEndian.AppendUint32(meta,uint32(nEntries))
 meta=binary.LittleEndian.AppendUint32(meta,uint32(align))
 digests:=make([]byte,0,int(nHashes)*sha256.Size)
 h:=sha256.New()
 r:=bufio.NewReaderSize(io.TeeReader(io.NewSectionReader(f,0,size-packFooterSize),h),64<<10)
 if _,e=io.CopyN(io.Discard,r,packHeaderSize);e!=nil{return nil,e}
 var got,want [packRecordHeaderSize]byte
 buf:=make([]byte,mx)
 for _,entry:=range entries{
  depth:=entry.recHdr()
  if _,e=io.ReadFull(r,got[:depth]);e!=nil{return nil,e}
  putPackRecordHeader(want[:],entry)
  if !bytes.Equal(got[:depth],want[:depth]){return nil,fmt.Errorf("unexpected verified pack header")}
  p:=buf[:entry.stored]
  if _,e=io.ReadFull(r,p);e!=nil{return nil,e}
  if sha256.Sum256(p)!=entry.sha{return nil,fmt.Errorf("unexpected raw payload identity")}
  if entry.logical<=1<<log{continue}
  o:=int64(entry.off)
  g1,n:=rawGrid(o,int64(entry.logical),align,log)
  for k:=range n{
   lo,hi:=int64(0),g1-o
   if k>0{lo,hi=hi+(k-1)<<log,hi+k<<log}
   sum:=sha256.Sum256(p[lo:min(hi,int64(entry.logical))])
   digests=append(digests,sum[:]...)
  }
  meta=binary.LittleEndian.AppendUint64(meta,entry.off)
  meta=append(meta,remoteReadRaw,0,0,0)
  meta=binary.LittleEndian.AppendUint32(meta,uint32(n*sha256.Size))
 }
 if _,e=io.Copy(io.Discard,r);e!=nil{return nil,e}
 if !bytes.Equal(h.Sum(nil),expected[:]){return nil,fmt.Errorf("unexpected pack body identity")}
 if nEntries==0{return nil,nil}
 return append(meta,digests...),nil
}
func TestLR572BoundSinglePassRawIndex(t *testing.T){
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
     d:=lr564PackBytes.Load();runtime.ReadMemStats(&m1);baseBytes+=d-before
     before=lr564PackBytes.Load()
     next,e:=lr572RawReadIndex(f,p.size,p.id,log,offset);mustOK(t,e)
     varBytes+=lr564PackBytes.Load()-before
     runtime.ReadMemStats(&m2)
     baseAlloc+=int64(m1.TotalAlloc-m0.TotalAlloc)
     varAlloc+=int64(m2.TotalAlloc-m1.TotalAlloc)
     mustOK(t,f.Close())
     if !bytes.Equal(old,next){t.Fatal("bounded raw-only index differs")}
     indexBytes+=int64(len(next))
    }
    if total==0||indexBytes==0{t.Fatal("no native index evidence")}
    t.Logf("LR572 row rev=%d log=%d offset=%d pack_bytes=%d index_bytes=%d baseline_file_bytes=%d scanner_file_bytes=%d baseline_alloc=%d scanner_alloc=%d",rev,log,offset,total,indexBytes,baseBytes,varBytes,baseAlloc,varAlloc)
   }
  }
  mustOK(t,s.Close())
 }
}
