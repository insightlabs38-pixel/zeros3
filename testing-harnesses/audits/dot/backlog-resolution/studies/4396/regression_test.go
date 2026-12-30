package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"os";"path/filepath";"testing")
func TestBacklogNativeGRIBIndex4396(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}};id:=func(s string)[32]byte{if s==""{return [32]byte{}};b,e:=hex.DecodeString(s);must(e);if len(b)!=32{t.Fatal("digest")};var h [32]byte;copy(h[:],b);return h}
 var filePanel struct{Rows []struct{File,SourceSHA string;Fields []json.RawMessage}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4393/out/result.json");must(e);must(json.Unmarshal(b,&filePanel))
 lim:=GRIBPhysicalLimits{SourceBytes:32<<20,MessageBytes:32<<20,ReadBytes:32<<20,VerifyBytes:32<<20,Messages:2048,Sections:20000,Fields:2048}
 rows:=[]GRIBProductMetadata{}
 for _,r:=range filePanel.Rows{b,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4374_INPUT"),r.File));must(e);if sha256.Sum256(b)!=id(r.SourceSHA){t.Fatal("source")};v,e:=OpenGRIBPhysical(ctx,bytes.NewReader(b),int64(len(b)),id(r.SourceSHA),lim);must(e);for i:=range r.Fields{q,e:=v.ProductMetadata(ctx,i,0,100);must(e);rows=append(rows,q)};must(v.Close())}
 idx,e:=BuildGRIBProductIndex(ctx,rows,len(rows));must(e);if idx.Families()!=33||len(rows)!=732||len(idx.OpaqueOrdinals())!=0{t.Fatal("inventory")}
 var panel struct{Queries []struct{Family []int;Lo,Hi [6]int;Grid *string;LevelType *int;Ordinals []int;Candidates int}}
 b,e=os.ReadFile("/tmp/zs-resume/studies/4395/out/result.json");must(e);must(json.Unmarshal(b,&panel))
 total,outputs:=0,0
 for _,w:=range panel.Queries{
  a:=w.Family;q:=GRIBProductQuery{From:w.Lo,To:w.Hi,LevelType:w.LevelType}
  if len(a)==5{q.Family=GRIBProductFamily{a[0],a[1],a[2],a[3],-1,-1,-1,a[4]}}else{q.Family=GRIBProductFamily{a[0],a[1],a[2],a[3],a[4],a[5],a[6],a[7]}}
  if w.Grid!=nil{h:=id(*w.Grid);q.Grid=&h}
  got,n,e:=idx.Query(ctx,q,len(rows));must(e);if n!=w.Candidates||len(got)!=len(w.Ordinals){t.Fatal("counts")};for i,x:=range got{if x!=w.Ordinals[i]{t.Fatal("order")}}
  if len(got)>0{if a,_,e:=idx.Query(ctx,q,len(got)-1);e==nil||a!=nil{t.Fatal("result budget")}}
  total+=n;outputs+=len(got)
 }
 if len(panel.Queries)!=201||total!=2424||outputs!=2418{t.Fatal("actual query inventory",total,outputs)}
 rows=append(rows,GRIBProductMetadata{Edition:2,Template:65534});idx,e=BuildGRIBProductIndex(ctx,rows,len(rows));must(e);a:=idx.OpaqueOrdinals();if len(a)!=1||a[0]!=732{t.Fatal("opaque")};a[0]=0;if idx.OpaqueOrdinals()[0]!=732{t.Fatal("immutable")}
 if a,e:=BuildGRIBProductIndex(ctx,rows,len(rows)-1);e==nil||a!=nil{t.Fatal("build budget")}
 cx,stop:=context.WithCancel(ctx);stop();if a,e:=BuildGRIBProductIndex(cx,rows,len(rows));e==nil||a!=nil{t.Fatal("cancel")}
 t.Logf("actual GRIB queries=%d indexed candidates=%d linear=%d outputs=%d",len(panel.Queries),total,len(panel.Queries)*732,outputs)
}
