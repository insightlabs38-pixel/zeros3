package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"os";"path/filepath";"testing")
func TestBtrfsConvertedSparse4644(t *testing.T){
 var m struct{Rows []struct{File,SourceSHA string;Rows []struct{Inode,Size uint64;Path,SHA string;PhysicalBytes int64;HoleBytes uint64;Runs []struct{Logical,Bytes uint64;SelectedPhysical []int64}}}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4643/out/result.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(b,&m);e!=nil{t.Fatal(e)};id:=func(s string)[32]byte{z,e:=hex.DecodeString(s);if e!=nil||len(z)!=32{t.Fatal("digest")};return [32]byte(z)}
 ctx:=context.Background();var selected,full int64;var reads int;for _,q:=range m.Rows{f,e:=os.Open(filepath.Join(os.Getenv("ZS4641_INPUT"),q.File));if e!=nil{t.Fatal(e)};st,e:=f.Stat();if e!=nil{t.Fatal(e)};v,e:=OpenBtrfsDataView(ctx,f,st.Size(),id(q.SourceSHA),st.Size(),32<<20,100,1000,10000,10,20000);if e!=nil{t.Fatal(e)}
 for _,r:=range q.Rows{data,x,e:=v.ReadInodeRange(ctx,r.Inode,0,r.Size,int64(r.Size),1<<20,1<<20);if e!=nil||sha256.Sum256(data)!=id(r.SHA)||x.PhysicalBytes!=r.PhysicalBytes{t.Fatalf("%s whole extent %v actual=%d expected=%d",r.Path,e,x.PhysicalBytes,r.PhysicalBytes)};full+=x.PhysicalBytes
 points:=[]uint64{0,r.Size/2,r.Size};for _,z:=range r.Runs{if z.Logical>0{points=append(points,z.Logical-1,z.Logical)};if z.Logical+z.Bytes<r.Size{points=append(points,z.Logical+z.Bytes-1,z.Logical+z.Bytes)}}
 for _,at:=range points{n:=min(uint64(73),r.Size-at);out,p,e:=v.ReadInodeRange(ctx,r.Inode,at,n,73,8192,1<<20);if e!=nil||!bytes.Equal(out,data[at:at+n]){t.Fatalf("%s point %d %v",r.Path,at,e)};selected+=p.PhysicalBytes;reads++}
 if r.Path=="/sparse"{p,x,e:=v.ReadInodeRange(ctx,r.Inode,1<<20,4096,4096,0,0);if e!=nil||!bytes.Equal(p,make([]byte,4096))||x.PhysicalBytes!=0||x.DecodedBytes!=0{t.Fatal("actual hole should require no physical or decode budget")};if p,_,e:=v.ReadInodeRange(ctx,r.Inode,0,1,1,4095,0);e==nil||p!=nil{t.Fatal("sector budget")}}
 };f.Close()}
 t.Logf("actual converted sparse/shared extent full physical=%d selected reads=%d selected physical=%d",full,reads,selected)
}
