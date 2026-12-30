package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"fmt";"os";"path/filepath";"sort";"syscall";"testing";"time")
func TestBacklogNativeJPEGLSCarrier4319(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type row struct{File,Raw,RawSHA,WireSHA string;Width,Height,Bits,RawBytes,WireBytes int}
 type ref struct{File string;Shape,Preset []int;PrefixBytes,SuffixBytes int;Exact bool}
 var data struct{Rows []row};var references struct{Rows []ref}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4311/out/result.json");must(e);must(json.Unmarshal(b,&data));b,e=os.ReadFile("/tmp/zs-resume/studies/4314/out/result.json");must(e);must(json.Unmarshal(b,&references))
 type item struct{Row row;Ref ref;Raw,Wire []byte;Group string}
 var all []item;dir:=os.Getenv("ZS4311_INPUT")
 for i,r:=range data.Rows{q:=references.Rows[i];if r.File!=q.File||!q.Exact{t.Fatal("reference")}
  a,e:=os.ReadFile(filepath.Join(dir,r.Raw));must(e);z,e:=os.ReadFile(filepath.Join(dir,r.File));must(e)
  if fmt.Sprintf("%x",sha256.Sum256(a))!=r.RawSHA||fmt.Sprintf("%x",sha256.Sum256(z))!=r.WireSHA{t.Fatal("source")}
  all=append(all,item{r,q,a,z,fmt.Sprintf("%s-%d-%d-%d",r.RawSHA,r.Width,r.Height,r.Bits)})
 }
 alloc:=func(dir string)int64{var n int64;must(filepath.Walk(dir,func(_ string,i os.FileInfo,e error)error{if e!=nil{return e};if st,ok:=i.Sys().(*syscall.Stat_t);ok{n+=st.Blocks*512};return nil}));return n}
 identity:=func(x string)[32]byte{b,e:=hex.DecodeString(x);must(e);var d [32]byte;if len(b)!=32{t.Fatal("digest")};copy(d[:],b);return d}
 type recipe struct{Name,Group,SourceSHA,RawSHA,Path string;R JPEGLSExactRecipe;Carrier bool;RawBytes,WireBytes int;CarrierWidth,CarrierHeight,CarrierWord int}
 for _,cohort:=range []string{"real","controlled","all"}{
  var items []item;for _,f:=range all{real:=len(f.Row.File)>2&&(f.Row.File[:2]=="MR"||f.Row.File[:2]=="RG");if cohort=="all"||cohort=="real"&&real||cohort=="controlled"&&!real{items=append(items,f)}}
  for _,mode:=range []string{"ordinary","raw","encoded"}{t.Run(cohort+"/"+mode,func(t *testing.T){
   var total,logical int64;groups:=map[string][]int{}
   for i,f:=range items{groups[f.Group]=append(groups[f.Group],i);total+=int64(len(f.Wire))}
   keys:=make([]string,0,len(groups));for key:=range groups{keys=append(keys,key)};sort.Strings(keys)
   storeDir:=t.TempDir();s,e:=OpenStore(storeDir);must(e);w,e:=s.fileTreeNew();must(e)
   put:=func(name string,b []byte){must(w.Apply(&FileTreeOp{Op:"put",Path:name,Data:b}));logical+=int64(len(b))}
   rec:=make([]recipe,len(items));begin:=time.Now()
   for gi,key:=range keys{is:=groups[key];best:=is[0]
    for _,i:=range is{f,g:=items[i],items[best];if len(f.Wire)<len(g.Wire)||len(f.Wire)==len(g.Wire)&&f.Row.WireSHA<g.Row.WireSHA{best=i}}
    path:=fmt.Sprintf("/carrier-%d",gi);if mode=="raw"{put(path,items[best].Raw)}else if mode=="encoded"{put(path,items[best].Wire)}
    for _,i:=range is{f:=items[i];r:=recipe{Name:f.Row.File,Group:key,SourceSHA:f.Row.WireSHA,RawSHA:f.Row.RawSHA,Path:path,RawBytes:f.Row.RawBytes,WireBytes:f.Row.WireBytes,CarrierWidth:items[best].Row.Width,CarrierHeight:items[best].Row.Height,CarrierWord:items[best].Row.Bits/8}
     switch mode{
     case "ordinary":r.Path=fmt.Sprintf("/source-%d",i);put(r.Path,f.Wire)
     case "encoded":if f.Row.WireSHA==items[best].Row.WireSHA{r.Carrier=true}
     }
     if mode!="ordinary"&&!r.Carrier{
      r.R=JPEGLSExactRecipe{Width:f.Row.Width,Height:f.Row.Height,WordBytes:f.Row.Bits/8,Precision:f.Ref.Shape[2],Prefix:bytes.Clone(f.Wire[:f.Ref.PrefixBytes]),Suffix:bytes.Clone(f.Wire[len(f.Wire)-f.Ref.SuffixBytes:])}
      if len(f.Ref.Preset)>0{copy(r.R.Preset[:],f.Ref.Preset)}
     };rec[i]=r
    }
   }
   // Charge the directory in every arm, including complete ordinary names and identities.
   directory,e:=json.Marshal(rec);must(e);put("/directory",directory)
   root,e:=w.Commit();must(e);must(w.Close());s.sealSegments();must(s.Close());writeTime:=time.Since(begin);disk:=alloc(storeDir)
   s,e=OpenStore(storeDir);must(e);defer s.Close();reader,e:=s.FileTreeOpenReader(root.Tree,root.Gen);must(e);defer reader.Close();if reader.root.Commitment()!=root.Commitment(){t.Fatal("root commitment")}
   read:=func(path string)[]byte{f,e:=reader.Open(path);must(e);b:=make([]byte,f.Info.Size);n,e:=f.ReadAt(b,0);must(e);if n!=len(b){t.Fatal("body")};return b}
   gotDir:=read("/directory");if !bytes.Equal(directory,gotDir){t.Fatal("directory")};var recovered []recipe;must(json.Unmarshal(gotDir,&recovered))
   var logicalRead int64;restoreStart:=time.Now()
   for _,key:=range keys{
    is:=groups[key];var carrier,raw []byte
    if mode!="ordinary"{r:=recovered[is[0]];carrier=read(r.Path);logicalRead+=int64(len(carrier))
     if mode=="raw"{raw=carrier}else{raw,_,e=DecodeExactJPEGLS(ctx,carrier,r.CarrierWidth,r.CarrierHeight,r.CarrierWord,identity(r.RawSHA),int64(r.RawBytes),int64(len(carrier)));must(e)}
     if sha256.Sum256(raw)!=identity(r.RawSHA){t.Fatal("raw carrier")}
    }
    for _,i:=range is{r:=recovered[i];f:=items[i];var got []byte
     if mode=="ordinary"{got=read(r.Path);logicalRead+=int64(len(got))}else if r.Carrier{got=carrier}else{got,_,e=EncodeExactJPEGLS(ctx,raw,r.R,identity(r.RawSHA),identity(r.SourceSHA),int64(r.RawBytes),int64(r.WireBytes));must(e)}
     if r.Name!=f.Row.File||!bytes.Equal(got,f.Wire)||sha256.Sum256(got)!=identity(r.SourceSHA){t.Fatal("complete encoded recovery",f.Row.File)}
    }
   }
   v,e:=s.Verify(true);must(e);if !v.OK(){t.Fatal("deep",v.Issues)}
   t.Logf("cohort=%s mode=%s files=%d groups=%d originalBytes=%d logicalStored=%d allocatedBytes=%d directoryBytes=%d logicalRead=%d writeObserved=%s recoverAndDeepObserved=%s",cohort,mode,len(items),len(groups),total,logical,disk,len(directory),logicalRead,writeTime,time.Since(restoreStart))
  })}
 }
}
