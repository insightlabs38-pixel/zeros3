package main
import("bytes";"crypto/sha256";"encoding/json";"fmt";"os";"path/filepath";"syscall";"testing")
func TestBacklogNativeDICOMCanonicalCarrier4310(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type src struct{File,SHA,Syntax string;Data []byte;Offset,Size int64;Native,Swap bool}
 var small struct{Rows []struct{File,SourceSHA,Syntax,Mode string;PixelOffset,PixelBytes int64}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4307/out/result.json");must(e);must(json.Unmarshal(b,&small))
 var large []struct{File,SHA,Syntax string;Pixel *struct{Offset,End int64;Declared uint32}}
 b,e=os.ReadFile("/tmp/zs-resume/studies/4308/out/result.json");must(e);must(json.Unmarshal(b,&large))
 var a,c []src
 for _,f:=range small.Rows{b,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4296_INPUT"),"vendor/pydicom/data/test_files",f.File));must(e);if fmt.Sprintf("%x",sha256.Sum256(b))!=f.SourceSHA{t.Fatal("fixture")};native:=f.Mode=="canonical little endian"||f.Mode=="canonical word swap";a=append(a,src{f.File,f.SourceSHA,f.Syntax,b,f.PixelOffset,f.PixelBytes,native,f.Mode=="canonical word swap"})}
 for _,f:=range large{b,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4308_INPUT"),f.File));must(e);if fmt.Sprintf("%x",sha256.Sum256(b))!=f.SHA||f.Pixel==nil{t.Fatal("fixture")};native:=f.Pixel.Declared!=0xffffffff;c=append(c,src{f.File,f.SHA,f.Syntax,b,f.Pixel.Offset,int64(f.Pixel.Declared),native,f.Syntax=="1.2.840.10008.1.2.2"})}
 alloc:=func(dir string)int64{var n int64;must(filepath.Walk(dir,func(_ string,info os.FileInfo,e error)error{if e!=nil{return e};if st,ok:=info.Sys().(*syscall.Stat_t);ok{n+=st.Blocks*512};return nil}));return n}
 type recipe struct{Name,SHA,Pixel string;Cut,Tail int64;Swap bool}
 for _,cohort:=range []struct{name string;files []src}{{"same-six-source-syntaxes",a},{"large-paired-reversible-irreversible",c}}{
  for _,carrier:=range []bool{false,true}{t.Run(fmt.Sprintf("%s/%v",cohort.name,carrier),func(t *testing.T){
   dir:=t.TempDir();s,e:=OpenStore(dir);must(e);w,e:=s.fileTreeNew();must(e)
   put:=func(name string,b []byte){op:=FileTreeOp{Op:"put",Path:name,Data:b};must(w.Apply(&op))}
   var rec []recipe;pixels:=map[string]bool{};var sourceBytes,logicalStored int64
   for i,f:=range cohort.files{sourceBytes+=int64(len(f.Data));path:=fmt.Sprintf("/source-%d",i)
    if !carrier||!f.Native{put(path,f.Data);logicalStored+=int64(len(f.Data));rec=append(rec,recipe{Name:f.File,SHA:f.SHA});continue}
    p:=bytes.Clone(f.Data[f.Offset:f.Offset+f.Size]);if f.Swap{for i:=0;i<len(p);i+=2{p[i],p[i+1]=p[i+1],p[i]}}
    key:=fmt.Sprintf("%x",sha256.Sum256(p));if !pixels[key]{put("/pixel-"+key,p);pixels[key]=true;logicalStored+=int64(len(p))}
    metadata:=append(bytes.Clone(f.Data[:f.Offset]),f.Data[f.Offset+f.Size:]...);put(path,metadata);logicalStored+=int64(len(metadata));rec=append(rec,recipe{f.File,f.SHA,key,f.Offset,int64(len(metadata))-f.Offset,f.Swap})
   }
   var directory []byte
   if carrier{directory,e=json.Marshal(rec);must(e);put("/directory",directory);logicalStored+=int64(len(directory))}
   root,e:=w.Commit();must(e);must(w.Close());s.sealSegments();must(s.Close());physical:=alloc(dir)
   s,e=OpenStore(dir);must(e);defer s.Close();r,e:=s.FileTreeOpenReader(root.Tree,root.Gen);must(e);defer r.Close();if r.root.Commitment()!=root.Commitment(){t.Fatal("root")}
   read:=func(path string)[]byte{f,e:=r.Open(path);must(e);b:=make([]byte,f.Info.Size);n,e:=f.ReadAt(b,0);must(e);if n!=len(b){t.Fatal("extent")};return b}
   if carrier{got:=read("/directory");if !bytes.Equal(got,directory){t.Fatal("directory proof")};must(json.Unmarshal(got,&rec))}
   for i,f:=range cohort.files{path:=fmt.Sprintf("/source-%d",i);b:=read(path);if carrier&&rec[i].Pixel!=""{q:=rec[i];p:=read("/pixel-"+q.Pixel);if fmt.Sprintf("%x",sha256.Sum256(p))!=q.Pixel{t.Fatal("canonical proof")};if q.Swap{for j:=0;j<len(p);j+=2{p[j],p[j+1]=p[j+1],p[j]}};if q.Cut+q.Tail!=int64(len(b)){t.Fatal("metadata geometry")};b=append(append(bytes.Clone(b[:q.Cut]),p...),b[q.Cut:]...)}
    if fmt.Sprintf("%x",sha256.Sum256(b))!=f.SHA||!bytes.Equal(b,f.Data){t.Fatal("exact source recovery",f.File)}
   }
   v,e:=s.Verify(true);must(e);if !v.OK(){t.Fatal("deep",v.Issues)}
   t.Logf("actual cohort=%s carrier=%v files=%d originalBytes=%d logicalStored=%d allocatedBytes=%d uniquePixels=%d directoryBytes=%d",cohort.name,carrier,len(cohort.files),sourceBytes,logicalStored,physical,len(pixels),len(directory))
  })}
 }
}
