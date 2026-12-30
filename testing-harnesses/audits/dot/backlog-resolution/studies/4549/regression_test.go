package main
import("context";"crypto/sha256";"encoding/hex";"encoding/json";"os";"testing";"path/filepath";"fmt")
func TestNTFSRootIndex4549(t *testing.T){
 type entry struct{Inode,Parent uint64;Seq uint16;Name string;Namespace byte};type node struct{VCN,LogicalOffset int64;Depth int;RawSHA,FixedSHA string};type extension struct{Inode uint64;Seq uint16;RawSHA string}
 ctx:=context.Background();read:=func(path string)[]byte{b,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)};return b};id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);if e!=nil||len(b)!=32{t.Fatal("digest")};return [32]byte(b)}
 files,names,nodes,exts,maxDepth:=0,0,0,0,0
 for _,panel:=range []struct{ID,Env string}{{"4540","ZS4540_INPUT"},{"4542","ZS4542_INPUT"},{"4547","ZS4547_INPUT"}}{var m struct{Rows []struct{File,FileSHA,RootRecordSHA string;BlockBytes,VCNUnit int64;Nodes []node;Entries []entry;ExtensionRecords []extension;UserNames int}};if e:=json.Unmarshal(read("/tmp/zs-resume/studies/4548/out/"+panel.ID+".json"),&m);e!=nil{t.Fatal(e)}
  var raw struct{Rows []struct{File string;Files []struct{Name,SHA string;Bytes int64;Inode uint64}}};if panel.ID=="4547"{if e:=json.Unmarshal(read("/tmp/zs-resume/studies/4547/out/result.json"),&raw);e!=nil{t.Fatal(e)}}
  for i,q:=range m.Rows{f,e:=os.Open(filepath.Join(os.Getenv(panel.Env),q.File));if e!=nil{t.Fatal(e)};st,e:=f.Stat();if e!=nil{t.Fatal(e)};wh:=id(q.FileSHA);d,e:=BuildNTFSRootDirectory(ctx,f,st.Size(),wh,st.Size(),4<<20,1<<20,10000,10000,1000,10000,16);if e!=nil{t.Fatal(panel.ID,q.File,e)}
   if d.RootRecordSHA!=id(q.RootRecordSHA)||d.BlockBytes!=q.BlockBytes||d.VCNUnit!=q.VCNUnit||len(d.Nodes)!=len(q.Nodes)||len(d.Entries)!=len(q.Entries)||len(d.Extensions)!=len(q.ExtensionRecords){t.Fatal("directory inventory",q.File)}
   for i,a:=range q.Entries{v:=d.Entries[i];if v.Inode!=a.Inode||v.Parent!=a.Parent||v.Sequence!=a.Seq||v.Name!=a.Name||v.Namespace!=a.Namespace{t.Fatal("index exact entry",q.File,i)}}
   for i,a:=range q.Nodes{v:=d.Nodes[i];if v.VCN!=a.VCN||v.LogicalOffset!=a.LogicalOffset||v.Depth!=a.Depth||v.RawSHA!=id(a.RawSHA)||v.FixedSHA!=id(a.FixedSHA){t.Fatal("index node proof",q.File,i)};maxDepth=max(maxDepth,v.Depth)}
   for i,a:=range q.ExtensionRecords{v:=d.Extensions[i];if v.Inode!=a.Inode||v.Sequence!=a.Seq||v.RawSHA!=id(a.RawSHA){t.Fatal("extension proof")}}
   if len(d.Nodes)>0{if p,e:=BuildNTFSRootDirectory(ctx,f,st.Size(),wh,st.Size(),4<<20,1<<20,10000,10000,1000,10000,0);e==nil||p!=nil{t.Fatal("depth budget")}}
   if panel.ID=="4547"{var sel []NTFSStreamSelector;for _,a:=range raw.Rows[i].Files{sel=append(sel,NTFSStreamSelector{a.Inode,5,a.Name,""})};p,e:=BuildNTFSSelectedDirectory(ctx,f,st.Size(),wh,sel,st.Size(),4<<20,4<<20,4096,1000,10000,10000,10000);if e!=nil{t.Fatal("index-selected stream",q.File,e)};for i,a:=range raw.Rows[i].Files{z,e:=ReadNTFSSelectedRange(ctx,f,p,i,0,a.Bytes,a.Bytes,1<<20);if e!=nil||sha256.Sum256(z)!=id(a.SHA){t.Fatal("exact selected inode payload",fmt.Sprint(a.Name),e)}}}
   f.Close();files++;names+=q.UserNames;nodes+=len(q.Nodes);exts+=len(q.ExtensionRecords)
  }}
 if files!=6||names!=406||nodes!=45||exts!=1||maxDepth!=2{t.Fatal("inventory",files,names,nodes,exts,maxDepth)};t.Logf("actual root dirs=%d names=%d nodes=%d extension records=%d depth=%d",files,names,nodes,exts,maxDepth)
}
