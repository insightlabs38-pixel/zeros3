package main
import("context";"crypto/sha256";"encoding/json";"encoding/binary";"fmt";"os";"path/filepath";"testing")
func TestBacklogNativeLASExtraFields4234(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type descriptor struct{Index,Offset,Width,ElementWidth,Count,Type,Options int;Kind,RawSHA,SelectedSHA string;SelectedBytes int}
 var files []struct{File,SourceSHA string;Derived bool;BaseWidth,ExtraWidth int;PointCount uint64;Descriptors []descriptor}
 var selections []struct{File,SourceSHA string;Derived bool;Ordinals []uint64}
 var producer []struct{File,WireSHA string;Rows uint64;Fields []struct{Name,DescriptorSHA,WireSHA string;Type,Options,Width int}}
 load:=func(p string,v any){t.Helper();b,e:=os.ReadFile(p);must(e);must(json.Unmarshal(b,v))}
 load("/tmp/zs-resume/studies/4232/out/result.json",&files);load("/tmp/zs-resume/studies/4230/out/result.json",&selections);load("/tmp/zs-resume/studies/4233/out/result.json",&producer)
 if len(files)!=5||len(producer)!=2{t.Fatal("inventory")}
 s,e:=OpenStore(t.TempDir());must(e);defer s.Close();w,e:=s.fileTreeNew();must(e)
 type testCase struct{path,source string;size int64;hash [32]byte;ords []uint64;desc []descriptor;base int}
 var cases []testCase
 add:=func(dir,file,hash string,ords []uint64,ds []descriptor,base int){
  raw,e:=os.ReadFile(filepath.Join(dir,file));must(e);h:=sha256.Sum256(raw);if fmt.Sprintf("%x",h)!=hash{t.Fatal("source",file)}
  p:=fmt.Sprintf("/source-%d",len(cases));op:=FileTreeOp{Op:"put",Path:p,Data:raw};must(w.Apply(&op));cases=append(cases,testCase{p,file,int64(len(raw)),h,ords,ds,base})
 }
 for _,f:=range files{
  dir:=os.Getenv("ZS4215_INPUT");if f.Derived{dir=os.Getenv("ZS4216_INPUT")}
  var ords []uint64;for _,q:=range selections{if q.File==f.File&&q.Derived==f.Derived&&q.SourceSHA==f.SourceSHA{ords=q.Ordinals;break}}
  add(dir,f.File,f.SourceSHA,ords,f.Descriptors,f.BaseWidth)
 }
 for _,f:=range producer{
  ords:=make([]uint64,f.Rows);for i:=range ords{ords[i]=uint64(i)}
  var ds []descriptor;offset:=0
  widths:=[11]int{0,1,1,2,2,4,4,8,8,4,8}
  for j,x:=range f.Fields{n,ew:=1,x.Width;kind:="scalar";if x.Type==0{n,ew,kind=x.Width,1,"opaque"}else if x.Type>10{n,ew,kind=(x.Type-1)/10+1,widths[(x.Type-1)%10+1],"legacy-array"};ds=append(ds,descriptor{j,offset,x.Width,ew,n,x.Type,x.Options,kind,x.DescriptorSHA,x.WireSHA,int(f.Rows)*x.Width});offset+=x.Width}
  add(os.Getenv("ZS4233_INPUT"),f.File,f.WireSHA,ords,ds,36)
 }
 // Typed descriptor failure does not prevent exact opaque physical recovery.
 raw,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4233_INPUT"),producer[1].File));must(e)
 var payload int
 for off,n:=int(binary.LittleEndian.Uint16(raw[94:])),int(binary.LittleEndian.Uint32(raw[100:]));n>0;n--{
  z:=int(binary.LittleEndian.Uint16(raw[off+20:]));if string(raw[off+2:off+11])=="LASF_Spec"&&binary.LittleEndian.Uint16(raw[off+18:])==4{payload=off+54;break};off+=54+z
 }
 if payload==0{t.Fatal("actual descriptor location")}
 var malformed []testCase
 for i,m:=range [][2]byte{{31,0},{23,0},{0,255},{0,0}}{
  b:=append([]byte(nil),raw...);b[payload+2],b[payload+3]=m[0],m[1];h:=sha256.Sum256(b);path:=fmt.Sprintf("/typed-control-%d",i);op:=FileTreeOp{Op:"put",Path:path,Data:b};must(w.Apply(&op));malformed=append(malformed,testCase{path,"control",int64(len(b)),h,nil,nil,0})
 }
 root,e:=w.Commit();must(e);must(w.Close())
 lim:=LASPhysicalLimits{SourceBytes:64<<20,PointRecords:1<<24,PointBytes:65535,VLRs:4096,EVLRs:4096}
 l:=LASExtraLimits{Descriptors:512,DescriptorBytes:1<<20,Rows:4096,Columns:64,ReadBytes:4<<20,OutputBytes:4<<20}
 for _,f:=range malformed{v,e:=s.FileTreeOpenLASPhysical(ctx,root.Tree,root.Gen,f.path,root.Commitment(),f.hash,f.size,lim);must(e);if _,e:=v.ExtraFields(ctx,l);e==nil{t.Fatal("invalid typed descriptor")};if _,e:=v.ReadPoint(ctx,0);e!=nil{t.Fatal("opaque recovery changed",e)};must(v.Close())}
 total,bytes:=0,0
 for _,f:=range cases{
  v,e:=s.FileTreeOpenLASPhysical(ctx,root.Tree,root.Gen,f.path,root.Commitment(),f.hash,f.size,lim);must(e);fields,e:=v.ExtraFields(ctx,l);must(e);if len(fields)!=len(f.desc){t.Fatal(f.source,"field count")}
  q:=make([]int,len(fields));for i,d:=range fields{x:=f.desc[i];q[i]=i;if d.DescriptorIndex!=x.Index||d.Offset!=f.base+x.Offset||d.Width!=x.Width||d.Kind!=x.Kind||int(d.Type)!=x.Type||int(d.Options)!=x.Options{t.Fatal(f.source,d,x)}
   if x.Index>=0&&(d.Elements!=x.Count||d.ElementWidth!=x.ElementWidth||fmt.Sprintf("%x",sha256.Sum256(d.Descriptor[:]))!=x.RawSHA){t.Fatal("descriptor identity",f.source,i)}
  }
  cols,e:=v.ProjectExtraPoints(ctx,f.ords,q,l);must(e);for i,c:=range cols{x:=f.desc[i];if c.Field!=fields[i]||len(c.Data)!=x.SelectedBytes||fmt.Sprintf("%x",sha256.Sum256(c.Data))!=x.SelectedSHA{t.Fatal("column bytes",f.source,i)};total++;bytes+=len(c.Data)}
  if len(f.ords)>0{a,b:=f.ords[len(f.ords)-1],f.ords[0];cols,e:=v.ProjectExtraPoints(ctx,[]uint64{a,b,a},[]int{0,0},l);must(e);d:=fields[0];for i,o:=range []uint64{a,b,a}{p,e:=v.ReadPoint(ctx,o);must(e);for _,c:=range cols{if string(c.Data[i*d.Width:(i+1)*d.Width])!=string(p[d.Offset:d.Offset+d.Width]){t.Fatal("order")}}}}
  bad:=l;bad.Descriptors=0;if _,e:=v.ExtraFields(ctx,bad);e==nil{t.Fatal("descriptor cap")};bad=l;bad.OutputBytes=0;if c,e:=v.ProjectExtraPoints(ctx,f.ords,q,bad);e==nil||c!=nil{t.Fatal("output cap")}
  if c,e:=v.ProjectExtraPoints(ctx,nil,[]int{len(fields)},l);e==nil||c!=nil{t.Fatal("unknown ordinal")}
  must(v.Close());if _,e:=v.ExtraFields(ctx,l);e==nil{t.Fatal("closed")}
 }
 t.Logf("actual/derived extra fields %d projected bytes %d",total,bytes)
}
