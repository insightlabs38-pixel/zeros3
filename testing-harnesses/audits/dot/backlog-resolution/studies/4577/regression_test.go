package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"os";"path/filepath";"testing")
func TestF2FSIndirect4577(t *testing.T){
 type row struct{NID,Ino,NATBlock,NodeBlock,NodeOffset uint32;Version byte;CheckpointVersion uint64;SHA string};type run struct{Logical,Offset,Bytes int64}
 var q struct{FileSHA,SHA,ExternalSHA string;Bytes int64;Extra,InlineCapacity,DataBlocks int;Nodes []row;Runs []run};b,e:=os.ReadFile("/tmp/zs-resume/studies/4576/out/result.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(b,&q);e!=nil{t.Fatal(e)}
 id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);if e!=nil||len(b)!=32{t.Fatal("digest")};return [32]byte(b)};f,e:=os.Open(filepath.Join(os.Getenv("ZS4575_INPUT"),"indirect.f2fs"));if e!=nil{t.Fatal(e)};defer f.Close();st,e:=f.Stat();if e!=nil{t.Fatal(e)};ctx:=context.Background()
 d,e:=BuildF2FSSelectedDirectory(ctx,f,st.Size(),id(q.FileSHA),[]uint32{4},st.Size(),4<<20,32<<20,1,16,10000);if e!=nil{t.Fatal(e)};v:=d.Inodes[0];if v.Size!=q.Bytes||v.ExtraBytes!=q.Extra||len(v.Pages)!=q.DataBlocks||len(v.Nodes)!=len(q.Nodes)||len(v.Runs)!=len(q.Runs){t.Fatal("inventory")}
 for i,p:=range q.Nodes{a:=v.Nodes[i];if a.NID!=p.NID||a.Inode!=p.Ino||a.NATBlock!=p.NATBlock||a.NodeBlock!=p.NodeBlock||a.NodeOffset!=p.NodeOffset||a.Version!=p.Version||a.CheckpointVersion!=p.CheckpointVersion||a.SHA!=id(p.SHA){t.Fatal("node proof",i)}}
 for i,p:=range q.Runs{a:=v.Runs[i];if a.Logical!=p.Logical||a.Offset!=p.Offset||a.Bytes!=p.Bytes{t.Fatal("run",i)}}
 full,e:=ReadF2FSSelectedRange(ctx,f,d,0,0,q.Bytes,q.Bytes,32<<20);if e!=nil||sha256.Sum256(full)!=id(q.SHA)||q.SHA!=q.ExternalSHA{t.Fatal("source",e)}
 queries:=0;var physical int64
 for _,cut:=range []int64{0,int64(q.InlineCapacity)*4096,int64(q.InlineCapacity+1018)*4096,int64(q.InlineCapacity+2036)*4096,int64(q.InlineCapacity+3054)*4096,q.Bytes-321}{for j:=int64(-31);j<=31;j+=7{off:=max(int64(0),cut+j);n:=min(int64(777),q.Bytes-off);a:=&f2fs4569Count{r:f,change:-1};z,e:=ReadF2FSSelectedRange(ctx,a,d,0,off,n,n,8192);if e!=nil||!bytes.Equal(z,full[off:off+n]){t.Fatal("selected boundary",off,e)};queries++;physical+=a.read}}
 if bad,e:=BuildF2FSSelectedDirectory(ctx,f,st.Size(),id(q.FileSHA),[]uint32{4},st.Size(),4<<20,32<<20,1,5,10000);e==nil||bad!=nil{t.Fatal("node budget")}
 t.Logf("actual indirect file bytes=%d exact nodes=%d data blocks=%d boundary reads=%d physical bytes=%d",q.Bytes,len(q.Nodes),q.DataBlocks,queries,physical)
}
