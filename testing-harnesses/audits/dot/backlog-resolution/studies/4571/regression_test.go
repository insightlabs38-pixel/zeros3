package main
import("context";"encoding/hex";"encoding/json";"os";"testing";"path/filepath")
func TestF2FSDirectoryTree4571(t *testing.T){
 type node struct{NID,Ino,NATBlock,NodeBlock,NodeOffset uint32;Version byte;CheckpointVersion uint64;SHA string}
 type entry struct{Path string;Inode,Parent,Links,Hash uint32;Mode uint16;Size int64;Directory,Symlink bool;Node node;TargetSHA string}
 var m struct{Rows []struct{File,FileSHA,Feature string;Dirs []struct{Path string;Inode,Parent uint32;Node node;Blocks []struct{Logical,Block uint32;SHA string}};Entries []entry}}
 raw,e:=os.ReadFile("/tmp/zs-resume/studies/4570/out/result.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(raw,&m);e!=nil{t.Fatal(e)};id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);if e!=nil||len(b)!=32{t.Fatal("digest")};return [32]byte(b)}
 eqNode:=func(p F2FSNodeReceipt,n node)bool{return p.NID==n.NID&&p.Inode==n.Ino&&p.NATBlock==n.NATBlock&&p.NodeBlock==n.NodeBlock&&p.NodeOffset==n.NodeOffset&&p.Version==n.Version&&p.CheckpointVersion==n.CheckpointVersion&&p.SHA==id(n.SHA)}
 ctx:=context.Background();files,dirs,entries,linked,symlinks:=0,0,0,0,0
 for _,q:=range m.Rows{f,e:=os.Open(filepath.Join(os.Getenv("ZS4566_INPUT"),q.File));if e!=nil{t.Fatal(e)};st,e:=f.Stat();if e!=nil{t.Fatal(e)};wh:=id(q.FileSHA);d,e:=BuildF2FSDirectoryTree(ctx,f,st.Size(),wh,st.Size(),1<<20,1000,1000,1000,10);if e!=nil{t.Fatal(q.Feature,e)};if len(d.Directories)!=len(q.Dirs)||len(d.Entries)!=len(q.Entries){t.Fatal("tree")}
  for i,x:=range q.Dirs{v:=d.Directories[i];if v.Path!=x.Path||v.Inode!=x.Inode||v.Parent!=x.Parent||!eqNode(v.Node,x.Node)||len(v.Blocks)!=len(x.Blocks){t.Fatal("dir proof",q.Feature,i)};for j,b:=range x.Blocks{p:=v.Blocks[j];if p.Block!=b.Block||p.Logical!=b.Logical||p.SHA!=id(b.SHA){t.Fatal("dentry block")}}}
  by:=map[string]F2FSTreeEntry{};for _,v:=range d.Entries{by[v.Path]=v};for _,x:=range q.Entries{v,ok:=by[x.Path];if !ok||v.Inode!=x.Inode||v.Parent!=x.Parent||v.Links!=x.Links||v.NameHash!=x.Hash||v.Mode!=x.Mode||v.Size!=x.Size||v.Directory!=x.Directory||v.Symlink!=x.Symlink||!eqNode(v.Node,x.Node){t.Fatal("entry identity",q.Feature,x.Path)};if v.Symlink{if v.LinkSHA!=id(x.TargetSHA){t.Fatal("link target proof")};symlinks++};if v.Links==2&&!v.Directory{linked++}}
  if x,e:=BuildF2FSDirectoryTree(ctx,f,st.Size(),wh,st.Size(),1<<20,1000,1000,1000,0);e==nil||x!=nil{t.Fatal("tree depth budget")};f.Close();files++;dirs+=len(d.Directories);entries+=len(d.Entries)
 }
 if files!=2||dirs!=4||entries!=16||linked!=4||symlinks!=2{t.Fatal("inventory",files,dirs,entries,linked,symlinks)};t.Logf("actual original F2FS volumes=%d dirs=%d entries=%d hardlink names=%d opaque symlink targets=%d",files,dirs,entries,linked,symlinks)
}
