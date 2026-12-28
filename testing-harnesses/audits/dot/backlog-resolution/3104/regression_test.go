package main

import(
 "context"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "math"
 "os"
 "path/filepath"
 "reflect"
 "testing"
)
func TestBacklogNativeTIFFGeoReference3095(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 var rows []struct{Root,File,SHA string;Keys []struct{ID,Location,Count,Offset uint16;Value json.RawMessage};Version [3]uint16;Scale,Tie,Matrix []float64;Point bool;Raw [6]float64 `json:"raw_affine"`;Transform []float64;EPSG uint16}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/3093/out/result.json");must(e);must(json.Unmarshal(b,&rows))
 s,e:=OpenStore(t.TempDir());must(e);defer s.Close();root,e:=s.FileTreeCreate();must(e);w,e:=s.FileTreeOpen(root.Tree,root.Gen);must(e)
 for i,x:=range rows{raw,e:=os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780",x.Root,x.File));must(e);if fmt.Sprintf("%x",sha256.Sum256(raw))!=x.SHA{t.Fatal("actual GeoTIFF source")};h,e:=w.OpenFile(fmt.Sprintf("/%d.tif",i),os.O_CREATE|os.O_WRONLY,0600);must(e);_,e=h.WriteAt(raw,0);must(e);must(h.Close())}
 root,e=w.Commit();must(e);must(w.Close())
 keys:=0;present:=0
 for i,x:=range rows{v,e:=s.FileTreeOpenTIFFPhysical(context.Background(),root.Tree,root.Gen,fmt.Sprintf("/%d.tif",i),1<<20,100,10000,10000,1<<16);must(e);g,e:=v.ReadGeoReference(0,1<<20,1000,10000);must(e)
 if x.Transform==nil{if g.Present||g.HasAffine||len(g.Keys)!=0{t.Fatal("unreferenced TIFF falsely inferred",x.File)};must(v.Close());continue}
 if !g.Present||!g.HasAffine||g.Version!=x.Version||g.DeclaredEPSG!=x.EPSG||(g.RasterType==2)!=x.Point||len(g.Keys)!=len(x.Keys)||!reflect.DeepEqual(g.Scale,x.Scale)||!reflect.DeepEqual(g.Tiepoints,x.Tie)||!reflect.DeepEqual(g.Matrix,x.Matrix){t.Fatal("actual declared GeoTIFF shape",x.File,g,x)}
 for j:=range g.RawAffine{if math.Abs(g.RawAffine[j]-x.Raw[j])>1e-9||math.Abs(g.CornerAffine[j]-x.Transform[j])>1e-9{t.Fatal("actual affine",x.File,g.RawAffine,g.CornerAffine)}}
 for j,k:=range g.Keys{z:=x.Keys[j];if k.ID!=z.ID||k.Location!=z.Location||k.Count!=z.Count||k.Offset!=z.Offset{t.Fatal("actual key declaration")};switch k.Location{case 0,34735:var a []uint16;must(json.Unmarshal(z.Value,&a));if !reflect.DeepEqual(k.Shorts,a){t.Fatal("short key")};case 34736:var a []float64;must(json.Unmarshal(z.Value,&a));if !reflect.DeepEqual(k.Doubles,a){t.Fatal("double key")};case 34737:var a string;must(json.Unmarshal(z.Value,&a));if hex.EncodeToString([]byte(k.ASCII))!=a{t.Fatal("ASCII key")};default:t.Fatal("unexpected source location")};keys++}
 if _,e=v.ReadGeoReference(0,g.WireBytes-1,1000,10000);e==nil{t.Fatal("wire bound")};if _,e=v.ReadGeoReference(0,g.WireBytes,0,10000);e==nil{t.Fatal("key bound")};if _,e=v.ReadGeoReference(0,g.WireBytes,1000,0);e==nil{t.Fatal("value bound")};exact,e:=v.ReadGeoReference(0,g.WireBytes,int64(len(g.Keys)),10000);must(e);if !reflect.DeepEqual(g,exact){t.Fatal("exact budget changed metadata")}
 if len(g.Keys)>0&&len(g.Keys[0].Shorts)>0{g.Keys[0].Shorts[0]^=1;again,e:=v.ReadGeoReference(0,g.WireBytes,1000,10000);must(e);if !reflect.DeepEqual(again,exact){t.Fatal("detached GeoKey result")}}
 present++;t.Logf("actual %s CRS code=%d point=%t keys=%d metadata wire=%d",x.File,x.EPSG,x.Point,len(g.Keys),g.WireBytes);must(v.Close());if _,e=v.ReadGeoReference(0,1000,1000,1000);e==nil{t.Fatal("closed view")}
 }
 if len(rows)!=10||present!=9||keys!=63{t.Fatal("incomplete actual georeference panel",present,keys)}
}
