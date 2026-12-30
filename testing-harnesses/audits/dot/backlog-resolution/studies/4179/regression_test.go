package main
import("bytes";"context";"crypto/sha256";"encoding/json";"fmt";"os";"path/filepath";"sync";"testing";"math/rand";"time")
func TestBacklogNativeFITSPhysical4179(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 var mf struct{Sources []struct{Name,SHA string;Size int64;ExactPhysical bool;Error string;Physical []struct{Head,Data,End,Logical int64;Kind string;Axes []int64;Bitpix int;PCount,GCount int64;Groups,ZImage bool;ZCMPTYPE string;TableRows,RowBytes,HeapOffset,HeapBytes int64;HeaderSHA,DataSHA,PaddingSHA,FullSHA string}}}
 p,e:=os.ReadFile("/tmp/zs-resume/studies/4178/out/result.json");must(e);must(json.Unmarshal(p,&mf));if len(mf.Sources)!=44{t.Fatal("actual inventory")}
 data:=map[string][]byte{};s,e:=OpenStore(t.TempDir());must(e);defer s.Close();w,e:=s.fileTreeNew();must(e)
 put:=func(name string,b []byte){op:=FileTreeOp{Op:"put",Path:name,Data:b};must(w.Apply(&op))}
 for _,f:=range mf.Sources{b,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4178_FIXTURES"),f.Name));must(e);if int64(len(b))!=f.Size||fmt.Sprintf("%x",sha256.Sum256(b))!=f.SHA{t.Fatal("actual source",f.Name)};data[f.Name]=b;put("/"+f.Name,b)}
 root,e:=w.Commit();must(e);must(w.Close())
 l:=FITSPhysicalLimits{SourceBytes:32<<20,HeaderBytes:1<<20,DataBytes:32<<20,ReadBytes:2<<20,HDUs:200,Axes:999}
 rng:=rand.New(rand.NewSource(4179));views,hdus,queries:=0,0,0;var bytesTotal int64;start:=time.Now();var pinned *FITSPhysicalView;var pinnedName string
 for _,f:=range mf.Sources{
  b:=data[f.Name];h:=sha256.Sum256(b)
  v,e:=s.FileTreeOpenFITSPhysical(ctx,root.Tree,root.Gen,"/"+f.Name,root.Commitment(),h,f.Size,l)
  if f.Error!=""{if e==nil{v.Close();t.Fatal("invalid required prefix",f.Name)};continue};must(e)
  if v.HDUs()!=len(f.Physical){t.Fatal("HDU count",f.Name)}
  views++;bytesTotal+=f.Size
  for i,o:=range f.Physical{
   q,e:=v.Info(i);must(e)
   if q.HeaderOffset!=o.Head||q.DataOffset!=o.Data||q.End!=o.End||q.LogicalBytes!=o.Logical||q.Kind!=o.Kind||q.Bitpix!=o.Bitpix||q.PCount!=o.PCount||q.GCount!=o.GCount||q.Groups!=o.Groups||q.ZImage!=o.ZImage||q.ZCompression!=o.ZCMPTYPE||len(q.Axes)!=len(o.Axes){t.Fatal("physical geometry",f.Name,i,q,o)}
   for j,n:=range q.Axes{if n!=o.Axes[j]{t.Fatal("axis extent")}}
   if q.Kind=="BINTABLE"&&(q.TableRows!=o.TableRows||q.RowBytes!=o.RowBytes||q.HeapOffset!=o.HeapOffset||q.HeapBytes!=o.HeapBytes){t.Fatal("heap geometry",f.Name,i)}
   if fmt.Sprintf("%x",q.HeaderSHA)!=o.HeaderSHA||fmt.Sprintf("%x",q.DataSHA)!=o.DataSHA||fmt.Sprintf("%x",q.PaddingSHA)!=o.PaddingSHA||fmt.Sprintf("%x",q.FullSHA)!=o.FullSHA{t.Fatal("independent physical hashes",f.Name,i)}
   for _,a:=range []struct{name string;start,size int64}{{"header",o.Head,o.Data-o.Head},{"data",o.Data,o.Logical},{"padding",o.Data+o.Logical,o.End-o.Data-o.Logical},{"hdu",o.Head,o.End-o.Head}}{
    if a.size==0{p,e:=v.ReadRange(ctx,i,a.name,0,0);must(e);if len(p)!=0{t.Fatal("empty extent")};continue}
    for j:=0;j<8;j++{off:=rng.Int63n(a.size);if j==0{off=0};n:=min(int64(4096),a.size-off);p,e:=v.ReadRange(ctx,i,a.name,off,n);must(e);if !bytes.Equal(p,b[a.start+off:a.start+off+n]){t.Fatal("exact range",f.Name,i,a.name,j)};queries++}
   }
   hdus++
  }
  if f.Name=="nasa-NICMOSn4hk12010_mos.fits"{pinned=v;pinnedName=f.Name}else{must(v.Close())}
 }
 if views!=43||hdus!=104||pinned==nil{t.Fatal("inventory",views,hdus)}
 // Keep old exact root during a later source replacement and concurrent reads.
 w2,e:=s.FileTreeOpen(root.Tree,root.Gen);must(e);op:=FileTreeOp{Op:"put",Path:"/"+pinnedName,Data:[]byte("later gen")};must(w2.Apply(&op));next,e:=w2.Commit();must(e);must(w2.Close())
 var wg sync.WaitGroup;bad:=make(chan string,8)
 for z:=0;z<8;z++{wg.Add(1);go func(z int){defer wg.Done();r:=rand.New(rand.NewSource(int64(4179+z)));b:=data[pinnedName];for j:=0;j<32;j++{i:=r.Intn(pinned.HDUs());q,e:=pinned.Info(i);if e!=nil{bad<-"info";return};off:=r.Int63n(q.End-q.HeaderOffset);n:=min(int64(4096),q.End-q.HeaderOffset-off);p,e:=pinned.ReadRange(ctx,i,"hdu",off,n);if e!=nil||!bytes.Equal(p,b[q.HeaderOffset+off:q.HeaderOffset+off+n]){bad<-"old exact";return}}}(z)};wg.Wait();close(bad);for x:=range bad{t.Fatal(x)}
 b:=data[pinnedName];h:=sha256.Sum256(b)
 if v,e:=s.FileTreeOpenFITSPhysical(ctx,next.Tree,next.Gen,"/"+pinnedName,next.Commitment(),h,int64(len(b)),l);e==nil{v.Close();t.Fatal("wrong generation")}
 refuse:=func(rootSHA,sourceSHA [32]byte,lim FITSPhysicalLimits){t.Helper();if v,e:=s.FileTreeOpenFITSPhysical(ctx,root.Tree,root.Gen,"/"+pinnedName,rootSHA,sourceSHA,int64(len(b)),lim);e==nil{v.Close();t.Fatal("incorrect exact claim")}}
 refuse([32]byte{1},h,l);refuse(root.Commitment(),[32]byte{1},l);small:=l;small.HDUs=1;refuse(root.Commitment(),h,small);small=l;small.DataBytes=0;refuse(root.Commitment(),h,small)
 if _,e:=pinned.ReadRange(ctx,0,"header",0,l.ReadBytes+1);e==nil{t.Fatal("read cap")}
 must(pinned.Close());if _,e:=pinned.ReadRange(ctx,0,"hdu",0,1);e==nil{t.Fatal("closed")}
 if _,e:=fitsPhysicalProduct(1<<62,8);e==nil{t.Fatal("overflow")}
 t.Logf("actual sources=%d HDUs=%d sourceBytes=%d selected=%d oldPinnedConcurrent=256 elapsedNS=%d",views,hdus,bytesTotal,queries,time.Since(start).Nanoseconds())
}
