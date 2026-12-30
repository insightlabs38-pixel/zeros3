package main
import("bytes";"context";"crypto/sha256";"encoding/json";"fmt";"io";"os";"path/filepath";"testing")
type backlog4244Short struct{}
func(backlog4244Short) Write(p []byte)(int,error){return len(p)-1,nil}
func TestBacklogNativeLAZDeclaredCompose4244(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 var files []struct{Output,OutputSHA string;Bytes int64;Points uint64;Chunks int;Inputs []struct{File,WireSHA string}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4243/out/result.json");must(e);must(json.Unmarshal(b,&files));if len(files)!=9{t.Fatal("inventory")}
 s,e:=OpenStore(t.TempDir());must(e);defer s.Close();w,e:=s.fileTreeNew();must(e)
 type source struct{path string;hash [32]byte;size int64}
 src:=map[string]source{}
 for _,f:=range files{for _,x:=range f.Inputs{if _,ok:=src[x.File];ok{continue};raw,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4239_INPUT"),x.File));must(e);h:=sha256.Sum256(raw);if fmt.Sprintf("%x",h)!=x.WireSHA{t.Fatal("source")}
  p:=fmt.Sprintf("/source-%d",len(src));op:=FileTreeOp{Op:"put",Path:p,Data:raw};must(w.Apply(&op));src[x.File]=source{p,h,int64(len(raw))}
 }}
 root,e:=w.Commit();must(e);must(w.Close())
 phys:=LASPhysicalLimits{SourceBytes:32<<20,PointRecords:1<<24,PointBytes:65535,VLRs:4096,EVLRs:4096}
 lim:=LAZDeclaredComposeLimits{Sources:16,Chunks:8192,HeaderBytes:1<<20,TableBytes:1<<20,BufferBytes:64<<10,OutputBytes:64<<20}
 var held *LASPhysicalView
 var total int64
 for _,f:=range files{
  var views []*LASPhysicalView;for _,x:=range f.Inputs{p:=src[x.File];v,e:=s.FileTreeOpenLASPhysical(ctx,root.Tree,root.Gen,p.path,root.Commitment(),p.hash,p.size,phys);must(e);views=append(views,v)}
  expected,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4243_INPUT"),f.Output));must(e)
  if int64(len(expected))!=f.Bytes||fmt.Sprintf("%x",sha256.Sum256(expected))!=f.OutputSHA{t.Fatal("external result")}
  var out bytes.Buffer;r,e:=ComposeDeclaredLAZ(ctx,views,lim,&out);must(e);if r.SourceCount!=len(views)||r.Points!=f.Points||r.Chunks!=f.Chunks||r.Size!=f.Bytes||fmt.Sprintf("%x",r.SHA)!=f.OutputSHA||!bytes.Equal(out.Bytes(),expected){t.Fatal("exact composition",f.Output)}
  noWrite:=func(bad LAZDeclaredComposeLimits){t.Helper();var dst bytes.Buffer;if r,e:=ComposeDeclaredLAZ(ctx,views,bad,&dst);e==nil||r!=(LAZDeclaredComposeReceipt{})||dst.Len()!=0{t.Fatal("partial on preflight")}}
  bad:=lim;bad.OutputBytes=f.Bytes-1;noWrite(bad);bad=lim;bad.Chunks=f.Chunks-1;noWrite(bad);bad=lim;bad.TableBytes=8;noWrite(bad);bad=lim;bad.HeaderBytes=383;noWrite(bad)
  if r,e:=ComposeDeclaredLAZ(ctx,views,lim,backlog4244Short{});e!=io.ErrShortWrite||r!=(LAZDeclaredComposeReceipt{}){t.Fatal("write failure",e)}
  cx,stop:=context.WithCancel(ctx);stop();var dst bytes.Buffer;if r,e:=ComposeDeclaredLAZ(cx,views,lim,&dst);e==nil||r!=(LAZDeclaredComposeReceipt{})||dst.Len()!=0{t.Fatal("cancel")}
  if held!=nil{q,_:=held.Layout();p,_:=views[0].Layout();if q.PointBytes!=p.PointBytes{var b bytes.Buffer;if r,e:=ComposeDeclaredLAZ(ctx,[]*LASPhysicalView{held,views[0]},lim,&b);e==nil||r!=(LAZDeclaredComposeReceipt{})||b.Len()!=0{t.Fatal("incompatible schema")}}}else{held=views[0]}
  for _,v:=range views{if v!=held{must(v.Close())}}
  total+=r.Size
 }
 if held!=nil{must(held.Close());var b bytes.Buffer;if _,e:=ComposeDeclaredLAZ(ctx,[]*LASPhysicalView{held},lim,&b);e==nil||b.Len()!=0{t.Fatal("closed source")}}
 t.Logf("exact whole-source composition %d files %d wire bytes",len(files),total)
}
