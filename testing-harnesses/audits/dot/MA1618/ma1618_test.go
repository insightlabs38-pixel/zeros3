package main
import("bytes";"crypto/sha256";"fmt";"io";"net/http";"net/http/httptest";"os";"path/filepath";"slices";"testing";"time")
func TestMA1618SignedPageReplay(t *testing.T){
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j2")
 f,e:=os.Open(filepath.Join(os.Getenv("MA1618_WORKSPACE"),"ma1510/corpus","ffmpeg-7.1.6.tar.xz"));mustOK(t,e)
 b,e:=io.ReadAll(io.LimitReader(f,16<<20));mustOK(t,e);mustOK(t,f.Close())
 dir:=t.TempDir();opt:=storeResearch{multipartPages:true}
 s,e:=openStoreWithFeatures(dir,true,true,false,false,false,opt);mustOK(t,e)
 mustOK(t,s.CreateBucket("b"));srv,signer:=newTestServerAndSignerFor(t,s);ts:=httptest.NewServer(srv)
 var ids,tags []string
 var ref string
 var rows []chunkRef
 keys:=[]string{"p","q"}
 for _,k:=range keys{
  id,e:=s.CreateMultipartUpload("b",k,"application/octet-stream",nil);mustOK(t,e)
  ids=append(ids,id);tags=append(tags,fb10UploadPartHTTP(t,ts,signer,k,id,1,b,nil))
  parts,e:=s.ListParts("b",k,id);mustOK(t,e)
  if len(parts)!=1||len(parts[0].chunks)<journalPartPageMin||parts[0].pages==""{t.Fatal("part did not use native pages",k)}
  if ref==""{ref,rows=parts[0].pages,slices.Clone(parts[0].chunks)
  }else if ref!=parts[0].pages||!slices.Equal(rows,parts[0].chunks){t.Fatal("duplicate native pages changed")}
 }
 ts.Close();mustOK(t,s.Close())
 s,e=openStoreWithFeatures(dir,true,true,false,false,false,opt);mustOK(t,e);defer s.Close()
 srv,signer=newTestServerAndSignerFor(t,s)
 want:=fmt.Sprintf("%x",sha256.Sum256(b))
 for i,k:=range keys{
  parts,e:=s.ListParts("b",k,ids[i]);mustOK(t,e)
  if len(parts)!=1||parts[0].pages!=ref||!slices.Equal(parts[0].chunks,rows){t.Fatal("page roster after restart changed")}
  _,m,e:=s.CompleteMultipartUpload("b",k,ids[i],[]completedPart{{1,tags[i]}});mustOK(t,e)
  if m.ObjectSHA256!=want||m.TotalLength!=int64(len(b)){t.Fatal("completion after page replay changed")}
  for _,offset:=range []int{0,1<<20,len(b)-4096}{
   path:="/b/"+k;q:=httptest.NewRequest(http.MethodGet,path,nil)
   q.Header.Set("Range",fmt.Sprintf("bytes=%d-%d",offset,offset+4095));signTestRequest(t,q,signer,path,"",nil,time.Now(),nil)
   w:=httptest.NewRecorder();srv.ServeHTTP(w,q)
   if w.Code!=http.StatusPartialContent||!bytes.Equal(w.Body.Bytes(),b[offset:offset+4096]){t.Fatal("signed page restore changed",k,offset)}
  }
 }
 t.Logf("MA1618 exact signed=6 roster_rows=%d bytes=%d",len(rows),len(b))
}
func TestMA1618MultipleLeaves(t *testing.T){
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j2")
 s,e:=openStoreWithFeatures(t.TempDir(),true,true,false,false,false,storeResearch{multipartPages:true});mustOK(t,e);defer s.Close()
 want:=make([]chunkRef,2*journalPartPageRows+19)
 for i:=range want{want[i]=chunkRef{SHA256:fmt.Sprintf("%x",sha256.Sum256([]byte(fmt.Sprint(i)))),Length:cdcMinChunkSize}}
 size:=int64(len(want)*cdcMinChunkSize)
 root,e:=s.writeJournalPartPages(want,size);mustOK(t,e)
 again,e:=s.writeJournalPartPages(want,size);mustOK(t,e)
 got,e:=s.multipartPageRefs(root,nil,size);mustOK(t,e)
 if root!=again||!slices.Equal(got,want){t.Fatal("verified leaf order or identity changed")}
}
