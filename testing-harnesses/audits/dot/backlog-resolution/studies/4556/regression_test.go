package main
import("context";"crypto/sha256";"encoding/hex";"encoding/json";"os";"testing";"path/filepath";"strings")
func TestNTFSDirectoryTree4556(t *testing.T){
 type entry struct{Inode,Parent uint64;Seq uint16;Path,RecordSHA,SHA string;Directory,Reparse bool;Bytes int64};var m struct{Rows []struct{File,FileSHA string;Dirs []struct{Inode uint64;Path,RootRecordSHA string;Entries []json.RawMessage;Nodes []json.RawMessage};Entries []entry}}
 raw,e:=os.ReadFile("/tmp/zs-resume/studies/4555/out/result.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(raw,&m);e!=nil{t.Fatal(e)}
 id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);if e!=nil||len(b)!=32{t.Fatal("digest")};return [32]byte(b)};ctx:=context.Background();files,entries,dirs,aliases,opaque:=0,0,0,0,0;var dataBytes int64
 for _,q:=range m.Rows{f,e:=os.Open(filepath.Join(os.Getenv("ZS4553_INPUT"),q.File));if e!=nil{t.Fatal(e)};st,e:=f.Stat();if e!=nil{t.Fatal(e)};wh:=id(q.FileSHA);d,e:=BuildNTFSDirectoryTree(ctx,f,st.Size(),wh,st.Size(),4<<20,1<<20,1000,1000,100,1000,10000,10,10);if e!=nil{t.Fatal(q.File,e)};if len(d.Entries)!=len(q.Entries)||len(d.Directories)!=len(q.Dirs){t.Fatal("tree inventory")}
  for i,p:=range q.Dirs{x:=d.Directories[i];if x.DirInode!=p.Inode||x.RootRecordSHA!=id(p.RootRecordSHA)||len(x.Entries)!=len(p.Entries)||len(x.Nodes)!=len(p.Nodes){t.Fatal("directory receipt",q.File,i)}}
  var sel []NTFSStreamSelector;var want []entry
  for i,x:=range q.Entries{v:=d.Entries[i];if v.Inode!=x.Inode||v.Sequence!=x.Seq||v.Parent!=x.Parent||v.Path!=x.Path||v.Directory!=x.Directory||v.SpecialOpaque!=x.Reparse||v.RecordSHA!=id(x.RecordSHA){t.Fatal("namespace member",q.File,i)};if v.LinksInView>1{aliases++};if v.SpecialOpaque{opaque++};if !v.Directory&&!v.SpecialOpaque{name:=v.Path[strings.LastIndex(v.Path,"/")+1:];sel=append(sel,NTFSStreamSelector{v.Inode,v.Parent,name,""});want=append(want,x)}}
  p,e:=BuildNTFSSelectedDirectory(ctx,f,st.Size(),wh,sel,st.Size(),4<<20,4<<20,4096,1000,1000,10000,10000);if e!=nil{t.Fatal("selected original children",q.File,e)};for i,x:=range want{z,e:=ReadNTFSSelectedRange(ctx,f,p,i,0,x.Bytes,x.Bytes,1<<20);if e!=nil||sha256.Sum256(z)!=id(x.SHA){t.Fatal("selected original value",q.File,i,e)};dataBytes+=x.Bytes}
  if z,e:=BuildNTFSDirectoryTree(ctx,f,st.Size(),wh,st.Size(),4<<20,1<<20,1000,1000,100,1000,10000,0,10);e==nil||z!=nil{t.Fatal("tree depth budget")};f.Close();files++;entries+=len(d.Entries);dirs+=len(d.Directories)
 }
 if files!=3||entries!=16||dirs!=6||aliases!=2||opaque!=3{t.Fatal("inventory",files,entries,dirs,aliases,opaque)};t.Logf("actual public filesystems=%d directories=%d ordinary entries=%d linked names=%d opaque=%d selected logical bytes=%d",files,dirs,entries,aliases,opaque,dataBytes)
}
