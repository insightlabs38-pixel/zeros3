package main

import (
 "bytes"
 "compress/gzip"
 "fmt"
 "io"
 "maps"
 "net/http"
 "net/http/httptest"
 "os"
 "path/filepath"
 "slices"
 "strings"
 "testing"
 "time"
)

type lr630Member struct{ path,out string; side remoteSidecar }
func (m *lr630Member) span()lr629Span{return lr629Span{m.side.Offset+packHeaderSize,m.side.Offset+m.side.IndexOffset}}
func lr630Windows(m []lr630Member, max, gap int64)[]lr629Span{
 var w []lr629Span
 for _,p:=range m{
  s:=p.span()
  for s.lo<s.hi{
   if len(w)>0{
    x:=&w[len(w)-1]
    if s.lo>=x.hi&&s.lo-x.hi<=gap&&s.lo-x.lo<max{
     x.hi=min(s.hi,x.lo+max)
     s.lo=x.hi
     continue
    }
   }
   k:=min(s.hi,s.lo+max)
   w=append(w,lr629Span{s.lo,k});s.lo=k
  }
 }
 return w
}
func lr630Prepare(m lr630Member)error{
 src,e:=os.Open(m.path);if e!=nil{return e};defer src.Close()
 var stub [packHeaderSize]byte
 if _,e=src.ReadAt(stub[:],0);e!=nil{return e}
 h,e:=stubPackHeader(stub[:]);if e!=nil{return e}
 dst,e:=os.OpenFile(m.out,os.O_RDWR|os.O_CREATE|os.O_EXCL,0600);if e!=nil{return e}
 if _,e=dst.Write(h[:]);e==nil {
  _,e=dst.Seek(m.side.IndexOffset,io.SeekStart)
  if e==nil{
   var n int64;n,e=io.Copy(dst,io.NewSectionReader(src,m.side.IndexOffset,m.side.Size-m.side.IndexOffset))
   if e==nil&&n!=m.side.Size-m.side.IndexOffset{e=io.ErrUnexpectedEOF}
  }
 }
 if cerr:=dst.Close();e==nil{e=cerr}
 return e
}
func lr630Candidate(t *testing.T, rs *remoteStore, groups map[string][]lr630Member, dir string){
 t.Helper()
 scratch:=make([]byte,remoteScanWindow)
 for _,k:=range slices.Sorted(maps.Keys(groups)){
  m:=groups[k]
  for _,p:=range m{ if e:=lr630Prepare(p);e!=nil{t.Fatal(e)} }
  for _,w:=range lr630Windows(m,remoteScanWindow,4<<10){
   buf:=scratch[:w.hi-w.lo]
   if e:=rs.readAt(k,m[0].side.ObjectSize,buf,w.lo,false);e!=nil{t.Fatal(e)}
   for _,p:=range m{
    span:=p.span();lo,hi:=max(w.lo,span.lo),min(w.hi,span.hi)
    if lo>=hi{continue}
    f,e:=os.OpenFile(p.out,os.O_WRONLY,0);if e!=nil{t.Fatal(e)}
    n,e:=f.WriteAt(buf[lo-w.lo:hi-w.lo],lo-p.side.Offset)
    if ce:=f.Close();e==nil{e=ce}
    if e!=nil||int64(n)!=hi-lo{t.Fatalf("write %d %v",n,e)}
   }
  }
  for _,p:=range m{
   f,e:=os.OpenFile(p.out,os.O_RDWR,0);if e!=nil{t.Fatal(e)}
   e=f.Sync();if ce:=f.Close();e==nil{e=ce};if e!=nil{t.Fatal(e)}
   pi,_,e:=verifyPackFile(p.out);if e!=nil||pi.id!=p.side.ID{t.Fatalf("ordinary pack verification %v id=%s want=%s",e,pi.id,p.side.ID)}
   if e=syncDir(dir);e!=nil{t.Fatal(e)}
  }
 }
}
func TestLR635ConfiguredCohortRecall(t *testing.T){
 r:=newDF22Remote(t)
 for _,lane:=range []struct{name string; sat int; bundled bool}{
  {"curl",1,true},{"nginx",1,true},{"zstd",1,true},
 }{
  for _,rtt:=range []time.Duration{0,15*time.Millisecond}{
   name:=fmt.Sprintf("%s-%d",lane.name,rtt/time.Millisecond)
   t.Run(name,func(t *testing.T){
    below:=int64(0);if lane.bundled{below=4<<20}
    dir,want:=lr635SourceFixture(t,r,lane.name,name,below)
    proxy:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,q *http.Request){
     if q.Method==http.MethodGet&&q.Header.Get("Range")!=""{time.Sleep(rtt)}
     df38Forward(w,q,r.url)
    }))
    defer proxy.Close()
    df38Repoint(t,dir,proxy.URL)
    closeRemoteStore(dir)
    s,e:=OpenStore(dir);if e!=nil{t.Fatal(e)}
    defer s.Close()
    rs,e:=remoteStoreFor(dir);if e!=nil{t.Fatal(e)}
    out:=t.TempDir()
    groups:=map[string][]lr630Member{}
    for _,p:=range s.packSnap().packs{
     b:=remoteBodyAt(p.path);if b==nil||b.side.IndexOffset<=packHeaderSize{continue}
     groups[b.side.Key]=append(groups[b.side.Key],lr630Member{p.path,filepath.Join(out,p.id+packFileSuffix),b.side})
    }
    ext:=map[string][]lr629Span{}
    var ids []string
    for k,m:=range groups{
     slices.SortFunc(m,func(a,b lr630Member)int{
      if a.side.Offset<b.side.Offset{return -1};if a.side.Offset>b.side.Offset{return 1};return strings.Compare(a.side.ID,b.side.ID)
     })
     var keep []lr630Member
     for i,p:=range m{if i%lane.sat==0{
      keep=append(keep,p);ids=append(ids,p.side.ID);ext[k]=append(ext[k],p.span())
     }}
     groups[k]=keep
    }
    if len(ids)<2{t.Fatal("need two or more source-derived cold packs",len(ids))}
    var maxMemberCount int
    for _,m:=range groups{maxMemberCount=max(maxMemberCount,len(m))}
    t.Logf("LR635 topology %s objects=%d max_requested_members=%d",name,len(groups),maxMemberCount)
    ref:=lr629Cost(ext,remoteScanWindow,-1)
    model:=lr629Cost(ext,remoteScanWindow,4<<10)
    before:=rs.snapshot()
    now:=time.Now()
    lr630Candidate(t,rs,groups,out)
    candWall:=time.Since(now)
    after:=rs.snapshot()
    if n,b:=after.Gets-before.Gets,after.GetBytes-before.GetBytes;n!=model.req||b!=model.bytes{
     t.Fatalf("candidate count n=%d/%d bytes=%d/%d",n,model.req,b,model.bytes)
    }
    now=time.Now()
    rp,e:=s.remoteRecall(ids,true);if e!=nil{t.Fatal(e)}
    stockWall:=time.Since(now)
    end:=rs.snapshot()
    if n,b:=end.Gets-after.Gets,end.GetBytes-after.GetBytes;n!=ref.req||b!=ref.bytes||rp.Packs!=len(ids){
     t.Fatalf("stock count n=%d/%d bytes=%d/%d packs=%d/%d",n,ref.req,b,ref.bytes,rp.Packs,len(ids))
    }
    for _,m:=range groups{
     for _,p:=range m{
      a,e:=os.ReadFile(p.path);if e!=nil{t.Fatal(e)}
      b,e:=os.ReadFile(p.out);if e!=nil||!bytes.Equal(a,b){t.Fatalf("pack bytes mismatch %s: %v",p.side.ID,e)}
     }
    }
    if e=s.Close();e!=nil{t.Fatal(e)}
    df38Read(t,dir,want)
    t.Logf("LR635 row %s packs=%d stock_gets=%d candidate_gets=%d stock_bytes=%d candidate_bytes=%d stock_wall_ms=%.2f candidate_wall_ms=%.2f",name,len(ids),ref.req,model.req,ref.bytes,model.bytes,float64(stockWall)/float64(time.Millisecond),float64(candWall)/float64(time.Millisecond))
   })
  }
 }
}

func lr635SourceFixture(t *testing.T,r *df22Remote, source,prefix string, below int64)(string,map[string][]byte){
 t.Helper()
 dir:=t.TempDir()
 s,e:=OpenStore(dir);if e!=nil{t.Fatal(e)}
 if e=s.CreateBucket("b");e!=nil{t.Fatal(e)}
 src,e:=filepath.Glob(filepath.Join(os.Getenv("LR631_CORPUS"),source+"-*.tar.gz"))
 if e!=nil||len(src)!=4{t.Fatal("exact source family expected",source,len(src),e)}
 bodies:=map[string][]byte{}
 sizes:=[]int{1485073,1871461,1434197,1941353,1827113}
 for _,name:=range src{
  file,e:=os.Open(name);if e!=nil{t.Fatal(e)}
  gr,e:=gzip.NewReader(file);if e!=nil{file.Close();t.Fatal(e)}
  b,e:=io.ReadAll(gr)
  gr.Close()
  file.Close()
  if e!=nil{t.Fatal(e)}
  for off,j:=0,0;off<len(b);j++{
   end:=min(off+sizes[j%len(sizes)],len(b))
   key:=fmt.Sprintf("part-%03d",j)
   body:=b[off:end]
   if _,e:=s.PutObject("b",key,body,"application/octet-stream",nil);e!=nil{t.Fatal(e)}
   bodies[key]=body;off=end
  }
 }
 if e=s.Close();e!=nil{t.Fatal(e)}
 if authCommitHook!=nil&&!g1Exempt.Load(){
  if _,e=compactStore(dir,authCompactOpts());e!=nil{t.Fatal(e)}
 }
 if _,e=tierMove(dir,tierMoveOptions{From:tierHot,To:tierCold,All:true,Apply:true});e!=nil{t.Fatal(e)}
 df22Init(t,dir,r,prefix)
 s,e=OpenStore(dir);if e!=nil{t.Fatal(e)}
 defer s.Close()
 opt:=DefaultRemoteOffloadOptions()
 baseline,e:=s.remoteOffload(opt)
 if e!=nil{t.Fatal(e)}
 var small,med int
 for _,p:=range s.packSnap().packs{
  if p.tier!=tierCold{continue}
  if p.size<1<<20{small++}else if p.size<2<<20{med++}
 }
 t.Logf("LR635 default dry-run packs=%d bundles=%d cold_under_1MiB=%d cold_1to2MiB=%d",baseline.Packs,baseline.Bundles,small,med)
 opt.Apply,opt.BundleBelow=true,2<<20
 rep,e:=s.remoteOffload(opt)
 if e!=nil||rep.Packs<2{t.Fatalf("source-derived offload %+v %v",rep,e)}
 t.Logf("LR635 offload packs=%d objects=%d bundles=%d kept_meta=%d",rep.Packs,rep.Objects,rep.Bundles,rep.KeptMetadata)
 return dir,bodies
}
