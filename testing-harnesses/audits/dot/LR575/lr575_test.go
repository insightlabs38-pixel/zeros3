package main
import(
 "bytes"
 "bufio"
 "crypto/sha256"
 "encoding/binary"
 "encoding/hex"
 "io"
 "fmt"
 "net/http"
 "net/http/httptest"
 "os"
 "testing"
 "time"
)
func TestLR575ProofSetupAcrossNativePackTurnover(t *testing.T){
 g1CDCSpecific(t,"layout")
 df56Writer(t,false)
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j1")
 t.Setenv("ZEROS3_CHUNK_CACHE_MIB","0")
 oldRaw,oldSeg:=remoteRawBlockLog,smallObjectSegments
 remoteRawBlockLog,smallObjectSegments=14,false
 defer func(){remoteRawBlockLog,smallObjectSegments=oldRaw,oldSeg;lr569Indexes=nil}()
 for _,fixture:=range []string{"release","shifted"}{
  t.Run(fixture,func(t *testing.T){
   var rev [3][]byte
   for i:=range rev{
    b,e:=os.ReadFile(fmt.Sprintf("../tmp/%s-%d.zip",fixture,i));mustOK(t,e);rev[i]=b
   }
   dir:=t.TempDir()
   cache:=[3]map[string]*remoteReadIndex{nil,{},{}}
   seen:=map[string]int{}
   for tick,i:=range []int{0,1,2,1,0,2,1,0,2,1,0,1}{
    s,e:=OpenStore(dir);mustOK(t,e)
    if tick==0{mustOK(t,s.CreateBucket("b"))}
    lr569Indexes=nil
    data:=rev[i]
    _,e=s.PutObject("b","archive.zip",data,"application/zip",nil);mustOK(t,e)
    rr,e:=s.reachabilityScan(false,nil);mustOK(t,e)
    _,e=s.compactLive(rr.liveSet(),compactOptions{Tier:tierHot,TargetBytes:1<<20,MinBytes:1,PackSmall:true});mustOK(t,e)
    keep:=1
    plan,e:=s.PlanHistoryPrune(historyPruneOptions{Bucket:"b",KeepLast:&keep});mustOK(t,e)
    mustOK(t,s.ApplyHistoryPrune(&plan))
    rr,e=s.reachabilityScan(false,nil);mustOK(t,e)
    if !rr.OK(){t.Fatal("retention observation is not exact")}
    rep,e:=s.repack(rr,repackOptions{TargetBytes:1<<20,MaxLivePercent:100,Compress:true,RawMinBenefit:archiveMinBenefit});mustOK(t,e)
    mustOK(t,s.Close());s,e=OpenStore(dir);mustOK(t,e)
    _,m,e:=s.HeadObject("b","archive.zip");mustOK(t,e)
    st:=s.packSnap()
    liveFile:=map[string]bool{}
    current:=map[string]packInfo{}
    for _,p:=range st.packs{if !p.open{liveFile[p.id]=true}}
    for _,c:=range m.Chunks{
     sha,e:=decodeHexSHA256(c.SHA256);mustOK(t,e)
     p,ok:=st.lookup(sha)
     if ok&&p.codec==packCodecRaw&&!st.packs[p.pack].open{q:=st.packs[p.pack];current[q.id]=q}
    }
    if len(current)==0{t.Fatal("no native raw archive source")}
    for id:=range seen{if !liveFile[id]{delete(seen,id)}}
    for id:=range current{seen[id]++}
    h,signer:=newTestServerAndSignerFor(t,s)
    for mode:=range 3{
     lr569Indexes=nil
     var setup,meta,b,calls int64
     built,warmed:=0,0
     if mode!=0{
      lr569Indexes=map[string]*remoteReadIndex{}
      for id:=range cache[mode]{if !liveFile[id]{delete(cache[mode],id)}}
      for id,p:=range current{
       ri:=cache[mode][id]
       if ri==nil&&(mode==1||seen[id]>=2){
        f,e:=openPack(p.path);mustOK(t,e)
        prior:=lr564PackBytes.Load()
        raw,e:=lr572RawReadIndex(f,p.size,p.id,14,0);if e==errNoSpan {raw,e=buildRemoteReadIndex(f,p.size,p.id,0)};mustOK(t,e)
        setup+=lr564PackBytes.Load()-prior
        mustOK(t,f.Close())
        if len(raw)!=0{ri,e=parseRemoteReadIndex(raw);mustOK(t,e);cache[mode][id]=ri;built++}
       }else if ri!=nil{warmed++}
       if ri!=nil{lr569Indexes[p.path]=ri}
      }
      for _,ri:=range cache[mode]{meta+=ri.bytes}
     }
     const n=4096
     for j:=range 10{
      off:=(int64(j)*40219+7593)*(int64(len(data))-n)/405372
      s.purgeReadCaches()
      uri:="/b/archive.zip"
      q:=httptest.NewRequest(http.MethodGet,uri,nil)
      q.Header.Set("Range",fmt.Sprintf("bytes=%d-%d",off,off+n-1))
      signTestRequest(t,q,signer,uri,"",nil,time.Now(),nil)
      w:=httptest.NewRecorder()
      q0,b0:=lr564PackCalls.Load(),lr564PackBytes.Load()
      h.ServeHTTP(w,q)
      calls+=lr564PackCalls.Load()-q0;b+=lr564PackBytes.Load()-b0
      if w.Code!=206||!bytes.Equal(w.Body.Bytes(),data[off:off+n]){t.Fatalf("retention read differs, status %d",w.Code)}
     }
     t.Logf("LR575 row fixture=%s tick=%d mode=%d current_packs=%d live_packs=%d built=%d reused=%d setup_bytes=%d response_bytes=%d file_calls=%d meta_bytes=%d rewrite=%d signed=10",fixture,tick,mode,len(current),len(liveFile),built,warmed,setup,b,calls,meta,rep.BytesWritten)
    }
    lr569Indexes=nil
    mustOK(t,s.Close())
   }
  })
 }
}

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
