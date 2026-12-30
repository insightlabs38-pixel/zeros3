package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"os";"path/filepath";"testing")
func TestBtrfsRootScopedViews4649(t *testing.T){
 var m struct{Rows []struct{File,SourceSHA string;DataRows []struct{Root,Inode,Size uint64;Path,SHA string;Runs []struct{Codec byte}};InodeCollisions []struct{Inode uint64}}}
 p,e:=os.ReadFile("/tmp/zs-resume/studies/4648/out/result.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(p,&m);e!=nil{t.Fatal(e)};id:=func(s string)[32]byte{z,e:=hex.DecodeString(s);if e!=nil||len(z)!=32{t.Fatal("digest")};return [32]byte(z)}
 ctx:=context.Background();for _,q:=range m.Rows{f,e:=os.Open(filepath.Join(os.Getenv("ZS4636_INPUT"),q.File));if e!=nil{t.Fatal(e)};st,e:=f.Stat();if e!=nil{t.Fatal(e)};views,summary,e:=OpenBtrfsSubvolumeDataViews(ctx,f,st.Size(),id(q.SourceSHA),[]uint64{5,256,257,258},st.Size(),16<<20,100,1000,10000,10,10,10000);if e!=nil||len(views)!=4||summary.Default!=258||summary.SourceSHA!=id(q.SourceSHA){t.Fatal(e,"root views")}
 var values,reads int;var logical int64;for _,r:=range q.DataRows{skip:=false;if os.Getenv("ZS4649_RAW_ONLY")=="1"{for _,z:=range r.Runs{if z.Codec==3{skip=true}}};if skip{continue};v:=views[r.Root];data,rec,e:=v.ReadInodeRange(ctx,r.Inode,0,r.Size,1<<20,2<<20,1<<20);if e!=nil||rec.Root!=r.Root||rec.SHA!=id(r.SHA)||sha256.Sum256(data)!=id(r.SHA){t.Fatal(r.Root,r.Inode,r.Path,e)};values++;logical+=int64(r.Size);for _,off:=range []uint64{0,r.Size/2,r.Size}{n:=min(uint64(17),r.Size-off);b,x,e:=v.ReadInodeRange(ctx,r.Inode,off,n,17,1<<20,1<<20);if e!=nil||x.Root!=r.Root||!bytes.Equal(b,data[off:off+n]){t.Fatal("selected root range")};reads++}}
 if p,v,e:=OpenBtrfsSubvolumeDataViews(ctx,f,st.Size(),id(q.SourceSHA),[]uint64{256,256},st.Size(),16<<20,100,1000,10000,10,10,10000);e==nil||p!=nil||v!=nil{t.Fatal("duplicate explicit root accepted")}
 a:=views[5].sums;b:=views[256].sums;for k,v:=range a{if len(v)!=0&&len(b[k])!=0{if &v[0]!=&b[k][0]{t.Fatal("checksum bytes copied per root")};break}}
 t.Logf("root-scoped original values=%d logical=%d ranges=%d repeated inode groups=%d metadata physical=%d",values,logical,reads,len(q.InodeCollisions),summary.MetadataBytes);f.Close()
 }
}
