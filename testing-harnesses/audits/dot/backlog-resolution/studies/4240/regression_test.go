package main
import("bytes";"crypto/sha256";"encoding/json";"fmt";"io";"os";"path/filepath";"sort";"strconv";"testing";"time")
func TestBacklogNativeLAZHistoryCuts4240(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type fixture struct{Source,File,Variant,WireSHA string;WireBytes int;ChunkSpans [][2]int;LayerSpans [][]json.RawMessage}
 var files []fixture;b,e:=os.ReadFile("/tmp/zs-resume/studies/4239/out/result.json");must(e);must(json.Unmarshal(b,&files));if len(files)!=35{t.Fatal("inventory")}
 type span struct{name string;start,end int;sha string}
 parse:=func(f fixture)[]span{var out []span;for _,x:=range f.LayerSpans{if len(x)!=4{t.Fatal("layer receipt")};var q span;must(json.Unmarshal(x[0],&q.name));must(json.Unmarshal(x[1],&q.start));must(json.Unmarshal(x[2],&q.end));must(json.Unmarshal(x[3],&q.sha));out=append(out,q)};return out}
 groups:=map[string][]fixture{};var names []string
 for _,f:=range files{if len(groups[f.Source])==0{names=append(names,f.Source)};groups[f.Source]=append(groups[f.Source],f)}
 for _,name:=range names{for _,mode:=range []string{"ordinary","chunk","layer16k","all-layer"}{t.Run(name+"/"+mode,func(t *testing.T){
  dir:=t.TempDir();s,e:=OpenStore(dir);must(e);var roots []*FileTreeRoot;src:=groups[name]
  type input struct{f fixture;raw []byte;spans []span}
  var inputs []input
  for _,f:=range src{
   raw,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4239_INPUT"),f.File));must(e);if len(raw)!=f.WireBytes||fmt.Sprintf("%x",sha256.Sum256(raw))!=f.WireSHA{t.Fatal("source")}
   spans:=parse(f);at:=0;for _,q:=range spans{if q.start!=at||q.end<q.start||q.end>len(raw)||fmt.Sprintf("%x",sha256.Sum256(raw[q.start:q.end]))!=q.sha{t.Fatal("physical proof")};at=q.end};if at!=len(raw){t.Fatal("coverage")}
   inputs=append(inputs,input{f,raw,spans});var w *FileTree
   if len(roots)==0{w,e=s.fileTreeNew()}else{last:=roots[len(roots)-1];w,e=s.FileTreeOpen(last.Tree,last.Gen)};must(e)
   op:=FileTreeOp{Op:"put",Path:"/cloud.laz"}
   if mode=="ordinary"{op.Data=raw}else{
    cuts:=[]int{len(raw)}
    for _,c:=range f.ChunkSpans{cuts=append(cuts,c[0],c[1])}
    for _,q:=range spans{if mode=="all-layer"||mode=="layer16k"&&q.end-q.start>=16<<10{cuts=append(cuts,q.start,q.end)}}
    sort.Ints(cuts);at:=0;batch:=s.newCASBatch()
    for _,end:=range cuts{if end<at||end>len(raw){t.Fatal("cut")};for at<end{n:=findCDCBoundary(raw[at:end]);if n<=0||n>end-at||n>cdcMaxChunkSize{t.Fatal("native boundary")};h,e:=batch.Add(raw[at:at+n]);must(e);op.Chunks=append(op.Chunks,FileTreePiece{SHA256:fmt.Sprintf("%x",h),Length:int64(n)});at+=n}}
    if at!=len(raw){t.Fatal("coverage")};must(batch.Flush());batch.Abort()
   }
   before:=time.Now();must(w.Apply(&op));r,e:=w.Commit();must(e);must(w.Close());roots=append(roots,r);s.sealSegments()
   u,e:=s.Usage(UsageOptions{});must(e);if !u.Complete{t.Fatal("usage")}
   t.Logf("actual generation %s %s %s generation=%d source=%d allocated=%d publishNS=%d",name,mode,f.Variant,r.Gen,len(raw),u.Allocated,time.Since(before).Nanoseconds())
  }
  readback:=func(s *Store,collect bool)(int64,int64,int64,int64){var refs,selected,readNS,wholeNS int64
   for i,r:=range roots{in:=inputs[i];rd,e:=s.FileTreeOpenReader(r.Tree,r.Gen);must(e);if rd.root.Commitment()!=r.Commitment(){t.Fatal("root")}
    f,e:=rd.Open("/cloud.laz");must(e);h:=sha256.New();start:=time.Now();n,e:=io.Copy(h,io.NewSectionReader(f,0,f.Info.Size));must(e);wholeNS+=time.Since(start).Nanoseconds()
    if n!=int64(len(in.raw))||fmt.Sprintf("%x",h.Sum(nil))!=in.f.WireSHA{t.Fatal("whole history",in.f.Variant)}
    for _,q:=range in.spans{if q.name!="core"&&q.name!="Z"&&q.name!="classification"&&q.name!="seed_and_lengths"{continue};b:=make([]byte,q.end-q.start);start:=time.Now();n,e:=f.ReadAt(b,int64(q.start));readNS+=time.Since(start).Nanoseconds();if n!=len(b)||e!=nil&&e!=io.EOF||!bytes.Equal(b,in.raw[q.start:q.end]){t.Fatal("selected physical layer")};selected+=int64(n)}
    if collect{ext,e:=rd.st.view.extents(f.Info.Ino,0,f.Info.Size);must(e);for _,x:=range ext{x.chunks(func([32]byte,int64){refs++})}}
    must(rd.Close())
   };return refs,selected,readNS,wholeNS
  }
  refs,selected,_,_:=readback(s,true)
  before,e:=s.Usage(UsageOptions{});must(e);check,e:=s.reachabilityScan(false,nil);must(e);if !check.OK(){t.Fatal(check.Issues)}
  opt:=defaultCompactOptions();opt.PackSmall=true;opt.Compress=false;opt.MinBytes=0;opt.TargetBytes=4<<20;_,e=s.compactLive(check.liveSet(),opt);must(e);s.sealSegments()
  rawUsage,e:=s.Usage(UsageOptions{});must(e);check,e=s.reachabilityScan(false,nil);must(e);if !check.OK(){t.Fatal(check.Issues)}
  _,e=s.repack(&check,repackOptions{TargetBytes:4<<20,MaxLivePercent:100,Compress:true,Recompress:true,Layout:layoutLocality});must(e)
  u,e:=s.Usage(UsageOptions{});must(e);if !u.Complete||!rawUsage.Complete||u.Changed!=0{t.Fatal("usage")}
  deep,e:=s.Verify(true);must(e);if !deep.OK(){t.Fatal(deep.Issues)};must(s.Close());s,e=OpenStore(dir);must(e);defer s.Close()
  r2,p2,readNS,wholeNS:=readback(s,true);if selected!=p2||refs!=r2{t.Fatal("reopen proof")}
  t.Logf("actual summary %s %s roots=%s references=%d allocatedInitial=%d allocatedRaw=%d allocatedCompressed=%d selectedExact=%d selectedNS=%d wholeNS=%d",name,mode,strconv.Itoa(len(roots)),refs,before.Allocated,rawUsage.Allocated,u.Allocated,p2,readNS,wholeNS)
 })}}
}
