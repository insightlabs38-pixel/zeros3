package main
import("context";"crypto/sha256";"encoding/json";"fmt";"os";"path/filepath";"testing")
func TestBacklogNativeTIFFFloat3101(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type item struct{Root,File string;WireSHA string `json:"wire_sha"`;Bits uint64;Blocks []struct{Block int;WireSHA string `json:"wire_sha"`;VisibleSHA string `json:"visible_sha"`;Physical,Visible [3]uint64;Band uint64}}
 var all []item
 for _,n:=range []string{"3098","3100"}{p,e:=os.ReadFile("/tmp/zs-resume/studies/"+n+"/out/result.json");must(e);var x []item;must(json.Unmarshal(p,&x));if n=="3098"{for i:=range x{x[i].Root="zs-tiff-float3097"}};all=append(all,x...)}
 s,e:=OpenStore(t.TempDir());must(e);defer s.Close();root,e:=s.FileTreeCreate();must(e);w,e:=s.FileTreeOpen(root.Tree,root.Gen);must(e)
 for i,x:=range all{b,e:=os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780",x.Root,x.File));must(e);if fmt.Sprintf("%x",sha256.Sum256(b))!=x.WireSHA{t.Fatal("actual source identity",x.File)};h,e:=w.OpenFile(fmt.Sprintf("/%d.tif",i),os.O_CREATE|os.O_WRONLY,0600);must(e);_,e=h.WriteAt(b,0);must(e);must(h.Close())}
 root,e=w.Commit();must(e);must(w.Close());total:=0
 for i,x:=range all{v,e:=s.FileTreeOpenTIFFPhysical(context.Background(),root.Tree,root.Gen,fmt.Sprintf("/%d.tif",i),1<<20,100,10000,10000,1<<16);must(e);d:=v.Info().Directories[0]
 for _,z:=range x.Blocks{b:=d.Blocks[z.Block];raw:=z.Physical[0]*z.Physical[1]*z.Physical[2]*(x.Bits/8);visible:=z.Visible[0]*z.Visible[1]*z.Visible[2]*(x.Bits/8);a,e:=v.ReadDecodedBlock(0,z.Block,b.Bytes,int64(raw),int64(visible));must(e);if !a.Present||a.Mask||a.BitsPerSample!=x.Bits||a.SampleFormat!=3||a.Width!=z.Visible[1]||a.Height!=z.Visible[0]||a.Samples!=z.Visible[2]||a.Band!=z.Band||fmt.Sprintf("%x",sha256.Sum256(a.Data))!=z.VisibleSHA{t.Fatal("actual exact IEEE block",x.File,z.Block,a.Width,a.Height,a.Samples,a.Band)}
 p,e:=v.ReadRawBlock(0,z.Block,b.Bytes);must(e);if fmt.Sprintf("%x",sha256.Sum256(p))!=z.WireSHA{t.Fatal("original wire identity")};if _,e=v.ReadDecodedBlock(0,z.Block,b.Bytes,int64(raw)-1,int64(visible));e==nil{t.Fatal("padded bound")};if _,e=v.ReadDecodedBlock(0,z.Block,b.Bytes,int64(raw),int64(visible)-1);e==nil{t.Fatal("visible bound")};total++};must(v.Close())}
 if total!=64{t.Fatal("actual completeness",total)};t.Logf("actual float32/64 Predictor1/3 visible blocks=%d, exact recorded bits",total)
}
