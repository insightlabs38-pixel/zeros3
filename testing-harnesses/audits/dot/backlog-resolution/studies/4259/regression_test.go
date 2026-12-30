package main
import("context";"crypto/sha256";"encoding/json";"fmt";"os";"path/filepath";"reflect";"testing")
func TestBacklogNativeFITSTextSchema4259(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type field struct{Text,CardSHA string}
 var files []struct{File,SHA string;HDU int;Fields []map[string]field}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4258/out/schema.json");must(e);must(json.Unmarshal(b,&files));if len(files)!=36{t.Fatal("inventory")}
 s,e:=OpenStore(t.TempDir());must(e);defer s.Close();w,e:=s.fileTreeNew();must(e)
 type source struct{path string;hash [32]byte;size int64}
 sources:=map[string]source{};roots:=[]string{os.Getenv("ZS4178_FIXTURES"),os.Getenv("ZS4180_FIXTURES"),os.Getenv("ZS4252_INPUT"),os.Getenv("ZS4258_INPUT")}
 for _,f:=range files{if _,ok:=sources[f.File];ok{continue};var data []byte;for _,root:=range roots{data,e=os.ReadFile(filepath.Join(root,f.File));if e==nil{break}};must(e);h:=sha256.Sum256(data);if fmt.Sprintf("%x",h)!=f.SHA{t.Fatal("source",f.File)}
  p:=fmt.Sprintf("/source-%d",len(sources));op:=FileTreeOp{Op:"put",Path:p,Data:data};must(w.Apply(&op));sources[f.File]=source{p,h,int64(len(data))}
 }
 root,e:=w.Commit();must(e);must(w.Close());lim:=FITSPhysicalLimits{SourceBytes:32<<20,HeaderBytes:1<<20,DataBytes:32<<20,ReadBytes:2<<20,HDUs:200,Axes:999}
 columns,cards:=0,0
 for _,f:=range files{q:=sources[f.File];v,e:=s.FileTreeOpenFITSPhysical(ctx,root.Tree,root.Gen,q.path,root.Commitment(),q.hash,q.size,lim);must(e);tb,e:=v.BinaryTable(ctx,f.HDU,999);must(e);schema,e:=tb.TextSchema(ctx,1<<20,999,999);must(e)
  if len(schema)!=len(f.Fields){t.Fatal("schema count",f.File)}
  names:=map[string]int{}
  for j,c:=range schema{if c.Index!=j{t.Fatal("column order")};expected:=f.Fields[j]
   for k,x:=range map[string]FITSBinaryText{"TTYPE":c.Name,"TUNIT":c.Unit,"TDISP":c.Display,"TDIM":c.Dimension}{y,ok:=expected[k];if x.Present!=ok||ok&&(x.Text!=y.Text||fmt.Sprintf("%x",sha256.Sum256(x.Card[:]))!=y.CardSHA){t.Fatal("metadata exact",f.File,j,k,x.Text,y.Text)};if ok{cards++}}
   if c.Name.Present{names[c.Name.Text]++};columns++
  }
  for _,c:=range schema{if !c.Name.Present{continue};id,e:=schema.ExactName(c.Name.Text);if names[c.Name.Text]==1{if e!=nil||id!=c.Index{t.Fatal("name")}}else if e==nil||id!=-1{t.Fatal("ambiguous name")}}
  if id,e:=schema.ExactName("absent-4259");e==nil||id!=-1{t.Fatal("absent name")}
  if f.File=="schema.fits"{if !reflect.DeepEqual(schema[1].Shape,[]int64{2,3})||!reflect.DeepEqual(schema[2].Shape,[]int64{1,2})||schema[2].Name.Text!="O'Brien"||schema[3].Unit.Present{t.Fatal("controlled schema")}
   if _,e:=tb.TextSchema(ctx,1<<20,999,1);e==nil{t.Fatal("dimension cap")}
  }
  if _,e:=tb.TextSchema(ctx,0,999,999);e==nil{t.Fatal("header cap")};must(v.Close());if _,e:=tb.TextSchema(ctx,1<<20,999,999);e==nil{t.Fatal("closed")}
 }
 if columns!=324||cards!=562{t.Fatal("inventory",columns,cards)}
 for _,x:=range []string{"","()","(1,0)","(1,-2)","(3,)","(9223372036854775807,2)","(1,2)bad"}{if _,_,e:=fitsBinaryTextShape(x,8);e==nil{t.Fatal("invalid shape",x)}}
 t.Logf("actual schema columns=%d exact original cards=%d",columns,cards)
}
