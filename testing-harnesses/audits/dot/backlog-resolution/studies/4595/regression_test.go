package main
import("context";"crypto/sha256";"encoding/hex";"encoding/json";"io";"os";"path/filepath";"testing")
type appleSparse4595Count struct{r io.ReaderAt;read int64}
func(n *appleSparse4595Count)ReadAt(p []byte,o int64)(int,error){k,e:=n.r.ReadAt(p,o);n.read+=int64(k);return k,e}
func TestAppleSparseDirectory4595(t *testing.T){
 type selected struct{Offset,Bytes int64;SHA string};type band struct{Index uint32;Offset int64;SHA string};type row struct{File,SourceSHA,VirtualSHA string;SourceBytes,VirtualBytes,BandBytes int64;StoredBands []band;Selected []selected}
 read:=func(p string)[]byte{b,e:=os.ReadFile(p);if e!=nil{t.Fatal(e)};return b};id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);if e!=nil||len(b)!=32{t.Fatal("digest")};return [32]byte(b)}
 var q struct{Rows []row};if e:=json.Unmarshal(read("/tmp/zs-resume/studies/4594/out/result.json"),&q);e!=nil{t.Fatal(e)};var original struct{Rows []row};if e:=json.Unmarshal(read("/tmp/zs-resume/studies/4588/out/result.json"),&original);e!=nil{t.Fatal(e)};var maps struct{Rows []struct{BandBytes int64;Bands []band}};if e:=json.Unmarshal(read("/tmp/zs-resume/studies/4589/out/result.json"),&maps);e!=nil{t.Fatal(e)};o:=original.Rows[1];o.BandBytes=maps.Rows[1].BandBytes;o.StoredBands=maps.Rows[1].Bands;q.Rows=append([]row{o},q.Rows...)
 ctx:=context.Background();var queries,zeroReads int;var physical int64
 for i,x:=range q.Rows{root:=os.Getenv("ZS4594_INPUT");if i==0{root=os.Getenv("ZS4583_INPUT")};f,e:=os.Open(filepath.Join(root,x.File));if e!=nil{t.Fatal(e)};st,e:=f.Stat();if e!=nil{t.Fatal(e)};d,e:=BuildAppleSparseDirectory(ctx,f,st.Size(),id(x.SourceSHA),st.Size(),1<<30,4096,4096,1024,2048);if e!=nil{t.Fatal(x.File,e)};if d.VirtualBytes!=x.VirtualBytes||d.BandBytes!=x.BandBytes||len(d.Bands)!=len(x.StoredBands)||d.MetadataBytes!=4096{t.Fatal("band geometry")}
  for j,p:=range x.StoredBands{a:=d.Bands[j];if a.Index!=p.Index||a.Offset!=p.Offset||a.SHA!=id(p.SHA){t.Fatal("original band order or source identity")}}
  if x.VirtualSHA!=""{b,e:=ReadAppleSparseRange(ctx,f,d,0,x.VirtualBytes,x.VirtualBytes,st.Size());if e!=nil||sha256.Sum256(b)!=id(x.VirtualSHA){t.Fatal("full virtual proof",e)}}
  for _,p:=range x.Selected{a:=&appleSparse4595Count{r:f};z,e:=ReadAppleSparseRange(ctx,a,d,p.Offset,p.Bytes,p.Bytes,8192);if e!=nil||sha256.Sum256(z)!=id(p.SHA){t.Fatal("selected proof",x.File,p.Offset,e)};if a.read==0{zeroReads++}else{deny:=&appleSparse4595Count{r:f};if z,e:=ReadAppleSparseRange(ctx,deny,d,p.Offset,p.Bytes,p.Bytes,a.read-1);e==nil||z!=nil||deny.read!=0{t.Fatal("physical budget")}};physical+=a.read;queries++};f.Close()
 }
 if len(q.Rows)!=4||queries!=75||zeroReads==0{t.Fatal("inventory",queries,zeroReads)};t.Logf("actual original and derived sparseimage files=4 selected=%d zero reads=%d physical bytes=%d large virtual=512MiB, stored=2MiB no full logical hash",queries,zeroReads,physical)
}
