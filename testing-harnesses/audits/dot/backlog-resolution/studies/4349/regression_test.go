package main
import("bytes";"crypto/sha256";"encoding/json";"fmt";"io";"math/rand";"os";"path/filepath";"testing";"time";"sort")
func TestBacklogNativeFITSTESSBatch4349(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type column struct{Offset,Width int}
 type fixture struct{File,SHA string;Size,Rows,RowBytes,DataOffset int;Columns []column}
 var files []fixture;b,e:=os.ReadFile("/tmp/zs-resume/studies/4252/out/result.json");must(e);must(json.Unmarshal(b,&files));if len(files)!=3{t.Fatal("inventory")}
 singles:=make([][]int,20);for i:=range singles{singles[i]=[]int{i}}
 families:=[][]int{{0,2,7,8,9},{1,3,4,5,6},{10,11,12,13,14,15,16,17,18,19}}
 type mode struct{name string;group int;fields [][]int}
 modes:=[]mode{{"ordinary",0,nil},{"column-stream",0,singles},{"column4096",4096,singles},{"family512",512,families}}
 type layout struct{f fixture;raw []byte;names []string;group int;streamFor,columnBefore,streamWidth []int}
 for _,mode:=range modes{t.Run(mode.name,func(t *testing.T){
  dir:=t.TempDir();s,e:=OpenStore(dir);must(e);w,e:=s.fileTreeNew();must(e);var layouts []layout
  for i,f:=range files{
   raw,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4252_INPUT"),f.File));must(e);if len(raw)!=f.Size||fmt.Sprintf("%x",sha256.Sum256(raw))!=f.SHA{t.Fatal("source")}
   q:=layout{f:f,raw:raw,group:mode.group};if q.group==0{q.group=f.Rows}
   if mode.name=="ordinary"{name:=fmt.Sprintf("/f-%d",i);op:=FileTreeOp{Op:"put",Path:name,Data:raw};must(w.Apply(&op));q.names=[]string{name}}else{
    q.streamFor=make([]int,20);q.columnBefore=make([]int,20);q.streamWidth=make([]int,len(mode.fields))
    for j,fs:=range mode.fields{for _,k:=range fs{q.streamFor[k]=j;q.columnBefore[k]=q.streamWidth[j];q.streamWidth[j]+=f.Columns[k].Width}}
    table:=raw[f.DataOffset:f.DataOffset+f.Rows*f.RowBytes]
    for j,fields:=range mode.fields{
     name:=fmt.Sprintf("/f-%d-stream-%d",i,j);q.names=append(q.names,name);op:=FileTreeOp{Op:"put",Path:name};batch:=s.newCASBatch()
     for a:=0;a<f.Rows;a+=q.group{
      n:=min(q.group,f.Rows-a);buf:=make([]byte,0,n*q.streamWidth[j])
      for _,k:=range fields{c:=f.Columns[k];for r:=a;r<a+n;r++{buf=append(buf,table[r*f.RowBytes+c.Offset:r*f.RowBytes+c.Offset+c.Width]...)}}
      for len(buf)>0{n:=findCDCBoundary(buf);if n<=0||n>len(buf)||n>cdcMaxChunkSize{t.Fatal("cut")};h,e:=batch.Add(buf[:n]);must(e);op.Chunks=append(op.Chunks,FileTreePiece{SHA256:fmt.Sprintf("%x",h),Length:int64(n)});buf=buf[n:]}
     }
     must(batch.Flush());batch.Abort();must(w.Apply(&op))
    }
    for j,b:=range [][]byte{raw[:f.DataOffset],raw[f.DataOffset+f.Rows*f.RowBytes:]}{name:=fmt.Sprintf("/f-%d-edge-%d",i,j);q.names=append(q.names,name);op:=FileTreeOp{Op:"put",Path:name,Data:b};must(w.Apply(&op))}
   }
   layouts=append(layouts,q)
  }
  rr,e:=w.Commit();must(e);must(w.Close());s.sealSegments();initial,e:=s.Usage(UsageOptions{});must(e)
  check,e:=s.reachabilityScan(false,nil);must(e);if !check.OK(){t.Fatal(check.Issues)}
  opt:=defaultCompactOptions();opt.PackSmall=true;opt.Compress=false;opt.MinBytes=0;opt.TargetBytes=4<<20;_,e=s.compactLive(check.liveSet(),opt);must(e);s.sealSegments()
  rawUsage,e:=s.Usage(UsageOptions{});must(e);check,e=s.reachabilityScan(false,nil);must(e);if !check.OK(){t.Fatal(check.Issues)}
  _,e=s.repack(&check,repackOptions{TargetBytes:4<<20,MaxLivePercent:100,Compress:true,Recompress:true,Layout:layoutLocality});must(e)
  packed,e:=s.Usage(UsageOptions{});must(e);if !initial.Complete||!rawUsage.Complete||!packed.Complete||packed.Changed!=0{t.Fatal("usage")}
  deep,e:=s.Verify(true);must(e);if !deep.OK(){t.Fatal(deep.Issues)};must(s.Close());s,e=OpenStore(dir);must(e);defer s.Close()
  rd,e:=s.FileTreeOpenReader(rr.Tree,rr.Gen);must(e);defer rd.Close();var allRefs int64
  for _,q:=range layouts{
   f:=q.f;var opened []*FileTreeFileReader
   for _,name:=range q.names{r,e:=rd.Open(name);must(e);opened=append(opened,r);ext,e:=rd.st.view.extents(r.Info.Ino,0,r.Info.Size);must(e);for _,x:=range ext{x.chunks(func([32]byte,int64){allRefs++})}}
   read:=func(j int,off int64,len int)[]byte{b:=make([]byte,len);n,e:=opened[j].ReadAt(b,off);if n!=len||e!=nil&&e!=io.EOF{t.Fatal("exact range",j,off,len,n,e)};return b}
   // Full on-wire reconstruction and original byte SHA after packing.
   h:=sha256.New();if mode.name=="ordinary"{n,e:=io.Copy(h,io.NewSectionReader(opened[0],0,opened[0].Info.Size));must(e);if n!=int64(len(q.raw)){t.Fatal("full size")}}else{
    h.Write(read(len(mode.fields),0,f.DataOffset))
    for a:=0;a<f.Rows;a+=q.group{n:=min(q.group,f.Rows-a);frame:=make([]byte,n*f.RowBytes)
     for j,fs:=range mode.fields{buf:=read(j,int64(a*q.streamWidth[j]),n*q.streamWidth[j]);pos:=0;for _,k:=range fs{c:=f.Columns[k];for r:=0;r<n;r++{copy(frame[r*f.RowBytes+c.Offset:],buf[pos:pos+c.Width]);pos+=c.Width}};if pos!=len(buf){t.Fatal("stream geometry")}}
     h.Write(frame)
    }
    h.Write(read(len(mode.fields)+1,0,len(q.raw)-f.DataOffset-f.Rows*f.RowBytes))
   }
   if fmt.Sprintf("%x",h.Sum(nil))!=f.SHA{t.Fatal("full original reconstruction",f.File,mode.name)}
   // Native selected row/field range reads, same caller geometry. Query
   // chunk-ID coverage is a separate geometry pass, not measured I/O.
   rng:=rand.New(rand.NewSource(4255));for _,test:=range []struct{name string;count int;random bool}{{"tiny",32,false},{"window",256,false},{"large",4096,false},{"random",64,true}}{
    ord:=make([]int,test.count);if test.random{for i:=range ord{ord[i]=rng.Intn(f.Rows)}}else{at:=(f.Rows-test.count)/2;for j:=range ord{ord[j]=at+j}}
    type r struct{stream,start,bytes,original int}
    var ranges []r;for _,row:=range ord{for _,k:=range []int{0,7,9}{c:=f.Columns[k];j,off:=0,f.DataOffset+row*f.RowBytes+c.Offset
     if mode.name!="ordinary"{j=q.streamFor[k];a:=row/q.group*q.group;n:=min(q.group,f.Rows-a);off=a*q.streamWidth[j]+q.columnBefore[k]*n+(row-a)*c.Width}
     ranges=append(ranges,r{j,off,c.Width,f.DataOffset+row*f.RowBytes+c.Offset})
    }}
    // Exact grouped physical ranges, stable scatter into caller order.
    type span struct{stream,start,end int;members []int}
    var expected []byte;for _,x:=range ranges{expected=append(expected,q.raw[x.original:x.original+x.bytes]...)}
    for _,gap:=range []int{-1,0,32,128,512}{
     order:=make([]int,len(ranges));for i:=range order{order[i]=i}
     if gap>=0{sort.SliceStable(order,func(a,b int)bool{x,y:=ranges[order[a]],ranges[order[b]];if x.stream!=y.stream{return x.stream<y.stream};if x.start!=y.start{return x.start<y.start};return order[a]<order[b]})}
     var spans []span
     for _,i:=range order{x:=ranges[i];if gap>=0&&len(spans)>0{last:=&spans[len(spans)-1];end:=max(last.end,x.start+x.bytes);if last.stream==x.stream&&x.start-last.end<=gap&&end-last.start<=65536{last.end=end;last.members=append(last.members,i);continue}}
      spans=append(spans,span{x.stream,x.start,x.start+x.bytes,[]int{i}})
     }
     output:=make([][]byte,len(ranges));fetched,peak:=0,0;start:=time.Now()
     for _,g:=range spans{b:=read(g.stream,int64(g.start),g.end-g.start);fetched+=len(b);peak=max(peak,len(b));for _,i:=range g.members{x:=ranges[i];output[i]=b[x.start-g.start:x.start-g.start+x.bytes]}}
     got:=bytes.Join(output,nil);elapsed:=time.Since(start).Nanoseconds();if !bytes.Equal(got,expected){t.Fatal("exact ordered native batch",mode.name,f.File,test.name,gap)}
     t.Logf("actual grouped mode=%s source=%s query=%s gap=%d calls=%d selected=%d fetched=%d peak=%d outputSHA=%x elapsedNS=%d",mode.name,f.File,test.name,gap,len(spans),len(got),fetched,peak,sha256.Sum256(got),elapsed)
    }
   }
  }
  t.Logf("actual native layout %s refs=%d allocatedInitial=%d allocatedRawPacked=%d allocatedCompressed=%d",mode.name,allRefs,initial.Allocated,rawUsage.Allocated,packed.Allocated)
 })}
}
