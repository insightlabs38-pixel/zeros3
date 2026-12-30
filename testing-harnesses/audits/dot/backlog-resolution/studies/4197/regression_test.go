package main
import("bytes";"compress/gzip";"context";"crypto/sha256";"encoding/json";"fmt";"io";"os";"path/filepath";"strings";"testing";"time")
func TestBacklogNativeFASTQRecordProjection4197(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 l:=FASTQFileLimits{SourceBytes:64<<20,ManifestBytes:4<<20,TotalWireBytes:64<<20,RecordBytes:4<<20,TargetBlockBytes:256<<10,Blocks:4096,Records:1<<20,Block:FASTQBlockLimits{RawBytes:4<<20,WireBytes:8<<20,WorkBytes:16<<20,Records:4096,Runs:1<<18,LineBytes:2<<20}}
 var rows []struct{Name,WireSHA,RawSHA string;RawBytes int64;Records int;Samples []struct{Ordinal int;Offset int64;Size int;SHA string}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4196/out/result.json");must(e);must(json.Unmarshal(b,&rows));if len(rows)!=10{t.Fatal("actual inventory")}
 total,selected,checkpoints:=0,0,0
 for _,f:=range rows{t.Run(f.Name,func(t *testing.T){
  dir:=os.Getenv("ZS4143_INPUT");if strings.HasPrefix(f.Name,"chicken-")||strings.HasPrefix(f.Name,"insect-"){dir=os.Getenv("ZS4144_INPUT")}
  wire,e:=os.ReadFile(filepath.Join(dir,f.Name));must(e);if fmt.Sprintf("%x",sha256.Sum256(wire))!=f.WireSHA{t.Fatal("source")}
  raw:=wire;if strings.HasSuffix(f.Name,".gz"){gz,e:=gzip.NewReader(bytes.NewReader(wire));must(e);raw,e=io.ReadAll(gz);must(e);must(gz.Close())}
  h:=sha256.Sum256(raw);if fmt.Sprintf("%x",h)!=f.RawSHA||int64(len(raw))!=f.RawBytes{t.Fatal("raw identity")}
  s,e:=OpenStore(t.TempDir());must(e);defer s.Close();r,e:=s.FileTreeImportExactFASTQ(ctx,bytes.NewReader(raw),int64(len(raw)),h,l);must(e)
  start:=time.Now();v,e:=s.FileTreeOpenFASTQRecordFile(ctx,r.Root.Tree,r.Root.Gen,r.ManifestPath,r.Root.Commitment(),r.ManifestSHA,h,r.SourceSize,l);must(e);openNS:=time.Since(start).Nanoseconds()
  if v.Records()!=f.Records||r.Records!=f.Records{t.Fatal("record count",v.Records(),f.Records)}
  n:=0;for _,q:=range v.view.recordBlocks{n+=len(q.checkpoints)};checkpoints+=n;total+=v.Records()
  for _,q:=range f.Samples{v0,e:=v.ReadRecord(ctx,q.Ordinal);must(e);if v0.SourceOffset!=q.Offset||len(v0.Bytes)!=q.Size||fmt.Sprintf("%x",sha256.Sum256(v0.Bytes))!=q.SHA||!bytes.Equal(v0.Bytes,raw[q.Offset:q.Offset+int64(q.Size)]){t.Fatal("exact record",q.Ordinal)};selected++}
  // Check every verified block transition and ensure ordinal is source order.
  for i:=0;i+1<len(v.view.recordBlocks);i++{k:=v.view.recordBlocks[i].end-1;a,e:=v.ReadRecord(ctx,k);must(e);b,e:=v.ReadRecord(ctx,k+1);must(e);if a.SourceOffset+int64(len(a.Bytes))!=b.SourceOffset||b.SourceOffset!=v.view.blocks[i+1].info.Offset{t.Fatal("block transition",i)}}
  if _,e:=v.ReadRecord(ctx,v.Records());e==nil{t.Fatal("ordinal")}
  must(v.Close());if _,e:=v.ReadRecord(ctx,0);e==nil{t.Fatal("closed")}
  t.Logf("actual records=%d blocks=%d checkpoints=%d selected=%d openNS=%d",f.Records,r.Blocks,n,len(f.Samples),openNS)
 })}
 if total!=327121||selected!=800{t.Fatal("actual inventory",total,selected)}
 // An independently proved raw-only block may contain arbitrary data.
 // Existing byte view must still work; record view may not invent records.
 s,e:=OpenStore(t.TempDir());must(e);defer s.Close();w,e:=s.fileTreeNew();must(e)
 raw:=[]byte("opaque\x00notFASTQ");h:=sha256.Sum256(raw);x,e:=EncodeExactFASTQBlock(ctx,raw,l.Block);must(e);wh:=sha256.Sum256(x);bp:=fmt.Sprintf("/fastq-block-%x",wh)
 op:=FileTreeOp{Op:"put",Path:bp,Data:x};must(w.Apply(&op))
 m:=FASTQFileManifest{Version:1,Size:int64(len(raw)),SHA:h,Blocks:[]FASTQFileBlock{{Path:bp,Offset:0,Size:int64(len(raw)),WireSize:int64(len(x)),SourceSHA:h,WireSHA:wh}}}
 p,e:=json.Marshal(m);must(e);op=FileTreeOp{Op:"put",Path:"/manifest",Data:p};must(w.Apply(&op));root,e:=w.Commit();must(e);must(w.Close());mh:=sha256.Sum256(p)
 v,e:=s.FileTreeOpenFASTQFile(ctx,root.Tree,root.Gen,"/manifest",root.Commitment(),mh,h,int64(len(raw)),l);must(e);d:=make([]byte,len(raw));_,e=v.ReadAt(d,0);must(e);if !bytes.Equal(d,raw){t.Fatal("raw fallback")};must(v.Close())
 if r,e:=s.FileTreeOpenFASTQRecordFile(ctx,root.Tree,root.Gen,"/manifest",root.Commitment(),mh,h,int64(len(raw)),l);e==nil{r.Close();t.Fatal("opaque interpreted as record")}
 t.Logf("actual total records=%d selected=%d checkpoints=%d",total,selected,checkpoints)
}
