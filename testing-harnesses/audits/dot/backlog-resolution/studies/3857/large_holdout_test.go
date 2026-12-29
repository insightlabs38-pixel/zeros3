package main
import("context";"crypto/sha256";"encoding/json";"fmt";"os";"path/filepath";"testing")
func TestBacklogNativeMumblingFieldIdentity3797(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 var rows []struct{Name,Path,SHA string;Size,Rows int}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/3797/out/producer.json");must(e);must(json.Unmarshal(b,&rows));if len(rows)!=3{t.Fatal("actual three field controls")}
 s,e:=OpenStore(t.TempDir());must(e);defer s.Close()
 dir:=t.TempDir()
 for _,x:=range rows{b,e:=os.ReadFile(x.Path);must(e);if len(b)!=x.Size||fmt.Sprintf("%x",sha256.Sum256(b))!=x.SHA{t.Fatal("actual source pin")};must(os.WriteFile(filepath.Join(dir,x.Name+".parquet"),b,0600))}
 w,e:=s.fileTreeNew();must(e);_,e=w.SyncDir(dir,"/",FileTreeSyncOptions{Checksum:true,NoXattrs:true});must(e);root,e:=w.Commit();must(e);must(w.Close());must(os.RemoveAll(dir))
 r,e:=s.FileTreeOpenReader(root.Tree,root.Gen);must(e);defer r.Close()
 for _,x:=range rows{
  calls,positions:=0,0
  e:=r.VisitIcebergMumblingColumn(context.Background(),"/"+x.Name+".parquet",6,func(row int64,b *MumblingBitmap)error{if row!=int64(calls){t.Fatal("row alignment")};calls++;if b!=nil{positions+=b.Cardinality()};return nil})
  if x.Name=="correct"{if e!=nil||calls!=x.Rows||positions!=8{t.Fatal("actual correct field",calls,positions,e)}}else{if e==nil||calls!=0{t.Fatal("wrong field identity must refuse before emission",x.Name,calls,e)}}
  t.Logf("actual field=%s callbacks=%d positions=%d error=%v",x.Name,calls,positions,e)
 }
 z,e:=s.Verify(true);must(e);if !z.OK(){t.Fatal(z.Issues)}
}
