package main
import("bytes";"crypto/sha256";"encoding/binary";"encoding/json";"fmt";"io";"os";"path/filepath";"testing";"time")
func TestBacklogNativeLAZRootComposition4245(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type input struct{File,WireSHA string}
 type fixture struct{Output,OutputSHA string;Bytes,HeaderBytes,TableBytes,PreservedChunkBytes int64;Inputs []input}
 var files []fixture;b,e:=os.ReadFile("/tmp/zs-resume/studies/4243/out/result.json");must(e);must(json.Unmarshal(b,&files));if len(files)!=9{t.Fatal("inventory")}
 type source struct{path string;first,size int64}
 for _,reuse:=range []bool{false,true}{t.Run(fmt.Sprintf("range-reuse=%t",reuse),func(t *testing.T){
  dir:=t.TempDir();s,e:=OpenStore(dir);must(e);w,e:=s.fileTreeNew();must(e);sources:=map[string]source{}
  for _,f:=range files{for _,x:=range f.Inputs{if _,ok:=sources[x.File];ok{continue}
   raw,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4239_INPUT"),x.File));must(e);if fmt.Sprintf("%x",sha256.Sum256(raw))!=x.WireSHA{t.Fatal("source SHA")}
   p:=fmt.Sprintf("/source-%d",len(sources));op:=FileTreeOp{Op:"put",Path:p,Data:raw};must(w.Apply(&op))
   off:=int64(binary.LittleEndian.Uint32(raw[96:]));first:=off+8;table:=int64(binary.LittleEndian.Uint64(raw[off:]));if first>table||table>int64(len(raw)){t.Fatal("fixture geometry")};sources[x.File]=source{p,first,table-first}
  }}
  root,e:=w.Commit();must(e);must(w.Close());s.sealSegments();base,e:=s.Usage(UsageOptions{});must(e)
  dst,e:=s.fileTreeNew();must(e);var total,named,copied int64
  start:=time.Now()
  for _,f:=range files{
   raw,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4243_INPUT"),f.Output));must(e);if int64(len(raw))!=f.Bytes||fmt.Sprintf("%x",sha256.Sum256(raw))!=f.OutputSHA{t.Fatal("output proof")}
   op:=FileTreeOp{Op:"put",Path:"/"+f.Output}
   if reuse{
    op.Op="compose";op.SHA256=f.OutputSHA;op.Ranges=append(op.Ranges,RootRange{Data:raw[:f.HeaderBytes]})
    var preserved int64
    for _,x:=range f.Inputs{q:=sources[x.File];n:=q.size;op.Ranges=append(op.Ranges,RootRange{From:&ComposeSource{Tree:root.Tree,Generation:root.Gen,Commitment:fmt.Sprintf("%x",root.Commitment()),Path:q.path},Offset:q.first,Length:&n});preserved+=n}
    if preserved!=f.PreservedChunkBytes||preserved+f.HeaderBytes+f.TableBytes!=f.Bytes{t.Fatal("coverage")}
    op.Ranges=append(op.Ranges,RootRange{Data:raw[f.Bytes-f.TableBytes:]})
   }else{op.Data=raw}
   must(dst.Apply(&op));total+=f.Bytes
  }
  if reuse{if dst.from==nil{t.Fatal("root references")};named,copied=dst.from.named,dst.from.copied;if named+copied!=total-5986{t.Fatal("range accounting",named,copied,total)}}
  rr,e:=dst.Commit();must(e);must(dst.Close());elapsed:=time.Since(start).Nanoseconds();s.sealSegments();initial,e:=s.Usage(UsageOptions{});must(e)
  check,e:=s.reachabilityScan(false,nil);must(e);if !check.OK(){t.Fatal(check.Issues)}
  opt:=defaultCompactOptions();opt.PackSmall=true;opt.Compress=false;opt.MinBytes=0;opt.TargetBytes=4<<20;_,e=s.compactLive(check.liveSet(),opt);must(e);s.sealSegments()
  rawUsage,e:=s.Usage(UsageOptions{});must(e);check,e=s.reachabilityScan(false,nil);must(e);if !check.OK(){t.Fatal(check.Issues)}
  _,e=s.repack(&check,repackOptions{TargetBytes:4<<20,MaxLivePercent:100,Compress:true,Recompress:true,Layout:layoutLocality});must(e)
  packed,e:=s.Usage(UsageOptions{});must(e);if !base.Complete||!initial.Complete||!rawUsage.Complete||!packed.Complete||packed.Changed!=0{t.Fatal("usage")}
  deep,e:=s.Verify(true);must(e);if !deep.OK(){t.Fatal(deep.Issues)};must(s.Close());s,e=OpenStore(dir);must(e);defer s.Close()
  rd,e:=s.FileTreeOpenReader(rr.Tree,rr.Gen);must(e);defer rd.Close()
  for _,f:=range files{q,e:=rd.Open("/"+f.Output);must(e);h:=sha256.New();n,e:=io.Copy(h,io.NewSectionReader(q,0,q.Info.Size));must(e);if n!=f.Bytes||fmt.Sprintf("%x",h.Sum(nil))!=f.OutputSHA{t.Fatal("reopened full proof")}
   for _,off:=range []int64{0,f.HeaderBytes,f.Bytes-f.TableBytes}{length:=min(int64(4096),f.Bytes-off);buf:=make([]byte,length);n,e:=q.ReadAt(buf,off);if n!=len(buf)||e!=nil&&e!=io.EOF{t.Fatal("selected")};raw,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4243_INPUT"),f.Output));must(e);if !bytes.Equal(raw[off:off+length],buf){t.Fatal("selected bytes")}}
  }
  t.Logf("actual LAZ root composition reuse=%t sourceBodies=%d outputs=%d outputBytes=%d named=%d copied=%d baseAllocated=%d initialAllocated=%d rawPacked=%d compressedAllocated=%d publishNS=%d",reuse,len(sources),len(files),total,named,copied,base.Allocated,initial.Allocated,rawUsage.Allocated,packed.Allocated,elapsed)
 })}
}
