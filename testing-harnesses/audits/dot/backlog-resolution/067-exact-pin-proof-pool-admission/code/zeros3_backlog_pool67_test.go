package main

import (
 "bytes"
 "crypto/sha256"
 "encoding/hex"
 "fmt"
 "io"
 "math/rand/v2"
 "net/http/httptest"
 "os"
 "path/filepath"
 "runtime"
 "slices"
 "testing"
 "time"
)

func TestBacklogPool67(t *testing.T) {
 for _,mode:=range []string{"unique","shared","structured"}{t.Run(mode,func(t *testing.T){
  if mode=="structured"&&os.Getenv("ZEROS3_POOL67_CORPUS")==""{t.Skip("structured data not supplied")}
  s,e:=OpenStore(t.TempDir());if e!=nil{t.Fatal(e)};defer s.Close()
  if e=s.CreateBucket("b");e!=nil{t.Fatal(e)}
  srv:=NewServer(s,Credentials{},"us-east-1")
  r:=rand.New(rand.NewPCG(67,1))
  makePiece:=func()[]byte{b:=make([]byte,64<<10);for i:=range b{b[i]=byte(r.Uint32())};return b}
  var shared [][]byte
  for range 16{shared=append(shared,makePiece())}
  var objects int
  count:=map[[32]byte]int{}
  publish:=func(parts [][]byte){
   h:=sha256.New();var n int64;var ps []authPiece;var desc []syncChunkDescriptor
   for _,b:=range parts{
    if len(b)==0{continue}
    sum,e:=s.casWrite(b);if e!=nil{t.Fatal(e)}
    ps=append(ps,authPiece{sum,int64(len(b))});desc=append(desc,syncChunkDescriptor{SHA256:hex.EncodeToString(sum[:]),Length:int64(len(b))})
    h.Write(b);n+=int64(len(b));count[sum]++
   }
   sha:=[32]byte(h.Sum(nil));key:=fmt.Sprintf("k%04d",objects)
   req:=syncCommitRequest{Protocol:zeros3SyncProtocolVersion,CDC:zeros3SyncCDCFormat,Hash:zeros3SyncHashAlgorithm,Bucket:"b",Key:key,Chunks:desc,ObjectSHA256:hex.EncodeToString(sha[:])}
   func(){defer s.beginOp()();w:=httptest.NewRecorder();srv.commitSyncRequest(w,req);if w.Code!=200{t.Fatalf("commit %d %s",w.Code,w.Body.String())}}()
   if e:=s.authPublish(&authRecord{SHA:sha,Size:n,Gen:1,Form:authFormPin,Pieces:ps});e!=nil{t.Fatal(e)}
   objects++
  }
  if mode=="structured"{
   root:=os.Getenv("ZEROS3_POOL67_CORPUS");var files []string
   e:=filepath.WalkDir(root,func(p string,d os.DirEntry,e error)error{if e!=nil{return e};if !d.IsDir(){files=append(files,p)};return nil});if e!=nil{t.Fatal(e)};slices.Sort(files)
   for _,p:=range files{b,e:=os.ReadFile(p);if e!=nil{t.Fatal(e)};if len(b)==0{continue};var parts [][]byte;ch:=newCDCChunker(bytes.NewReader(b));for{q,e:=ch.nextView();if e==io.EOF{break};if e!=nil{t.Fatal(e)};parts=append(parts,bytes.Clone(q))};ch.release();publish(parts)}
  }else{
   for i:=0;i<160;i++{parts:=[][]byte{makePiece(),makePiece(),makePiece(),makePiece()}
    if mode=="shared"{parts[0]=shared[i%len(shared)];parts[2]=shared[(i+1)%len(shared)]}
    publish(parts)}
  }
  rr,e:=s.reachabilityScanOpts(reachOpts{deep:true,keepManifests:true});if e!=nil{t.Fatal(e)}
  if len(rr.AuthLive)!=objects{t.Fatalf("expected %d live distinct bodies, got %d",objects,len(rr.AuthLive))}
  reuse:=0;for _,n:=range count{if n>1{reuse++}}
  for trial:=0;trial<4;trial++{
   var peak,used int64;var entries int
   verifyBodyStatsHook=func(_ int64,p *authPiecePool){peak=p.peak;used=p.used;entries=len(p.at)}
   runtime.GC();var a,b runtime.MemStats;runtime.ReadMemStats(&a);at:=time.Now()
   var v VerifyResult;s.verifyBodiesDeep(rr,&v);elapsed:=time.Since(at);runtime.ReadMemStats(&b)
   verifyBodyStatsHook=nil
   if v.AuthoritiesVerified!=objects||len(v.Issues)!=0{t.Fatalf("body pass %d/%d %+v",v.AuthoritiesVerified,objects,v.Issues)}
   t.Logf("mode=%s trial=%d objects=%d pieces=%d reused=%d pool_peak=%d pool_used=%d entries=%d alloc=%d elapsed=%s",mode,trial,objects,len(count),reuse,peak,used,entries,b.TotalAlloc-a.TotalAlloc,elapsed)
  }
  v,e:=s.Verify(true);if e!=nil||!v.OK(){t.Fatalf("deep verify: %v %+v",e,v.Issues)}
 })}
}
