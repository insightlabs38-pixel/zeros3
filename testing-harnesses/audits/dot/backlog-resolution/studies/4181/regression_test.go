package main
import("bytes";"context";"crypto/sha256";"encoding/json";"fmt";"os";"path/filepath";"testing";"math/rand";"time")
func TestBacklogNativeFITSBinary4181(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 var mf struct{Tables []struct{File,SourceSHA string;SourceSize int64;HDU int;Columns []struct{Index int;Offset,Size,Repeat,Maximum int64;Code,Element,Form string};Fixed []struct{Row int64;Col int;SHA string;Size int64};Descriptors []struct{Row int64;Col int;Count,Offset,Size int64;SHA string}}}
 p,e:=os.ReadFile("/tmp/zs-resume/studies/4180/out/result.json");must(e);must(json.Unmarshal(p,&mf));if len(mf.Tables)!=32{t.Fatal("actual tables")}
 data:=map[string][]byte{};s,e:=OpenStore(t.TempDir());must(e);defer s.Close();w,e:=s.fileTreeNew();must(e)
 for _,f:=range mf.Tables{if _,ok:=data[f.File];ok{continue};d:=os.Getenv("ZS4178_FIXTURES");if f.File=="q-derived.fits"{d=os.Getenv("ZS4180_FIXTURES")};b,e:=os.ReadFile(filepath.Join(d,f.File));must(e);if int64(len(b))!=f.SourceSize||fmt.Sprintf("%x",sha256.Sum256(b))!=f.SourceSHA{t.Fatal("source",f.File)};data[f.File]=b;op:=FileTreeOp{Op:"put",Path:"/"+f.File,Data:b};must(w.Apply(&op))}
 root,e:=w.Commit();must(e);must(w.Close());l:=FITSPhysicalLimits{SourceBytes:32<<20,HeaderBytes:1<<20,DataBytes:32<<20,ReadBytes:2<<20,HDUs:200,Axes:999}
 rng:=rand.New(rand.NewSource(4181));cols,fixed,descs,selected:=0,0,0,0;start:=time.Now()
 for _,f:=range mf.Tables{b:=data[f.File];v,e:=s.FileTreeOpenFITSPhysical(ctx,root.Tree,root.Gen,"/"+f.File,root.Commitment(),sha256.Sum256(b),f.SourceSize,l);must(e);tbl,e:=v.BinaryTable(ctx,f.HDU,999);must(e)
  if tbl.Columns()!=len(f.Columns){t.Fatal("column count",f.File)}
  for i,q:=range f.Columns{c,e:=tbl.Column(i);must(e);element:=byte(0);if q.Element!=""{element=q.Element[0]};want:=FITSBinaryColumn{Index:q.Index,Offset:q.Offset,Size:q.Size,Repeat:q.Repeat,Maximum:q.Maximum,Code:q.Code[0],Element:element,Form:q.Form};if c!=want{t.Fatal("column geometry",f.File,i,c,want)};cols++}
  for _,q:=range f.Fixed{p,e:=tbl.ReadCell(ctx,q.Row,q.Col);must(e);if int64(len(p))!=q.Size||fmt.Sprintf("%x",sha256.Sum256(p))!=q.SHA{t.Fatal("exact fixed cell",f.File,q)};fixed++}
  for _,q:=range f.Descriptors{d,e:=tbl.Descriptor(ctx,q.Row,q.Col);must(e);if d!=(FITSBinaryDescriptor{q.Count,q.Offset,q.Size}){t.Fatal("descriptor",f.File,q,d)};p,e:=tbl.ReadVariable(ctx,q.Row,q.Col);must(e);if int64(len(p))!=q.Size||fmt.Sprintf("%x",sha256.Sum256(p))!=q.SHA{t.Fatal("exact variable cell",f.File,q)};descs++;if q.Size>0{off:=rng.Int63n(q.Size);n:=min(int64(128),q.Size-off);z,e:=tbl.ReadVariableRange(ctx,q.Row,q.Col,off,n);must(e);if !bytes.Equal(z,p[off:off+n]){t.Fatal("selected variable")};selected++}}
  if tbl.Columns()>0{if _,e:=v.BinaryTable(ctx,f.HDU,tbl.Columns()-1);e==nil{t.Fatal("column bound")}}
  if _,e:=tbl.ReadCell(ctx,tbl.Rows(),0);e==nil{t.Fatal("row bound")}
  must(v.Close());if tbl.Rows()>0&&tbl.Columns()>0{if _,e:=tbl.ReadCell(ctx,0,0);e==nil{t.Fatal("closed parent")}}
 }
 if cols!=260||fixed!=1158||descs!=1326{t.Fatal("actual accounting",cols,fixed,descs)}
 for _,x:=range []string{"","2P","2QJ(4)","1PX(-1)","1PP","1QK(1)tail","9999999999999999999D","1Z","1A(2)"}{if _,e:=fitsBinaryForm(x);e==nil{t.Fatal("unsupported TFORM",x)}}
 t.Logf("actual binary tables=%d columns=%d fixed=%d variableDescriptors=%d selectedNonempty=%d elapsedNS=%d",len(mf.Tables),cols,fixed,descs,selected,time.Since(start).Nanoseconds())
}
