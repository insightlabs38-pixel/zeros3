package main
import("context";"crypto/sha256";"encoding/json";"fmt";"math";"os";"path/filepath";"testing")
func TestBacklogNativeTIFFModelWindow3109(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 var sources []struct{File string;WireSHA string `json:"wire_sha"`};b,e:=os.ReadFile("/tmp/zs-resume/studies/3092/out/result.json");must(e);must(json.Unmarshal(b,&sources))
 var rows []struct{File string;Queries []struct{Rect [4]float64;Window [4]uint64}};b,e=os.ReadFile("/tmp/zs-resume/studies/3108/out/queries.json");must(e);must(json.Unmarshal(b,&rows))
 s,e:=OpenStore(t.TempDir());must(e);defer s.Close();root,e:=s.FileTreeCreate();must(e);w,e:=s.FileTreeOpen(root.Tree,root.Gen);must(e)
 for _,x:=range sources{b,e:=os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780/zs-geotiff3092",x.File));must(e);if fmt.Sprintf("%x",sha256.Sum256(b))!=x.WireSHA{t.Fatal("actual GeoTIFF source")};h,e:=w.OpenFile("/"+x.File,os.O_CREATE|os.O_WRONLY,0600);must(e);_,e=h.WriteAt(b,0);must(e);must(h.Close())}
 root,e=w.Commit();must(e);must(w.Close());total:=0
 for _,x:=range rows{v,e:=s.FileTreeOpenTIFFPhysical(context.Background(),root.Tree,root.Gen,"/"+x.File,1<<20,100,10000,10000,1<<16);must(e);g,e:=v.ReadGeoReference(0,1<<20,1000,10000);must(e);if g.Root!=root.Commitment()||g.Tree!=root.Tree||g.Generation!=root.Gen||g.Path!="/"+x.File||g.IFD!=0||g.Width!=73||g.Height!=49{t.Fatal("exact root/geometry binding")};for _,q:=range x.Queries{got,e:=g.ModelWindow(q.Rect);must(e);if got!=q.Window{t.Fatal("actual exact affine edge",x.File,q.Rect,got,q.Window)};total++}
 if _,e=g.ModelWindow([4]float64{0,0,math.NaN(),1});e==nil{t.Fatal("nan")};if _,e=g.ModelWindow([4]float64{1,0,0,1});e==nil{t.Fatal("reverse")};bad:=g;bad.CornerAffine=[6]float64{0,1,1,0,1,1};if _,e=bad.ModelWindow([4]float64{0,0,1,1});e==nil{t.Fatal("singular")};must(v.Close())}
 v,e:=s.FileTreeOpenTIFFPhysical(context.Background(),root.Tree,root.Gen,"/no-georef.tif",1<<20,100,10000,10000,1<<16);must(e);g,e:=v.ReadGeoReference(0,1<<20,1000,10000);must(e);if _,e=g.ModelWindow([4]float64{0,0,1,1});e==nil{t.Fatal("unreferenced source falsely mapped")};must(v.Close())
 if total!=5919{t.Fatal("actual query count",total)};t.Logf("actual independently exact model-coordinate grid-edge windows=%d",total)
}
