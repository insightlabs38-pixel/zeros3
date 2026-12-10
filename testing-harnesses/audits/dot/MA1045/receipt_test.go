package main

import ("testing";"context";"bytes";"os";"io";"compress/gzip";"crypto/sha256";"sync/atomic";"fmt";"slices";"runtime";"time";"sort";"encoding/json")
var ma1045Mode,ma1045Builds,ma1045Encodes,ma1045LogicalCalls,ma1045LogicalBytes,ma1045PackCalls,ma1045PackBytes atomic.Int64
func ma1045Archive(t *testing.T,file string) [][]byte {
 f,e:=os.Open("../../ma808/inputs/"+file);if e!=nil{t.Fatal(e)}
 z,e:=gzip.NewReader(f);if e!=nil{t.Fatal(e)}
 raw,e:=io.ReadAll(io.LimitReader(z,10<<20));z.Close();f.Close();if e!=nil{t.Fatal(e)}
 out:=[][]byte{raw}
 for i:=range 2 {
  x:=slices.Clone(raw)
  for j:=16447*(i+1);j<len(x);j+=86071 {
   for k:=j;k<min(j+4096,len(x));k+=23{x[k]^=byte(37+i)}
  }
  out=append(out,x)
 }
 return out
}
func TestMA1045PackedAuthority(t *testing.T) {
 a0,b0:=authWindowMin,authWindowSize;defer func(){authWindowMin,authWindowSize=a0,b0}()
 authWindowMin,authWindowSize=1<<20,1<<20
 for _,family:=range []string{"git.tar.gz","libarchive.tar.gz","random"} {
  var obj [][]byte
  if family=="random"{obj=authHistory(9477,3,9<<20)}else{obj=ma1045Archive(t,family)}
  var want [32]byte
  for round:=range 3 {
   for _,mode:=range [][]int64{{0,1,2,3,0},{0,3,2,1,0},{0,2,1,3,0}}[round] {
    ma1045Mode.Store(mode)
    l:=newAuthLab(t);l.s.writeBinaryManifests=true
    for i,b:=range obj {l.put(fmt.Sprintf("window-%d",i),b)}
    if _,e:=l.s.finishAuthorityArchive(context.Background(),0);e!=nil{t.Fatal(e)}
    l.close();_,oldPacked,_:=fb13Allocation(t,l.dir);if oldPacked==0{t.Fatal("fixture is not packed")}
    l.open()
    for _,p:=range []*atomic.Int64{&ma1045Builds,&ma1045Encodes,&ma1045LogicalCalls,&ma1045LogicalBytes,&ma1045PackCalls,&ma1045PackBytes}{p.Store(0)}
    var m,n runtime.MemStats;runtime.ReadMemStats(&m);at:=time.Now()
    rep:=l.migrate(AuthPolicy{MinSaving:.03,MaxDepth:2,Workers:4,WindowKiB:1024,SegmentKiB:64,MaxReadAmp:-1})
    wall:=time.Since(at);runtime.ReadMemStats(&n)
    builds,encodes,calls,kb,pcs,pbs:=ma1045Builds.Load(),ma1045Encodes.Load(),ma1045LogicalCalls.Load(),ma1045LogicalBytes.Load(),ma1045PackCalls.Load(),ma1045PackBytes.Load()
    if builds==0||encodes==0||pcs==0{t.Fatalf("missing path build=%d encode=%d pack=%d",builds,encodes,pcs)}
    var out []string
    for _,q:=range rep.Plans {
     d,e:=decodeHexSHA256(q.SHA);if e!=nil{t.Fatal(e)}
     rec,e:=l.s.authLoad(d);if e!=nil{t.Fatal(e)}
     if rec==nil||rec.Form!=authFormDelta{continue}
     blob,e:=l.s.authRecordBlob(rec);if e!=nil{t.Fatal(e)}
     if _,e=dwDcoreOpenWRecord(bytes.NewReader(blob),int64(len(blob)));e!=nil{t.Fatal(e)}
     out=append(out,fmt.Sprintf("%s:%x",q.SHA,sha256.Sum256(blob)))
    }
    if len(out)==0{t.Fatal("no materialized window delta")}
    sort.Strings(out);d,e:=json.Marshal(out);if e!=nil{t.Fatal(e)}
    h:=sha256.Sum256(d)
    if want==([32]byte{}){want=h};if want!=h{t.Fatalf("physical window envelopes changed %s %d %x %x",family,mode,h,want)}
    if _,e:=l.s.finishAuthorityArchive(context.Background(),0);e!=nil{t.Fatal(e)}
    l.close();l.open()
    read:=gf2SignedReader(t,l)
    for i,b:=range obj {
     for _,p:=range []int{9,(1<<20)-29,len(b)-6111}{
      if !bytes.Equal(read(fmt.Sprintf("window-%d",i),p,4096),b[p:p+4096]){t.Fatal("signed range differs")}
     }
    }
    t.Logf("MA1045 f=%s r=%d m=%d builds=%d encodes=%d slices=%d input=%d pack_calls=%d pack_bytes=%d total_alloc=%d ns=%d hash=%x",family,round,mode,builds,encodes,calls,kb,pcs,pbs,n.TotalAlloc-m.TotalAlloc,wall.Nanoseconds(),h)
    l.close();if e:=os.RemoveAll(l.dir);e!=nil{t.Fatal(e)}
   }
  }
 }
}
