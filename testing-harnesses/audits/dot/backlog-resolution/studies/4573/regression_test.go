package main
import("context";"encoding/hex";"encoding/json";"io";"os";"testing";"path/filepath")
type f2fs4573Count struct{r io.ReaderAt;read int64}
func(n *f2fs4573Count)ReadAt(p []byte,o int64)(int,error){k,e:=n.r.ReadAt(p,o);n.read+=int64(k);return k,e}
func TestF2FSFileTreePlan4573(t *testing.T){
 type op struct{Op,Path,To,SHA,TargetSHA string;Inode uint32;Bytes int64};var m struct{Rows []struct{Feature,FileSHA string;LogicalUniqueBytes int64;Ops []op}};raw,e:=os.ReadFile("/tmp/zs-resume/studies/4572/out/result.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(raw,&m);e!=nil{t.Fatal(e)};id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);if e!=nil||len(b)!=32{t.Fatal("digest")};return [32]byte(b)}
 ctx:=context.Background();var oldRead,newRead,logical int64;files,ops:=0,0
 for _,q:=range m.Rows{f,e:=os.Open(filepath.Join(os.Getenv("ZS4566_INPUT"),q.Feature,"source.f2fs"));if e!=nil{t.Fatal(e)};st,e:=f.Stat();if e!=nil{t.Fatal(e)};wh:=id(q.FileSHA);a:=&f2fs4573Count{r:f};p,e:=BuildF2FSFileTreePlan(ctx,a,st.Size(),wh,st.Size(),4<<20,16<<20,1000,1000,1000,10,10000);if e!=nil{t.Fatal(e)};if len(p.Tree.Entries)!=len(q.Ops)||len(p.Payloads)!=5{t.Fatal("plan inventory")};var ids []uint32
  by:=map[string]F2FSTreeEntry{};for _,v:=range p.Tree.Entries{by[v.Path]=v};for _,x:=range q.Ops{v,ok:=by[x.Path];if !ok{t.Fatal("plan path")};switch x.Op{case "mkdir":if !v.Directory{t.Fatal("dir")};case "symlink":if !v.Symlink||v.LinkSHA!=id(x.TargetSHA)||len(v.LinkTarget)==0{t.Fatal("link target")};case "link":if v.Inode!=by[x.To].Inode{t.Fatal("hardlink")};case "compose":y,ok:=p.Payloads[x.Inode];if !ok||y.Size!=x.Bytes||y.ContentSHA!=id(x.SHA){t.Fatal("payload proof",q.Feature,x.Path)};logical+=y.Size;ids=append(ids,x.Inode)};ops++}
  separate:=&f2fs4573Count{r:f};_,e=BuildF2FSDirectoryTree(ctx,separate,st.Size(),wh,st.Size(),4<<20,1000,1000,1000,10);if e!=nil{t.Fatal(e)};_,e=BuildF2FSSelectedDirectory(ctx,separate,st.Size(),wh,ids,st.Size(),4<<20,16<<20,1000,1000,10000);if e!=nil{t.Fatal(e)};if separate.read-a.read<st.Size(){t.Fatal("source proof was not shared",separate.read,a.read)};oldRead+=separate.read;newRead+=a.read;f.Close();files++
 }
 if files!=2||ops!=16||logical!=12584604{t.Fatal("inventory")};t.Logf("actual full source proof reads separate=%d shared=%d exact logical unique=%d",oldRead,newRead,logical)
}
