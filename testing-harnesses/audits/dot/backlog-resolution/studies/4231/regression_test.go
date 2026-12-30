package main
import("context";"crypto/sha256";"encoding/json";"fmt";"os";"path/filepath";"testing")
func TestBacklogNativeLASRawFields4231(t *testing.T){
 ctx:=context.Background(); must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 var files []struct{File,SourceSHA string; Derived bool; Size int64;Format,Width int;Rows uint64;Ordinals []uint64;Fields []struct{Name,Kind,SelectedSHA string;Offset,Width,SelectedBytes int;Mask,Shift uint8}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4230/out/result.json");must(e);must(json.Unmarshal(b,&files));if len(files)!=59{t.Fatal(len(files))}
 s,e:=OpenStore(t.TempDir());must(e);defer s.Close();w,e:=s.fileTreeNew();must(e)
 hashes:=make([][32]byte,len(files));paths:=make([]string,len(files))
 for i,f:=range files{dir:=os.Getenv("ZS4215_INPUT");if f.Derived{dir=os.Getenv("ZS4216_INPUT")};raw,e:=os.ReadFile(filepath.Join(dir,f.File));must(e);hashes[i]=sha256.Sum256(raw);if fmt.Sprintf("%x",hashes[i])!=f.SourceSHA||int64(len(raw))!=f.Size{t.Fatal("source")};paths[i]=fmt.Sprintf("/source-%d",i);op:=FileTreeOp{Op:"put",Path:paths[i],Data:raw};must(w.Apply(&op))}
 root,e:=w.Commit();must(e);must(w.Close())
 l:=LASPhysicalLimits{SourceBytes:64<<20,PointRecords:1<<24,PointBytes:65535,VLRs:4096,EVLRs:4096}
 lim:=LASRawProjectionLimits{Rows:128,Fields:64,ReadBytes:8<<20,OutputBytes:8<<20}
 total:=0;var readBytes,outputBytes int64
 for i,f:=range files{
  v,e:=s.FileTreeOpenLASPhysical(ctx,root.Tree,root.Gen,paths[i],root.Commitment(),hashes[i],f.Size,l);must(e)
  fields,e:=v.RawFields();must(e);if len(fields)!=len(f.Fields){t.Fatal("field count")}
  names:=make([]string,len(fields));for j,d:=range fields{expected:=f.Fields[j];names[j]=d.Name;if d.Name!=expected.Name||d.Kind!=expected.Kind||d.Offset!=expected.Offset||d.Width!=expected.Width||d.Mask!=expected.Mask||d.Shift!=expected.Shift{t.Fatal("field descriptor",f.File,d,expected)}}
  cols,e:=v.ProjectRawPoints(ctx,f.Ordinals,names,lim);must(e)
  for j,c:=range cols{e:=f.Fields[j];if c.Field!=fields[j]||len(c.Data)!=e.SelectedBytes||fmt.Sprintf("%x",sha256.Sum256(c.Data))!=e.SelectedSHA{t.Fatal("column exactness",f.File,e.Name)};total++;outputBytes+=int64(len(c.Data))}
  readBytes+=int64(len(f.Ordinals)*f.Width)
  if len(f.Ordinals)>0{
   a:=f.Ordinals[len(f.Ordinals)-1];b:=f.Ordinals[0]
   c,e:=v.ProjectRawPoints(ctx,[]uint64{a,b,a},[]string{"Z","X","Z"},lim);must(e)
   for j,id:=range []uint64{a,b,a}{row,e:=v.ReadPoint(ctx,id);must(e);for k,off:=range []int{8,0,8}{if string(c[k].Data[j*4:j*4+4])!=string(row[off:off+4]){t.Fatal("caller order")}}}
   for _,bad:=range []LASRawProjectionLimits{{Rows:0,Fields:64,ReadBytes:lim.ReadBytes,OutputBytes:lim.OutputBytes},{Rows:1,Fields:0,ReadBytes:lim.ReadBytes,OutputBytes:lim.OutputBytes},{Rows:1,Fields:64,ReadBytes:int64(f.Width)-1,OutputBytes:lim.OutputBytes},{Rows:1,Fields:64,ReadBytes:lim.ReadBytes,OutputBytes:3}}{if c,e:=v.ProjectRawPoints(ctx,[]uint64{a},[]string{"X"},bad);e==nil||c!=nil{t.Fatal("limit")}}
   if c,e:=v.ProjectRawPoints(ctx,[]uint64{f.Rows},[]string{"X"},lim);e==nil||c!=nil{t.Fatal("ordinal")}
  }
  if c,e:=v.ProjectRawPoints(ctx,nil,[]string{"X"},lim);e!=nil||len(c)!=1||len(c[0].Data)!=0{t.Fatal("empty selection",e)}
  if c,e:=v.ProjectRawPoints(ctx,nil,[]string{"unknown"},lim);e==nil||c!=nil{t.Fatal("unknown")}
  cancel,stop:=context.WithCancel(ctx);stop();if c,e:=v.ProjectRawPoints(cancel,nil,[]string{"X"},lim);e==nil||c!=nil{t.Fatal("cancel")}
  must(v.Close());if _,e:=v.RawFields();e==nil{t.Fatal("closed")}
 }
 t.Logf("LAS fields %d source bytes %d output bytes %d",total,readBytes,outputBytes)
}
