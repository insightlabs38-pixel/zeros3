package main
import("context";"crypto/sha256";"encoding/json";"fmt";"os";"path/filepath";"testing")
func TestBacklogNativeFITSRegion4372(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type tile struct{Row,Offset,WireBytes,Count int64;WireSHA string}
 type file struct{File,SourceSHA string;Axes,Tile []int64;Tiles []tile}
 var panels [2][]file
 for i,n:=range []string{"pmeta","hmeta"}{b,e:=os.ReadFile("/tmp/zs-resume/studies/4369/out/"+n+".json");must(e);must(json.Unmarshal(b,&panels[i]))}
 s,e:=OpenStore(t.TempDir());must(e);defer s.Close();w,e:=s.fileTreeNew();must(e)
 data:=map[string][]byte{}
 for _,p:=range panels{for _,f:=range p{b,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4369_INPUT"),f.File));must(e);if fmt.Sprintf("%x",sha256.Sum256(b))!=f.SourceSHA{t.Fatal("source")};data[f.File]=b;must(w.Apply(&FileTreeOp{Op:"put",Path:"/"+f.File,Data:b}))}}
 root,e:=w.Commit();must(e);must(w.Close())
 lim:=FITSPhysicalLimits{SourceBytes:32<<20,HeaderBytes:1<<20,DataBytes:32<<20,ReadBytes:2<<20,HDUs:200,Axes:999}
 ds:=map[string]*FITSCompressedTileDirectory{};views:=[]*FITSPhysicalView{}
 for _,p:=range panels{for _,f:=range p{b:=data[f.File];v,e:=s.FileTreeOpenFITSPhysical(ctx,root.Tree,root.Gen,"/"+f.File,root.Commitment(),sha256.Sum256(b),int64(len(b)),lim);must(e);views=append(views,v);d,e:=v.CompressedTiles(ctx,1,999,999);must(e);ds[f.File]=d}}
 defer func(){for _,v:=range views{must(v.Close())}}()
 pairs,queries,parts:=0,0,0;var readBytes int64
 for k,p:=range panels{for _,f:=range p{
  otherName:=f.File
  if k==0{otherName=otherName[:len(otherName)-len("PLIO_1.fits")]+"HCOMPRESS_1.fits"}else{otherName=otherName[:len(otherName)-len("HCOMPRESS_1.fits")]+"PLIO_1.fits"}
  carrier:=ds[otherName];if carrier==nil{continue};target:=ds[f.File];pairs++
  for _,q:=range f.Tiles{
   ti,e:=target.Info(q.Row);must(e);plan,e:=carrier.PlanRegion(ctx,ti.Origin,ti.Shape,carrier.Rows(),carrier.Rows()*6);must(e)
   j:=0;var covered int64
   for i:=int64(0);i<carrier.Rows();i++{ci,e:=carrier.Info(i);must(e);left:=[]int64{max(ti.Origin[0],ci.Origin[0]),max(ti.Origin[1],ci.Origin[1])};right:=[]int64{min(ti.Origin[0]+ti.Shape[0],ci.Origin[0]+ci.Shape[0]),min(ti.Origin[1]+ti.Shape[1],ci.Origin[1]+ci.Shape[1])};if left[0]>=right[0]||left[1]>=right[1]{continue}
    if j>=len(plan)||plan[j].Row!=i{t.Fatal("row",q.Row,i)}
    a:=plan[j];for z:=0;z<2;z++{if a.TileOffset[z]!=left[z]-ci.Origin[z]||a.RegionOffset[z]!=left[z]-ti.Origin[z]||a.Shape[z]!=right[z]-left[z]{t.Fatal("intersection")}}
    covered+=a.Shape[0]*a.Shape[1];j++
   }
   if j!=len(plan)||covered!=q.Count{t.Fatal("coverage")}
   // Exact selected part bytes verified for one independent target per source,
   // while exhaustive geometry uses metadata alone.
   if q.Row==int64(len(f.Tiles)/2){for _,a:=range plan{desc,e:=carrier.Part(ctx,a.Row,"COMPRESSED_DATA");must(e);b,e:=carrier.ReadPart(ctx,a.Row,"COMPRESSED_DATA",0,desc.Size);must(e);var witness *tile;for _,other:=range panels[1-k]{if other.File==otherName{witness=&other.Tiles[a.Row];break}};if witness==nil||fmt.Sprintf("%x",sha256.Sum256(b))!=witness.WireSHA{t.Fatal("selected wire")};readBytes+=int64(len(b))}}
   queries++;parts+=len(plan)
  }
 }}
 if pairs!=12||queries!=1292{t.Fatal("actual inventory",pairs,queries)}
 // 3-D layout, first axis fastest, clipped boundaries and explicit budgets.
 a:=[]int64{11,7,5};b:=[]int64{4,3,2};g:=[]int64{3,3,3};o:=[]int64{3,2,1};sz:=[]int64{7,5,4}
 plan,e:=fitsRegionPlan(ctx,a,b,g,o,sz,27,243);must(e);if len(plan)!=27{t.Fatal("3D",len(plan))}
 covered:=int64(0);for i,p:=range plan{if p.Row!=int64(i){t.Fatal("rank",i,p.Row)};covered+=p.Shape[0]*p.Shape[1]*p.Shape[2]};if covered!=140{t.Fatal("3D coverage",covered)}
 for _,budget:=range [][2]int64{{26,243},{27,242},{0,243}}{if x,e:=fitsRegionPlan(ctx,a,b,g,o,sz,budget[0],budget[1]);e==nil||x!=nil{t.Fatal("budget")}}
 bad:=append([]int64(nil),sz...);bad[0]=9;if x,e:=fitsRegionPlan(ctx,a,b,g,o,bad,27,243);e==nil||x!=nil{t.Fatal("bounds")}
 cx,cancel:=context.WithCancel(ctx);cancel();if x,e:=fitsRegionPlan(cx,a,b,g,o,sz,27,243);e==nil||x!=nil{t.Fatal("cancel")}
 t.Logf("crossed actual pairs=%d queries=%d exact dependency intersections=%d chosen native wire bytes=%d",pairs,queries,parts,readBytes)
}
