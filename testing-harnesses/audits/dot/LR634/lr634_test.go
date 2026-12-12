package main

import (
 "fmt"
 "os"
 "path/filepath"
 "slices"
 "testing"
)

func TestLR634SmallHistoryOffloadGeometry(t *testing.T){
 r:=newDF22Remote(t)
 for _,lane:=range []string{"curl","nginx","zstd"}{
  t.Run(lane,func(t *testing.T){
   dir:=t.TempDir()
   s,e:=OpenStore(dir);if e!=nil{t.Fatal(e)}
   if e=s.CreateBucket("b");e!=nil{t.Fatal(e)}
   src,e:=filepath.Glob(filepath.Join(os.Getenv("LR631_CORPUS"),lane+"-*.tar.gz"))
   if e!=nil||len(src)!=4{t.Fatal("source cohort missing",e,len(src))}
   var logical int64
   var versions int
   sizes:=[]int{685073,871461,634197,941353,827113}
   want:=map[string][]byte{}
   for _,p:=range src{
    b,e:=os.ReadFile(p);if e!=nil{t.Fatal(e)}
    for off,j:=0,0;off<len(b);j++{
     end:=min(off+sizes[j%len(sizes)],len(b))
     key:=fmt.Sprintf("part-%03d",j)
     if _,e=s.PutObject("b",key,b[off:end],"application/octet-stream",nil);e!=nil{t.Fatal(e)}
     want[key]=b[off:end];logical+=int64(end-off);versions++;off=end
    }
   }
   if e=s.Close();e!=nil{t.Fatal(e)}
   if authCommitHook!=nil&&!g1Exempt.Load(){
    if _,e=compactStore(dir,authCompactOpts());e!=nil{t.Fatal(e)}
   }
   if _,e=tierMove(dir,tierMoveOptions{From:tierHot,To:tierCold,All:true,Apply:true});e!=nil{t.Fatal(e)}
   df22Init(t,dir,r,"geometry-"+lane)
   s,e=OpenStore(dir);if e!=nil{t.Fatal(e)}
   defer s.Close()
   rr,e:=s.reachabilityScan(false,nil);if e!=nil||!rr.OK(){t.Fatal(e,rr)}
   direct:=s.packUsagesLive(rr.liveSet())
   // The plain scan keeps binary live sets. Materialize before testing the
   // older hex-map maintenance calls, as computeReachabilityObserved does.
   rr.materializeChunkMaps()
   packed:=s.packUsages(rr.live())
   if !slices.Equal(direct,packed){t.Fatal("binary and compatibility usage maps differ")}

   var fixed, bodyLogical, metaLogical, metaRecords, coldCount int64
   for _,u:=range packed{
    if u.Tier!="cold"{continue}
    coldCount++;fixed+=u.Size
    if u.LiveManifestRecords>0{
     metaRecords+=int64(u.LiveManifestRecords)
     metaLogical+=u.LiveManifestLogicalBytes
     bodyLogical+=u.LiveLogicalBytes-u.LiveManifestLogicalBytes
    }
   }
   opt:=DefaultRemoteOffloadOptions()
   rep,e:=s.remoteOffload(opt);if e!=nil||rep.Packs!=0||rep.KeptMetadata<1{
    t.Fatalf("expected representative small-history mixed packs: %+v %v",rep,e)
   }
   if coldCount==0||metaRecords==0||bodyLogical==0{t.Fatalf("expected mixed metadata pack %d %d %d",coldCount,metaRecords,bodyLogical)}
   loose,e:=s.scanLooseLive(rr.ReferencedChunks)
   if e!=nil{t.Fatal(e)}
   var looseBytes int64
   for _,n:=range loose{looseBytes+=n}
   if e=s.Close();e!=nil{t.Fatal(e)}
   df38Read(t,dir,want)
   t.Logf("LR634 row %s versions=%d submitted_bytes=%d cold_pack_files=%d cold_pack_file_bytes=%d cold_pack_live_body_logical_bytes=%d live_manifest_count=%d live_manifest_logical_bytes=%d live_loose_chunks=%d live_loose_file_bytes=%d offload_eligible=%d",lane,versions,logical,coldCount,fixed,bodyLogical,metaRecords,metaLogical,len(loose),looseBytes,rep.Packs)
  })
 }
}
