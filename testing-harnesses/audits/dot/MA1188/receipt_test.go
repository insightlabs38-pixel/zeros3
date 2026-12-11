package main
import("bytes";"crypto/sha256";"fmt";"io";"net/http/httptest";"os";"runtime";"slices";"sync/atomic";"syscall";"testing")
var ma1188Mode atomic.Int64
func ma1178CPU()int64{
 var r syscall.Rusage
 if syscall.Getrusage(syscall.RUSAGE_SELF,&r)!=nil{return 0}
 return int64(r.Utime.Sec+r.Stime.Sec)*1e9+int64(r.Utime.Usec+r.Stime.Usec)*1000
}
func TestMA1188VerifySizingMoves(t *testing.T){
 g1CDCSpecific(t,"layout")
 for _,n:=range []int{32,256}{
  t.Run(fmt.Sprint(n),func(t *testing.T){
   src:=t.TempDir();s,e:=OpenStore(src);mustOK(t,e);mustOK(t,s.CreateBucket("b"))
   payload:=func(i int)[]byte{return genRandomBytes(int64(117800+i),(24<<20)/n)}
   for i:=0;i<n;i++{
    _,e=s.PutObject("b",fmt.Sprintf("item-%02d",i),payload(i),"application/octet-stream",nil);mustOK(t,e);s.sealSegments()
   }
   mustOK(t,s.Close())
   p,e:=tierMove(src,tierMoveOptions{From:tierHot,To:tierWarm,All:true});mustOK(t,e)
   if len(p.Packs)<n{t.Fatal("native move scope too small",len(p.Packs),n)}
   ids:=[]string{};for _,v:=range p.Packs{ids=append(ids,v.ID)}
   for pair,order:=range [][3]int64{{0,1,2},{1,2,0},{2,0,1}}{
    for _,mode:=range order{
     dst:=t.TempDir();mustOK(t,os.CopyFS(dst,os.DirFS(src)));ma1188Mode.Store(mode)
     var a,b runtime.MemStats;runtime.GC();runtime.ReadMemStats(&a);start:=ma1178CPU()
     r,e:=tierMove(dst,tierMoveOptions{From:tierHot,To:tierWarm,All:true,Apply:true})
     cpu:=ma1178CPU()-start;runtime.ReadMemStats(&b);mustOK(t,e)
     if !slices.Equal(r.Packs,p.Packs)||r.PacksMoved!=len(ids){t.Fatal("applied plan changed",r,p)}
     retry,e:=tierMove(dst,tierMoveOptions{From:tierHot,To:tierWarm,IDs:slices.Clone(ids),Apply:true});mustOK(t,e)
     if retry.PacksMoved!=0||len(retry.Packs)!=len(ids){t.Fatal("existing destination retry changed",retry)}
     for _,it:=range retry.Packs{if it.Action!="already-moved"{t.Fatal(it)}}
     s,e=OpenStore(dst);mustOK(t,e)
     v,e:=s.Verify(true);mustOK(t,e);if !v.OK(){t.Fatal(v.Issues)}
     h,signer:=newTestServerAndSignerFor(t,s);srv:=httptest.NewServer(h)
     for _,i:=range []int{0,n/2,n-1}{
      r:=doSignedRequest(t,srv.Client(),srv.URL,signer,"GET",fmt.Sprintf("/b/item-%02d",i),nil,map[string]string{"Range":"bytes=4089-8184"})
      got,e:=io.ReadAll(r.Body);r.Body.Close();mustOK(t,e)
      if r.StatusCode!=206||!bytes.Equal(got,payload(i)[4089:8185]){t.Fatal("signed content changed",i)}
     }
     srv.Close();mustOK(t,s.Close());mustOK(t,os.RemoveAll(dst))
     t.Logf("packs=%d pair=%d variant=%d cpu=%d alloc=%d moved=%d signed=3",len(ids),pair,mode,cpu,b.TotalAlloc-a.TotalAlloc,r.BytesMoved)
    }
   }
  })
 }
}

func ma1188Pack(t *testing.T,dir string,rows,size int,compress bool)(string,[]packEntry){
 f,e:=os.CreateTemp(dir,"case-*.tmp");mustOK(t,e)
 b:=&packBuilder{f:f,path:f.Name(),w:newPackWriter(f),entries:make([]packEntry,0,rows),off:packHeaderSize,v2:true}
 var hdr [packHeaderSize]byte;putPackHeaderV(hdr[:],true);b.w.Write(hdr[:])
 c:=newBlockCompressor(compress,0)
 for j:=0;j<rows;j++{
  n:=size
  if n>4096{n=n-((rows-j-1)%7)*(n/12)}
  var raw []byte
  if !compress{raw=genRandomBytes(int64(118800+j),n)}else{
   var z bytes.Buffer
   for z.Len()<n{fmt.Fprintf(&z,"fixture=%d cursor=%d event=write complete segment size=%d\n",j,z.Len(),n)}
   raw=z.Bytes()[:n]
  }
  data,codec:=c.encode(raw)
  b.addEncoded(sha256.Sum256(raw),n,data,codec)
 }
 path,entries,e:=b.Finish();mustOK(t,e)
 info,_,e:=statPackFile(path);mustOK(t,e)
 final:=dir+"/"+info.id+packFileSuffix;mustOK(t,os.Rename(path,final))
 return final,entries
}
func TestMA1188VerifySizingRecords(t *testing.T){
 for _,tc:=range []struct{name string;rows,size int;comp bool}{
  {"tiny-raw",256,1024,false},{"wide-raw",96,256<<10,false},
  {"tiny-deflate",256,1024,true},{"wide-deflate",96,256<<10,true},
 }{
  t.Run(tc.name,func(t *testing.T){
   path,want:=ma1188Pack(t,t.TempDir(),tc.rows,tc.size,tc.comp)
   var id string
   for pair,seq:=range [][3]int64{{0,1,2},{1,2,0},{2,0,1},{0,2,1}}{
    for _,mode:=range seq{
     ma1188Mode.Store(mode);runtime.GC()
     var a,b runtime.MemStats;runtime.ReadMemStats(&a);start:=ma1178CPU()
     for n:=0;n<3;n++{
      info,entries,e:=verifyPackFile(path);mustOK(t,e)
      if id==""{id=info.id}
      if info.id!=id||!slices.Equal(want,entries){t.Fatal("verified physical records changed",tc.name,mode)}
     }
     cpu:=ma1178CPU()-start;runtime.ReadMemStats(&b)
     seen:=0
     _,_,e:=verifyPackFileWhile(path,func(entry packEntry,payload,wire []byte)bool{
       if entry.sha!=sha256.Sum256(payload)||int(entry.stored)!=len(wire){t.Fatal("callback record changed")}
       seen++;return seen<7
     })
     if seen!=7||e!=errPackNeedsRewrite{t.Fatal("callback early return changed",seen,e)}
     t.Logf("family=%s pair=%d variant=%d cpu=%d alloc=%d",tc.name,pair,mode,cpu,b.TotalAlloc-a.TotalAlloc)
    }
   }
  })
 }
}
